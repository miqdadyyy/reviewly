package implementation

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"testing"
	"time"

	"github.com/miqdadyyy/reviewly/internal/constant"
	providerrpm "github.com/miqdadyyy/reviewly/internal/repository/provider/models"
	vcssm "github.com/miqdadyyy/reviewly/internal/services/vcs/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGithubVCSService_GetAccessTokenOAuth(t *testing.T) {
	future := time.Now().Add(time.Hour)
	service := NewGithubVCSService(providerrpm.ProviderGithubMetadata{
		AuthMode: constant.ProviderAuthModeOAuth,
		OAuth:    &providerrpm.OAuthTokens{AccessToken: "oauth-access", ExpiresAt: &future},
	}, nil)

	token, err := service.GetAccessToken(mockCtx)

	require.Nil(t, err)
	assert.Equal(t, "oauth-access", token.Token)
}

func TestGithubVCSService_GetAccessTokenGithubAppSignFailure(t *testing.T) {
	service := NewGithubVCSService(providerrpm.ProviderGithubMetadata{AuthMode: constant.ProviderAuthModeGithubApp, PrivateKey: "bad-key"}, nil)

	token, err := service.GetAccessToken(mockCtx)

	require.NotNil(t, err)
	assert.Equal(t, 500, err.GetHttpCode())
	assert.Empty(t, token.Token)
}

func TestGithubVCSService_VerifyWebhook(t *testing.T) {
	body := []byte(`{"action":"opened"}`)
	mac := hmac.New(sha256.New, []byte("secret"))
	mac.Write(body)
	signature := constant.VCSGitHubSignaturePfix + hex.EncodeToString(mac.Sum(nil))

	tests := []struct {
		name    string
		req     vcssm.WebhookRequest
		wantErr bool
	}{
		{name: "valid signature", req: vcssm.WebhookRequest{Headers: map[string]string{"x-hub-signature-256": signature}, Body: body}},
		{name: "invalid signature", req: vcssm.WebhookRequest{Headers: map[string]string{"x-hub-signature-256": "sha256=bad"}, Body: body}, wantErr: true},
	}

	service := &GithubVCSService{meta: providerrpm.ProviderGithubMetadata{WebhookSecret: "secret"}}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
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

func TestGithubVCSService_ParseWebhook(t *testing.T) {
	tests := []struct {
		name    string
		req     vcssm.WebhookRequest
		want    *vcssm.WebhookEvent
		wantErr bool
	}{
		{
			name: "unsupported event",
			req:  vcssm.WebhookRequest{Headers: map[string]string{"x-github-event": "push"}, Body: []byte(`{}`)},
			want: &vcssm.WebhookEvent{Type: constant.WebhookEventUnsupported, Provider: constant.ProviderTypeGitHub},
		},
		{
			name:    "invalid json",
			req:     vcssm.WebhookRequest{Headers: map[string]string{"x-github-event": "pull_request"}, Body: []byte(`{`)},
			wantErr: true,
		},
		{
			name: "opened pull request",
			req: vcssm.WebhookRequest{Headers: map[string]string{"x-github-event": "pull_request"}, Body: []byte(`{
				"action":"opened",
				"number":12,
				"repository":{"name":"reviewly","owner":{"login":"miqdadyyy"}}
			}`)},
			want: &vcssm.WebhookEvent{Type: constant.WebhookEventPullRequestOpened, Provider: constant.ProviderTypeGitHub, Ref: vcssm.PullRequestRef{Owner: "miqdadyyy", Repo: "reviewly", Number: 12}},
		},
		{
			name: "uses nested pull request number fallback",
			req: vcssm.WebhookRequest{Headers: map[string]string{"x-github-event": "pull_request"}, Body: []byte(`{
				"action":"synchronize",
				"pull_request":{"number":13},
				"repository":{"name":"reviewly","owner":{"login":"miqdadyyy"}}
			}`)},
			want: &vcssm.WebhookEvent{Type: constant.WebhookEventPullRequestUpdated, Provider: constant.ProviderTypeGitHub, Ref: vcssm.PullRequestRef{Owner: "miqdadyyy", Repo: "reviewly", Number: 13}},
		},
	}

	service := &GithubVCSService{}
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

func TestGithubHelpers(t *testing.T) {
	t.Run("map actions", func(t *testing.T) {
		assert.Equal(t, constant.WebhookEventPullRequestOpened, mapGithubAction("opened"))
		assert.Equal(t, constant.WebhookEventPullRequestOpened, mapGithubAction("reopened"))
		assert.Equal(t, constant.WebhookEventPullRequestUpdated, mapGithubAction("synchronize"))
		assert.Equal(t, constant.WebhookEventUnsupported, mapGithubAction("closed"))
	})

	t.Run("map changed file statuses", func(t *testing.T) {
		assert.Equal(t, constant.FileChangeAdded, mapGithubChangeType("added"))
		assert.Equal(t, constant.FileChangeRemoved, mapGithubChangeType("removed"))
		assert.Equal(t, constant.FileChangeRenamed, mapGithubChangeType("renamed"))
		assert.Equal(t, constant.FileChangeModified, mapGithubChangeType("modified"))
	})

	t.Run("decode github content", func(t *testing.T) {
		decoded, err := decodeGithubContent(base64.StdEncoding.EncodeToString([]byte("hello")), "base64")
		require.NoError(t, err)
		assert.Equal(t, []byte("hello"), decoded)

		plain, err := decodeGithubContent("hello", "plain")
		require.NoError(t, err)
		assert.Equal(t, []byte("hello"), plain)
	})

	t.Run("resolve repo uses ref", func(t *testing.T) {
		service := &GithubVCSService{}
		owner, repo := service.resolveRepo(vcssm.PullRequestRef{Owner: "owner", Repo: "repo"})
		assert.Equal(t, "owner", owner)
		assert.Equal(t, "repo", repo)
	})
}

func TestGithubModelMappers(t *testing.T) {
	now := time.Now()
	t.Run("pull request mapper", func(t *testing.T) {
		input := githubPullRequest{Number: 1, Title: "Title", Body: "Body", State: "closed", URL: "https://github.test/pr/1", CreatedAt: now, UpdatedAt: now}
		input.User.Login = "octocat"
		input.Head.Ref = "feature"
		input.Head.SHA = "head-sha"
		input.Base.Ref = "main"
		input.Base.SHA = "base-sha"

		got := input.toModel()

		assert.Equal(t, int64(1), got.Number)
		assert.Equal(t, constant.PullRequestStateClosed, got.State)
		assert.Equal(t, "octocat", got.Author)
		assert.Equal(t, "head-sha", got.HeadSHA)
		assert.True(t, got.CreatedAt.Valid)
	})

	t.Run("merged pull request mapper", func(t *testing.T) {
		got := githubPullRequest{Merged: true}.toModel()
		assert.Equal(t, constant.PullRequestStateMerged, got.State)
	})

	t.Run("changed file mapper", func(t *testing.T) {
		got := githubChangedFile{Filename: "new.go", PreviousFilename: "old.go", Status: "renamed", Additions: 2, Deletions: 1, Patch: "@@"}.toModel()
		assert.Equal(t, "new.go", got.Path)
		assert.Equal(t, constant.FileChangeRenamed, got.ChangeType)
		assert.Equal(t, "old.go", got.PreviousPath.String)
		assert.Equal(t, "@@", got.Patch.String)
	})

	t.Run("repository mapper", func(t *testing.T) {
		input := githubRepository{ID: 99, Name: "reviewly", FullName: "miqdadyyy/reviewly", Private: true, HTMLURL: "https://github.test/reviewly", DefaultBranch: "main", Language: "Go"}
		input.Owner.Login = "miqdadyyy"

		got := input.toRepoModel()

		assert.Equal(t, "99", got.ExternalID)
		assert.Equal(t, "miqdadyyy", got.Owner)
		assert.True(t, got.Private)
	})
}
