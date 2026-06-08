package implementation

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/miqdadyyy/reviewly/internal/constant"
	providerrpm "github.com/miqdadyyy/reviewly/internal/repository/provider/models"
	gitsm "github.com/miqdadyyy/reviewly/internal/services/git/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/guregu/null.v4"
)

func TestGithubGitService_GetAccessTokenOAuth(t *testing.T) {
	future := time.Now().Add(time.Hour)
	service := NewGithubGitService(providerrpm.ProviderGithubMetadata{
		AuthMode: constant.ProviderAuthModeOAuth,
		OAuth:    &providerrpm.OAuthTokens{AccessToken: "oauth-access", ExpiresAt: &future},
	}, nil)

	token, err := service.GetAccessToken(mockCtx)

	require.Nil(t, err)
	assert.Equal(t, "oauth-access", token.Token)
}

func TestGithubGitService_GetAccessTokenGithubAppSignFailure(t *testing.T) {
	service := NewGithubGitService(
		providerrpm.ProviderGithubMetadata{
			AuthMode:       constant.ProviderAuthModeGithubApp,
			InstallationID: "12345",
			PrivateKey:     "bad-key",
		},
		nil,
	)

	token, err := service.GetAccessToken(mockCtx)

	require.NotNil(t, err)
	assert.Equal(t, 500, err.GetHttpCode())
	assert.Empty(t, token.Token)
}

func TestGithubGitService_GetAccessTokenGithubAppMissingInstallationID(t *testing.T) {
	service := NewGithubGitService(
		providerrpm.ProviderGithubMetadata{
			AuthMode:   constant.ProviderAuthModeGithubApp,
			PrivateKey: "bad-key",
		},
		nil,
	)

	token, err := service.GetAccessToken(mockCtx)

	require.NotNil(t, err)
	assert.Equal(t, 400, err.GetHttpCode())
	assert.EqualError(t, err, "github app installation id is required")
	assert.Empty(t, token.Token)
}

func TestGithubGitService_VerifyWebhook(t *testing.T) {
	body := []byte(`{"action":"opened"}`)
	mac := hmac.New(sha256.New, []byte("secret"))
	mac.Write(body)
	signature := constant.GitHubSignaturePrefix + hex.EncodeToString(mac.Sum(nil))

	tests := []struct {
		name    string
		req     gitsm.WebhookRequest
		wantErr bool
	}{
		{
			name: "valid signature",
			req: gitsm.WebhookRequest{
				Headers: map[string]string{"x-hub-signature-256": signature},
				Body:    body,
			},
		},
		{
			name: "invalid signature",
			req: gitsm.WebhookRequest{
				Headers: map[string]string{"x-hub-signature-256": "sha256=bad"},
				Body:    body,
			},
			wantErr: true,
		},
	}

	service := &GithubGitService{meta: providerrpm.ProviderGithubMetadata{WebhookSecret: "secret"}}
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

func TestGithubGitService_ParseWebhook(t *testing.T) {
	tests := []struct {
		name    string
		req     gitsm.WebhookRequest
		want    *gitsm.WebhookEvent
		wantErr bool
	}{
		{
			name: "unsupported event",
			req: gitsm.WebhookRequest{
				Headers: map[string]string{"x-github-event": "push"},
				Body:    []byte(`{}`),
			},
			want: &gitsm.WebhookEvent{
				Type:     constant.GitWebhookEventUnsupported,
				Provider: constant.ProviderTypeGitHub,
			},
		},
		{
			name: "invalid json",
			req: gitsm.WebhookRequest{
				Headers: map[string]string{"x-github-event": "pull_request"},
				Body:    []byte(`{`),
			},
			wantErr: true,
		},
		{
			name: "opened pull request",
			req: gitsm.WebhookRequest{
				Headers: map[string]string{"x-github-event": "pull_request"},
				Body: []byte(`{
				"action":"opened",
				"number":12,
				"repository":{"name":"reviewly","owner":{"login":"miqdadyyy"}}
			}`),
			},
			want: &gitsm.WebhookEvent{
				Type:     constant.GitWebhookEventPullRequestOpened,
				Provider: constant.ProviderTypeGitHub,
				Ref:      gitsm.PullRequestRef{Owner: "miqdadyyy", Repo: "reviewly", Number: 12},
			},
		},
		{
			name: "uses nested pull request number fallback",
			req: gitsm.WebhookRequest{
				Headers: map[string]string{"x-github-event": "pull_request"},
				Body: []byte(`{
				"action":"synchronize",
				"pull_request":{"number":13},
				"repository":{"name":"reviewly","owner":{"login":"miqdadyyy"}}
			}`),
			},
			want: &gitsm.WebhookEvent{
				Type:     constant.GitWebhookEventPullRequestUpdated,
				Provider: constant.ProviderTypeGitHub,
				Ref:      gitsm.PullRequestRef{Owner: "miqdadyyy", Repo: "reviewly", Number: 13},
			},
		},
	}

	service := &GithubGitService{}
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
		assert.Equal(t, constant.GitWebhookEventPullRequestOpened, mapGithubAction("opened"))
		assert.Equal(t, constant.GitWebhookEventPullRequestOpened, mapGithubAction("reopened"))
		assert.Equal(t, constant.GitWebhookEventPullRequestUpdated, mapGithubAction("synchronize"))
		assert.Equal(t, constant.GitWebhookEventUnsupported, mapGithubAction("closed"))
	})

	t.Run("map changed file statuses", func(t *testing.T) {
		assert.Equal(t, constant.GitFileChangeAdded, mapGithubChangeType("added"))
		assert.Equal(t, constant.GitFileChangeRemoved, mapGithubChangeType("removed"))
		assert.Equal(t, constant.GitFileChangeRenamed, mapGithubChangeType("renamed"))
		assert.Equal(t, constant.GitFileChangeModified, mapGithubChangeType("modified"))
	})

	t.Run("decode github content", func(t *testing.T) {
		decoded, err := decodeGithubContent(
			base64.StdEncoding.EncodeToString([]byte("hello")),
			"base64",
		)
		require.NoError(t, err)
		assert.Equal(t, []byte("hello"), decoded)

		plain, err := decodeGithubContent("hello", "plain")
		require.NoError(t, err)
		assert.Equal(t, []byte("hello"), plain)
	})

	t.Run("resolve git uses ref", func(t *testing.T) {
		service := &GithubGitService{}
		owner, repo := service.resolveRepo(gitsm.PullRequestRef{Owner: "owner", Repo: "git"})
		assert.Equal(t, "owner", owner)
		assert.Equal(t, "git", repo)
	})
}

func TestGithubGitService_CreateCheck(t *testing.T) {
	tests := []struct {
		name           string
		req            gitsm.CreateCheckRequest
		responseStatus int
		responseBody   string
		wantExternalID string
		wantErrCode    int
	}{
		{
			name: "success creates check run and returns id",
			req: gitsm.CreateCheckRequest{
				Ref:     gitsm.PullRequestRef{Owner: "owner", Repo: "repo"},
				HeadSHA: "abc123",
				Name:    "reviewly",
				Status:  constant.GitCheckStatusQueued,
			},
			responseStatus: 201,
			responseBody:   `{"id":42,"html_url":"https://github.com/owner/repo/runs/42"}`,
			wantExternalID: "42",
		},
		{
			name: "upstream error propagates",
			req: gitsm.CreateCheckRequest{
				Ref:     gitsm.PullRequestRef{Owner: "owner", Repo: "repo"},
				HeadSHA: "abc",
				Name:    "check",
				Status:  constant.GitCheckStatusQueued,
			},
			responseStatus: 422,
			responseBody:   `{"message":"Unprocessable Entity"}`,
			wantErrCode:    502,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := newGithubTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodPost, r.Method)
				assert.Equal(t, "/repos/owner/repo/check-runs", r.URL.Path)
				var body map[string]interface{}
				require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
				assert.Equal(t, tt.req.HeadSHA, body["head_sha"])
				assert.NotEmpty(t, body["name"])
				assert.NotEmpty(t, body["status"])
				w.WriteHeader(tt.responseStatus)
				_, _ = w.Write([]byte(tt.responseBody))
			})

			service := newGithubServiceWithServer(server, "token")
			out, err := service.CreateCheck(mockCtx, tt.req)

			if tt.wantErrCode > 0 {
				require.NotNil(t, err)
				assert.Equal(t, tt.wantErrCode, err.GetHttpCode())
				return
			}
			require.Nil(t, err)
			assert.Equal(t, tt.wantExternalID, out.ExternalID)
		})
	}
}

func TestGithubGitService_UpdateCheck(t *testing.T) {
	tests := []struct {
		name           string
		checkRef       gitsm.CheckRef
		req            gitsm.UpdateCheckRequest
		responseStatus int
		responseBody   string
		wantErrCode    int
	}{
		{
			name: "success updates check run status",
			checkRef: gitsm.CheckRef{
				Ref:        gitsm.PullRequestRef{Owner: "owner", Repo: "repo"},
				ExternalID: "99",
			},
			req:            gitsm.UpdateCheckRequest{Status: constant.GitCheckStatusInProgress},
			responseStatus: 200,
			responseBody:   `{"id":99}`,
		},
		{
			name: "completed with conclusion and output",
			checkRef: gitsm.CheckRef{
				Ref:        gitsm.PullRequestRef{Owner: "owner", Repo: "repo"},
				ExternalID: "99",
			},
			req: gitsm.UpdateCheckRequest{
				Status:     constant.GitCheckStatusCompleted,
				Conclusion: null.StringFrom("success"),
				Title:      null.StringFrom("Review Complete"),
				Summary:    null.StringFrom("All checks passed"),
			},
			responseStatus: 200,
			responseBody:   `{"id":99}`,
		},
		{
			name: "upstream error propagates",
			checkRef: gitsm.CheckRef{
				Ref:        gitsm.PullRequestRef{Owner: "owner", Repo: "repo"},
				ExternalID: "99",
			},
			req:            gitsm.UpdateCheckRequest{Status: constant.GitCheckStatusCompleted},
			responseStatus: 404,
			responseBody:   `{"message":"Not Found"}`,
			wantErrCode:    404,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := newGithubTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "PATCH", r.Method)
				assert.Equal(t, "/repos/owner/repo/check-runs/99", r.URL.Path)
				var body map[string]interface{}
				require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
				assert.NotEmpty(t, body["status"])
				w.WriteHeader(tt.responseStatus)
				_, _ = w.Write([]byte(tt.responseBody))
			})

			service := newGithubServiceWithServer(server, "token")
			err := service.UpdateCheck(mockCtx, tt.checkRef, tt.req)

			if tt.wantErrCode > 0 {
				require.NotNil(t, err)
				assert.Equal(t, tt.wantErrCode, err.GetHttpCode())
				return
			}
			require.Nil(t, err)
		})
	}
}

func TestGithubGitService_PostInlineComment(t *testing.T) {
	tests := []struct {
		name           string
		req            gitsm.InlineCommentRequest
		responseStatus int
		responseBody   string
		wantCommentID  string
		wantURL        string
		wantErrCode    int
	}{
		{
			name: "success posts inline PR comment",
			req: gitsm.InlineCommentRequest{
				Ref:      gitsm.PullRequestRef{Owner: "owner", Repo: "repo", Number: 5},
				HeadSHA:  "headsha",
				FilePath: "main.go",
				Line:     10,
				Body:     "Consider refactoring",
			},
			responseStatus: 201,
			responseBody:   `{"id":100,"html_url":"https://github.com/owner/repo/pull/5#discussion_r100"}`,
			wantCommentID:  "100",
			wantURL:        "https://github.com/owner/repo/pull/5#discussion_r100",
		},
		{
			name: "upstream error propagates",
			req: gitsm.InlineCommentRequest{
				Ref: gitsm.PullRequestRef{Owner: "owner", Repo: "repo", Number: 5},
			},
			responseStatus: 422,
			responseBody:   `{"message":"Unprocessable Entity"}`,
			wantErrCode:    502,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := newGithubTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodPost, r.Method)
				assert.Equal(t, "/repos/owner/repo/pulls/5/comments", r.URL.Path)
				var body map[string]interface{}
				require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
				if tt.req.HeadSHA != "" {
					assert.Equal(t, tt.req.HeadSHA, body["commit_id"])
					assert.Equal(t, tt.req.FilePath, body["path"])
					assert.Equal(t, "RIGHT", body["side"])
				}
				w.WriteHeader(tt.responseStatus)
				_, _ = w.Write([]byte(tt.responseBody))
			})

			service := newGithubServiceWithServer(server, "token")
			out, err := service.PostInlineComment(mockCtx, tt.req)

			if tt.wantErrCode > 0 {
				require.NotNil(t, err)
				assert.Equal(t, tt.wantErrCode, err.GetHttpCode())
				return
			}
			require.Nil(t, err)
			assert.Equal(t, tt.wantCommentID, out.ProviderCommentID)
			assert.Equal(t, tt.wantURL, out.URL.String)
		})
	}
}

func TestGithubGitService_PostSummaryComment(t *testing.T) {
	tests := []struct {
		name           string
		req            gitsm.SummaryCommentRequest
		responseStatus int
		responseBody   string
		wantCommentID  string
		wantURL        string
		wantErrCode    int
	}{
		{
			name: "success posts issue comment",
			req: gitsm.SummaryCommentRequest{
				Ref:  gitsm.PullRequestRef{Owner: "owner", Repo: "repo", Number: 5},
				Body: "Review summary",
			},
			responseStatus: 201,
			responseBody:   `{"id":200,"html_url":"https://github.com/owner/repo/issues/5#issuecomment-200"}`,
			wantCommentID:  "200",
			wantURL:        "https://github.com/owner/repo/issues/5#issuecomment-200",
		},
		{
			name: "upstream error propagates",
			req: gitsm.SummaryCommentRequest{
				Ref:  gitsm.PullRequestRef{Owner: "owner", Repo: "repo", Number: 5},
				Body: "Review summary",
			},
			responseStatus: 403,
			responseBody:   `{"message":"Forbidden"}`,
			wantErrCode:    403,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := newGithubTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodPost, r.Method)
				assert.Equal(t, "/repos/owner/repo/issues/5/comments", r.URL.Path)
				var body map[string]interface{}
				require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
				assert.NotEmpty(t, body["body"])
				w.WriteHeader(tt.responseStatus)
				_, _ = w.Write([]byte(tt.responseBody))
			})

			service := newGithubServiceWithServer(server, "token")
			out, err := service.PostSummaryComment(mockCtx, tt.req)

			if tt.wantErrCode > 0 {
				require.NotNil(t, err)
				assert.Equal(t, tt.wantErrCode, err.GetHttpCode())
				return
			}
			require.Nil(t, err)
			assert.Equal(t, tt.wantCommentID, out.ProviderCommentID)
			assert.Equal(t, tt.wantURL, out.URL.String)
		})
	}
}

func TestGithubGitService_UpdateComment(t *testing.T) {
	tests := []struct {
		name           string
		ref            gitsm.CommentRef
		body           string
		responseStatus int
		responseBody   string
		wantErrCode    int
	}{
		{
			name: "success updates issue comment",
			ref: gitsm.CommentRef{
				Ref:               gitsm.PullRequestRef{Owner: "owner", Repo: "repo"},
				ProviderCommentID: "300",
			},
			body:           "Updated body",
			responseStatus: 200,
			responseBody:   `{"id":300}`,
		},
		{
			name: "upstream error propagates",
			ref: gitsm.CommentRef{
				Ref:               gitsm.PullRequestRef{Owner: "owner", Repo: "repo"},
				ProviderCommentID: "300",
			},
			body:           "Updated body",
			responseStatus: 404,
			responseBody:   `{"message":"Not Found"}`,
			wantErrCode:    404,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := newGithubTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "PATCH", r.Method)
				assert.Equal(t, "/repos/owner/repo/issues/comments/300", r.URL.Path)
				var body map[string]interface{}
				require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
				assert.NotEmpty(t, body["body"])
				w.WriteHeader(tt.responseStatus)
				_, _ = w.Write([]byte(tt.responseBody))
			})

			service := newGithubServiceWithServer(server, "token")
			err := service.UpdateComment(mockCtx, tt.ref, tt.body)

			if tt.wantErrCode > 0 {
				require.NotNil(t, err)
				assert.Equal(t, tt.wantErrCode, err.GetHttpCode())
				return
			}
			require.Nil(t, err)
		})
	}
}

func TestGithubGitService_ResolveComment_NoOp(t *testing.T) {
	service := &GithubGitService{}
	ref := gitsm.CommentRef{
		Ref:               gitsm.PullRequestRef{Owner: "owner", Repo: "repo"},
		ProviderCommentID: "123",
	}
	err := service.ResolveComment(mockCtx, ref)
	assert.Nil(t, err)
}

func newGithubTestServer(t *testing.T, handler http.HandlerFunc) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return server
}

func newGithubServiceWithServer(server *httptest.Server, token string) *GithubGitService {
	return &GithubGitService{
		meta: providerrpm.ProviderGithubMetadata{
			AuthMode: constant.ProviderAuthModeOAuth,
			OAuth:    &providerrpm.OAuthTokens{AccessToken: token},
		},
		http:    newHTTPClient(server.URL),
		signJWT: signGithubJWT,
		oauthAuth: &oauthAuthenticator{
			tokens: &providerrpm.OAuthTokens{AccessToken: token},
			client: &oauthClient{},
		},
	}
}

func TestGithubModelMappers(t *testing.T) {
	now := time.Now()
	t.Run("pull request mapper", func(t *testing.T) {
		input := githubPullRequest{
			Number:    1,
			Title:     "Title",
			Body:      "Body",
			State:     "closed",
			URL:       "https://github.test/pr/1",
			CreatedAt: now,
			UpdatedAt: now,
		}
		input.User.Login = "octocat"
		input.Head.Ref = "feature"
		input.Head.SHA = "head-sha"
		input.Base.Ref = "main"
		input.Base.SHA = "base-sha"

		got := input.toModel()

		assert.Equal(t, int64(1), got.Number)
		assert.Equal(t, constant.GitPullRequestStateClosed, got.State)
		assert.Equal(t, "octocat", got.Author)
		assert.Equal(t, "head-sha", got.HeadSHA)
		assert.True(t, got.CreatedAt.Valid)
	})

	t.Run("merged pull request mapper", func(t *testing.T) {
		got := githubPullRequest{Merged: true}.toModel()
		assert.Equal(t, constant.GitPullRequestStateMerged, got.State)
	})

	t.Run("changed file mapper", func(t *testing.T) {
		got := githubChangedFile{
			Filename:         "new.go",
			PreviousFilename: "old.go",
			Status:           "renamed",
			Additions:        2,
			Deletions:        1,
			Patch:            "@@",
		}.toModel()
		assert.Equal(t, "new.go", got.Path)
		assert.Equal(t, constant.GitFileChangeRenamed, got.ChangeType)
		assert.Equal(t, "old.go", got.PreviousPath.String)
		assert.Equal(t, "@@", got.Patch.String)
	})

	t.Run("repository mapper", func(t *testing.T) {
		input := githubRepository{
			ID:            99,
			Name:          "reviewly",
			FullName:      "miqdadyyy/reviewly",
			Private:       true,
			HTMLURL:       "https://github.test/reviewly",
			DefaultBranch: "main",
			Language:      "Go",
		}
		input.Owner.Login = "miqdadyyy"

		got := input.toRepoModel()

		assert.Equal(t, "99", got.ExternalID)
		assert.Equal(t, "miqdadyyy", got.Owner)
		assert.True(t, got.Private)
	})
}
