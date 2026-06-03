package implementation

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"testing"
	"time"

	"github.com/miqdadyyy/reviewly/internal/constant"
	providerrpm "github.com/miqdadyyy/reviewly/internal/repository/provider/models"
	vcssm "github.com/miqdadyyy/reviewly/internal/services/vcs/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/guregu/null.v4"
)

func TestBitbucketVCSService_GetAccessTokenPAT(t *testing.T) {
	service := NewBitbucketVCSService(providerrpm.ProviderBitbucketMetadata{AuthMode: constant.ProviderAuthModePAT, Token: "pat-token"}, nil)

	token, err := service.GetAccessToken(mockCtx)

	require.Nil(t, err)
	assert.Equal(t, "pat-token", token.Token)
}

func TestBitbucketVCSService_GetAccessTokenOAuth(t *testing.T) {
	future := time.Now().Add(time.Hour)
	service := NewBitbucketVCSService(providerrpm.ProviderBitbucketMetadata{
		AuthMode: constant.ProviderAuthModeOAuth,
		OAuth:    &providerrpm.OAuthTokens{AccessToken: "oauth-access", ExpiresAt: &future},
	}, nil)

	token, err := service.GetAccessToken(mockCtx)

	require.Nil(t, err)
	assert.Equal(t, "oauth-access", token.Token)
}

func TestBitbucketVCSService_VerifyWebhook(t *testing.T) {
	body := []byte(`{"event":"opened"}`)
	mac := hmac.New(sha256.New, []byte("secret"))
	mac.Write(body)
	signature := constant.VCSGitHubSignaturePfix + hex.EncodeToString(mac.Sum(nil))

	tests := []struct {
		name    string
		meta    providerrpm.ProviderBitbucketMetadata
		req     vcssm.WebhookRequest
		wantErr bool
	}{
		{name: "missing secret skips check", meta: providerrpm.ProviderBitbucketMetadata{}, req: vcssm.WebhookRequest{Body: body}},
		{name: "valid signature", meta: providerrpm.ProviderBitbucketMetadata{WebhookSecret: null.StringFrom("secret")}, req: vcssm.WebhookRequest{Headers: map[string]string{"x-hub-signature": signature}, Body: body}},
		{name: "invalid signature", meta: providerrpm.ProviderBitbucketMetadata{WebhookSecret: null.StringFrom("secret")}, req: vcssm.WebhookRequest{Headers: map[string]string{"x-hub-signature": "sha256=bad"}, Body: body}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := &BitbucketVCSService{meta: tt.meta}
			err := service.VerifyWebhook(mockCtx, tt.req)

			if tt.wantErr {
				require.NotNil(t, err)
				assert.Equal(t, 401, err.GetHttpCode())
				return
			}
			assert.Nil(t, err)
		})
	}
}

func TestBitbucketVCSService_ParseWebhook(t *testing.T) {
	tests := []struct {
		name    string
		req     vcssm.WebhookRequest
		want    *vcssm.WebhookEvent
		wantErr bool
	}{
		{
			name: "unsupported event",
			req:  vcssm.WebhookRequest{Headers: map[string]string{"x-event-key": "repo:push"}, Body: []byte(`{}`)},
			want: &vcssm.WebhookEvent{Type: constant.WebhookEventUnsupported, Provider: constant.ProviderTypeBitbucket},
		},
		{
			name:    "invalid json",
			req:     vcssm.WebhookRequest{Headers: map[string]string{"x-event-key": "pullrequest:created"}, Body: []byte(`{`)},
			wantErr: true,
		},
		{
			name: "pull request opened from full name",
			req: vcssm.WebhookRequest{Headers: map[string]string{"x-event-key": "pullrequest:created"}, Body: []byte(`{
				"pullrequest":{"id":1},
				"repository":{"name":"reviewly","full_name":"miqdadyyy/reviewly","workspace":{"slug":"ignored"}}
			}`)},
			want: &vcssm.WebhookEvent{Type: constant.WebhookEventPullRequestOpened, Provider: constant.ProviderTypeBitbucket, Ref: vcssm.PullRequestRef{Workspace: "miqdadyyy", Repo: "reviewly", Number: 1}},
		},
		{
			name: "pull request updated falls back to workspace slug",
			req: vcssm.WebhookRequest{Headers: map[string]string{"x-event-key": "pullrequest:updated"}, Body: []byte(`{
				"pullrequest":{"id":2},
				"repository":{"name":"reviewly","workspace":{"slug":"miqdadyyy"}}
			}`)},
			want: &vcssm.WebhookEvent{Type: constant.WebhookEventPullRequestUpdated, Provider: constant.ProviderTypeBitbucket, Ref: vcssm.PullRequestRef{Workspace: "miqdadyyy", Repo: "reviewly", Number: 2}},
		},
	}

	service := &BitbucketVCSService{}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := service.ParseWebhook(mockCtx, tt.req)

			if tt.wantErr {
				require.NotNil(t, err)
				assert.Nil(t, got)
				return
			}
			require.Nil(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestBitbucketHelpers(t *testing.T) {
	t.Run("map events", func(t *testing.T) {
		assert.Equal(t, constant.WebhookEventPullRequestOpened, mapBitbucketEvent("pullrequest:created"))
		assert.Equal(t, constant.WebhookEventPullRequestUpdated, mapBitbucketEvent("pullrequest:updated"))
		assert.Equal(t, constant.WebhookEventUnsupported, mapBitbucketEvent("repo:push"))
	})

	t.Run("split full name", func(t *testing.T) {
		workspace, repo := splitFullName("miqdadyyy/reviewly")
		assert.Equal(t, "miqdadyyy", workspace)
		assert.Equal(t, "reviewly", repo)

		workspace, repo = splitFullName("malformed")
		assert.Empty(t, workspace)
		assert.Empty(t, repo)
	})
}

func TestBitbucketModelMappers(t *testing.T) {
	t.Run("pull request mapper", func(t *testing.T) {
		input := bitbucketPullRequest{ID: 11, Title: "Title", Description: "Body", State: "MERGED"}
		input.Author.Nickname = "octo"
		input.Source.Branch.Name = "feature"
		input.Source.Commit.Hash = "head"
		input.Destination.Branch.Name = "main"
		input.Destination.Commit.Hash = "base"
		input.Links.HTML.Href = "https://bitbucket.test/pr/11"

		got := input.toModel()

		assert.Equal(t, int64(11), got.Number)
		assert.Equal(t, constant.PullRequestStateMerged, got.State)
		assert.Equal(t, "octo", got.Author)
		assert.Equal(t, "head", got.HeadSHA)
		assert.Equal(t, "base", got.BaseSHA)
		assert.Equal(t, "https://bitbucket.test/pr/11", got.URL)
	})

	t.Run("declined pull request maps to closed", func(t *testing.T) {
		got := bitbucketPullRequest{State: "DECLINED"}.toModel()
		assert.Equal(t, constant.PullRequestStateClosed, got.State)
	})

	t.Run("repository mapper", func(t *testing.T) {
		input := bitbucketRepository{UUID: "{uuid}", Name: "reviewly", FullName: "miqdadyyy/reviewly", IsPrivate: true, Language: "Go"}
		input.Workspace.Slug = "miqdadyyy"
		input.MainBranch.Name = "main"
		input.Links.HTML.Href = "https://bitbucket.test/reviewly"

		got := input.toRepoModel()

		assert.Equal(t, "{uuid}", got.ExternalID)
		assert.Equal(t, "miqdadyyy", got.Owner)
		assert.True(t, got.Private)
		assert.Equal(t, "main", got.DefaultBranch)
	})
}
