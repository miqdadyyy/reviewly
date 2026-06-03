package implementation

import (
	"testing"
	"time"

	"github.com/miqdadyyy/reviewly/internal/constant"
	providerrpm "github.com/miqdadyyy/reviewly/internal/repository/provider/models"
	vcssm "github.com/miqdadyyy/reviewly/internal/services/vcs/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/guregu/null.v4"
)

func TestGitlabVCSService_GetAccessTokenPAT(t *testing.T) {
	service := NewGitlabVCSService(providerrpm.ProviderGitlabMetadata{AuthMode: constant.ProviderAuthModePAT, Token: "pat-token"}, nil)

	token, err := service.GetAccessToken(mockCtx)

	require.Nil(t, err)
	assert.Equal(t, "pat-token", token.Token)
}

func TestGitlabVCSService_GetAccessTokenOAuth(t *testing.T) {
	future := time.Now().Add(time.Hour)
	service := NewGitlabVCSService(providerrpm.ProviderGitlabMetadata{
		AuthMode: constant.ProviderAuthModeOAuth,
		OAuth:    &providerrpm.OAuthTokens{AccessToken: "oauth-access", ExpiresAt: &future},
	}, nil)

	token, err := service.GetAccessToken(mockCtx)

	require.Nil(t, err)
	assert.Equal(t, "oauth-access", token.Token)
}

func TestGitlabOAuthEndpoint(t *testing.T) {
	endpoint := gitlabOAuthEndpoint("https://gitlab.example.com")

	assert.Equal(t, "https://gitlab.example.com/oauth/authorize", endpoint.AuthURL)
	assert.Equal(t, "https://gitlab.example.com/oauth/token", endpoint.TokenURL)
}

func TestGitlabVCSService_VerifyWebhook(t *testing.T) {
	tests := []struct {
		name    string
		meta    providerrpm.ProviderGitlabMetadata
		req     vcssm.WebhookRequest
		wantErr bool
	}{
		{name: "missing secret skips check", meta: providerrpm.ProviderGitlabMetadata{}, req: vcssm.WebhookRequest{}},
		{name: "valid token", meta: providerrpm.ProviderGitlabMetadata{WebhookSecret: null.StringFrom("secret")}, req: vcssm.WebhookRequest{Headers: map[string]string{"x-gitlab-token": "secret"}}},
		{name: "invalid token", meta: providerrpm.ProviderGitlabMetadata{WebhookSecret: null.StringFrom("secret")}, req: vcssm.WebhookRequest{Headers: map[string]string{"x-gitlab-token": "bad"}}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := &GitlabVCSService{meta: tt.meta}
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

func TestGitlabVCSService_ParseWebhook(t *testing.T) {
	tests := []struct {
		name    string
		req     vcssm.WebhookRequest
		want    *vcssm.WebhookEvent
		wantErr bool
	}{
		{
			name: "unsupported event",
			req:  vcssm.WebhookRequest{Headers: map[string]string{"x-gitlab-event": "Push"}, Body: []byte(`{}`)},
			want: &vcssm.WebhookEvent{Type: constant.WebhookEventUnsupported, Provider: constant.ProviderTypeGitLab},
		},
		{
			name:    "invalid json",
			req:     vcssm.WebhookRequest{Headers: map[string]string{"x-gitlab-event": "Merge Request Hook"}, Body: []byte(`{`)},
			wantErr: true,
		},
		{
			name: "merge request opened",
			req: vcssm.WebhookRequest{Headers: map[string]string{"x-gitlab-event": "Merge Request Hook"}, Body: []byte(`{
				"object_attributes":{"iid":7,"action":"open"},
				"project":{"id":42}
			}`)},
			want: &vcssm.WebhookEvent{Type: constant.WebhookEventPullRequestOpened, Provider: constant.ProviderTypeGitLab, Ref: vcssm.PullRequestRef{ProjectID: "42", Number: 7}},
		},
	}

	service := &GitlabVCSService{}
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

func TestGitlabHelpers(t *testing.T) {
	t.Run("map actions", func(t *testing.T) {
		assert.Equal(t, constant.WebhookEventPullRequestOpened, mapGitlabAction("open"))
		assert.Equal(t, constant.WebhookEventPullRequestOpened, mapGitlabAction("reopen"))
		assert.Equal(t, constant.WebhookEventPullRequestUpdated, mapGitlabAction("update"))
		assert.Equal(t, constant.WebhookEventUnsupported, mapGitlabAction("close"))
	})

	t.Run("map change types", func(t *testing.T) {
		assert.Equal(t, constant.FileChangeAdded, mapGitlabChangeType(gitlabChange{NewFile: true}))
		assert.Equal(t, constant.FileChangeRemoved, mapGitlabChangeType(gitlabChange{DeletedFile: true}))
		assert.Equal(t, constant.FileChangeRenamed, mapGitlabChangeType(gitlabChange{RenamedFile: true, OldPath: "old", NewPath: "new"}))
		assert.Equal(t, constant.FileChangeModified, mapGitlabChangeType(gitlabChange{}))
	})
}

func TestGitlabModelMappers(t *testing.T) {
	t.Run("merge request mapper falls back to sha", func(t *testing.T) {
		input := gitlabMergeRequest{IID: 5, State: "merged", SHA: "fallback"}
		input.Author.Username = "author"

		got := input.toModel()

		assert.Equal(t, int64(5), got.Number)
		assert.Equal(t, constant.PullRequestStateMerged, got.State)
		assert.Equal(t, "author", got.Author)
		assert.Equal(t, "fallback", got.HeadSHA)
	})

	t.Run("merge request mapper closed state", func(t *testing.T) {
		got := gitlabMergeRequest{State: "locked"}.toModel()
		assert.Equal(t, constant.PullRequestStateClosed, got.State)
	})

	t.Run("change mapper", func(t *testing.T) {
		got := gitlabChange{OldPath: "old.go", NewPath: "new.go", RenamedFile: true, Diff: "@@"}.toModel()
		assert.Equal(t, "new.go", got.Path)
		assert.Equal(t, constant.FileChangeRenamed, got.ChangeType)
		assert.Equal(t, "old.go", got.PreviousPath.String)
		assert.Equal(t, "@@", got.Patch.String)
	})

	t.Run("project mapper", func(t *testing.T) {
		input := gitlabProject{ID: 9, Name: "reviewly", PathWithNamespace: "miqdadyyy/reviewly", DefaultBranch: "main", Visibility: "private", WebURL: "https://gitlab.test/reviewly"}
		input.Namespace.Path = "miqdadyyy"

		got := input.toRepoModel()

		assert.Equal(t, "9", got.ExternalID)
		assert.Equal(t, "miqdadyyy/reviewly", got.FullName)
		assert.True(t, got.Private)
	})
}
