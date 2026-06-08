package implementation

import (
	"crypto/hmac"
	"crypto/sha256"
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

func TestBitbucketGitService_GetAccessTokenPAT(t *testing.T) {
	service := NewBitbucketGitService(
		providerrpm.ProviderBitbucketMetadata{
			AuthMode: constant.ProviderAuthModePAT,
			Token:    "pat-token",
		},
		nil,
	)

	token, err := service.GetAccessToken(mockCtx)

	require.Nil(t, err)
	assert.Equal(t, "pat-token", token.Token)
}

func TestBitbucketGitService_GetAccessTokenOAuth(t *testing.T) {
	future := time.Now().Add(time.Hour)
	service := NewBitbucketGitService(providerrpm.ProviderBitbucketMetadata{
		AuthMode: constant.ProviderAuthModeOAuth,
		OAuth:    &providerrpm.OAuthTokens{AccessToken: "oauth-access", ExpiresAt: &future},
	}, nil)

	token, err := service.GetAccessToken(mockCtx)

	require.Nil(t, err)
	assert.Equal(t, "oauth-access", token.Token)
}

func TestBitbucketGitService_VerifyWebhook(t *testing.T) {
	body := []byte(`{"event":"opened"}`)
	mac := hmac.New(sha256.New, []byte("secret"))
	mac.Write(body)
	signature := constant.GitHubSignaturePrefix + hex.EncodeToString(mac.Sum(nil))

	tests := []struct {
		name    string
		meta    providerrpm.ProviderBitbucketMetadata
		req     gitsm.WebhookRequest
		wantErr bool
	}{
		{
			name:    "missing secret fails closed",
			meta:    providerrpm.ProviderBitbucketMetadata{},
			req:     gitsm.WebhookRequest{Body: body},
			wantErr: true,
		},
		{
			name: "valid signature",
			meta: providerrpm.ProviderBitbucketMetadata{WebhookSecret: null.StringFrom("secret")},
			req: gitsm.WebhookRequest{
				Headers: map[string]string{"x-hub-signature": signature},
				Body:    body,
			},
		},
		{
			name: "invalid signature",
			meta: providerrpm.ProviderBitbucketMetadata{
				WebhookSecret: null.StringFrom("secret"),
			},
			req: gitsm.WebhookRequest{
				Headers: map[string]string{"x-hub-signature": "sha256=bad"},
				Body:    body,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := &BitbucketGitService{meta: tt.meta}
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

func TestBitbucketGitService_ParseWebhook(t *testing.T) {
	tests := []struct {
		name    string
		req     gitsm.WebhookRequest
		want    *gitsm.WebhookEvent
		wantErr bool
	}{
		{
			name: "unsupported event",
			req: gitsm.WebhookRequest{
				Headers: map[string]string{"x-event-key": "git:push"},
				Body:    []byte(`{}`),
			},
			want: &gitsm.WebhookEvent{
				Type:     constant.GitWebhookEventUnsupported,
				Provider: constant.ProviderTypeBitbucket,
			},
		},
		{
			name: "invalid json",
			req: gitsm.WebhookRequest{
				Headers: map[string]string{"x-event-key": "pullrequest:created"},
				Body:    []byte(`{`),
			},
			wantErr: true,
		},
		{
			name: "pull request opened from full name",
			req: gitsm.WebhookRequest{
				Headers: map[string]string{"x-event-key": "pullrequest:created"},
				Body: []byte(`{
				"pullrequest":{"id":1},
				"repository":{"name":"reviewly","full_name":"miqdadyyy/reviewly","workspace":{"slug":"ignored"}}
			}`),
			},
			want: &gitsm.WebhookEvent{
				Type:     constant.GitWebhookEventPullRequestOpened,
				Provider: constant.ProviderTypeBitbucket,
				Ref:      gitsm.PullRequestRef{Workspace: "miqdadyyy", Repo: "reviewly", Number: 1},
			},
		},
		{
			name: "pull request updated falls back to workspace slug",
			req: gitsm.WebhookRequest{
				Headers: map[string]string{"x-event-key": "pullrequest:updated"},
				Body: []byte(`{
				"pullrequest":{"id":2},
				"repository":{"name":"reviewly","workspace":{"slug":"miqdadyyy"}}
			}`),
			},
			want: &gitsm.WebhookEvent{
				Type:     constant.GitWebhookEventPullRequestUpdated,
				Provider: constant.ProviderTypeBitbucket,
				Ref:      gitsm.PullRequestRef{Workspace: "miqdadyyy", Repo: "reviewly", Number: 2},
			},
		},
	}

	service := &BitbucketGitService{}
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

func TestBitbucketGitService_CreateCheck(t *testing.T) {
	tests := []struct {
		name           string
		req            gitsm.CreateCheckRequest
		responseStatus int
		responseBody   string
		wantExternalID string
		wantErrCode    int
	}{
		{
			name: "success posts build status with default key",
			req: gitsm.CreateCheckRequest{
				Ref:     gitsm.PullRequestRef{Workspace: "ws", Repo: "repo"},
				HeadSHA: "abc123",
				Name:    "reviewly",
				Status:  constant.GitCheckStatusQueued,
			},
			responseStatus: 201,
			responseBody:   `{"key":"reviewly","state":"INPROGRESS"}`,
			wantExternalID: "abc123|reviewly",
		},
		{
			name: "custom name encodes into external id",
			req: gitsm.CreateCheckRequest{
				Ref:     gitsm.PullRequestRef{Workspace: "ws", Repo: "repo"},
				HeadSHA: "sha999",
				Name:    "my-check",
				Status:  constant.GitCheckStatusQueued,
			},
			responseStatus: 201,
			responseBody:   `{"key":"my-check","state":"INPROGRESS"}`,
			wantExternalID: "sha999|my-check",
		},
		{
			name: "upstream error propagates",
			req: gitsm.CreateCheckRequest{
				Ref:     gitsm.PullRequestRef{Workspace: "ws", Repo: "repo"},
				HeadSHA: "abc",
				Name:    "check",
				Status:  constant.GitCheckStatusQueued,
			},
			responseStatus: 400,
			responseBody:   `{"error":{"message":"Bad Request"}}`,
			wantErrCode:    502,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := newBitbucketTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodPost, r.Method)
				assert.Equal(
					t,
					"/repositories/ws/repo/commit/"+tt.req.HeadSHA+"/statuses/build",
					r.URL.Path,
				)
				var body map[string]interface{}
				require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
				assert.Equal(t, tt.req.Name, body["key"])
				assert.NotEmpty(t, body["state"])
				_, hasURL := body["url"]
				assert.False(t, hasURL)
				w.WriteHeader(tt.responseStatus)
				_, _ = w.Write([]byte(tt.responseBody))
			})

			service := newBitbucketServiceWithServer(server, "token")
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

func TestBitbucketGitService_UpdateCheck(t *testing.T) {
	tests := []struct {
		name           string
		checkRef       gitsm.CheckRef
		wantSHA        string
		wantKey        string
		req            gitsm.UpdateCheckRequest
		responseStatus int
		responseBody   string
		wantErrCode    int
	}{
		{
			name: "success updates build status",
			checkRef: gitsm.CheckRef{
				Ref:        gitsm.PullRequestRef{Workspace: "ws", Repo: "repo"},
				ExternalID: "abc123|reviewly",
			},
			wantSHA:        "abc123",
			wantKey:        "reviewly",
			req:            gitsm.UpdateCheckRequest{Status: constant.GitCheckStatusInProgress},
			responseStatus: 200,
			responseBody:   `{"state":"INPROGRESS"}`,
		},
		{
			name: "custom key round-trips through external id",
			checkRef: gitsm.CheckRef{
				Ref:        gitsm.PullRequestRef{Workspace: "ws", Repo: "repo"},
				ExternalID: "sha999|my-check",
			},
			wantSHA: "sha999",
			wantKey: "my-check",
			req: gitsm.UpdateCheckRequest{
				Status:     constant.GitCheckStatusCompleted,
				Conclusion: null.StringFrom("success"),
			},
			responseStatus: 200,
			responseBody:   `{"state":"SUCCESSFUL"}`,
		},
		{
			name: "backward compat: no delimiter falls back to PRReviewCheckName",
			checkRef: gitsm.CheckRef{
				Ref:        gitsm.PullRequestRef{Workspace: "ws", Repo: "repo"},
				ExternalID: "abc123",
			},
			wantSHA:        "abc123",
			wantKey:        constant.PRReviewCheckName,
			req:            gitsm.UpdateCheckRequest{Status: constant.GitCheckStatusInProgress},
			responseStatus: 200,
			responseBody:   `{"state":"INPROGRESS"}`,
		},
		{
			name: "upstream error propagates",
			checkRef: gitsm.CheckRef{
				Ref:        gitsm.PullRequestRef{Workspace: "ws", Repo: "repo"},
				ExternalID: "abc123|reviewly",
			},
			wantSHA:        "abc123",
			wantKey:        "reviewly",
			req:            gitsm.UpdateCheckRequest{Status: constant.GitCheckStatusCompleted},
			responseStatus: 404,
			responseBody:   `{"error":{"message":"Not Found"}}`,
			wantErrCode:    404,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := newBitbucketTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodPost, r.Method)
				assert.Equal(
					t,
					"/repositories/ws/repo/commit/"+tt.wantSHA+"/statuses/build",
					r.URL.Path,
				)
				var body map[string]interface{}
				require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
				assert.NotEmpty(t, body["state"])
				assert.Equal(t, tt.wantKey, body["key"])
				_, hasURL := body["url"]
				assert.False(t, hasURL)
				w.WriteHeader(tt.responseStatus)
				_, _ = w.Write([]byte(tt.responseBody))
			})

			service := newBitbucketServiceWithServer(server, "token")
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

func TestBitbucketGitService_PostInlineComment(t *testing.T) {
	tests := []struct {
		name           string
		req            gitsm.InlineCommentRequest
		responseStatus int
		responseBody   string
		wantCommentID  string
		wantErrCode    int
	}{
		{
			name: "success posts inline comment",
			req: gitsm.InlineCommentRequest{
				Ref:      gitsm.PullRequestRef{Workspace: "ws", Repo: "repo", Number: 3},
				FilePath: "main.go",
				Line:     10,
				Body:     "Inline comment",
			},
			responseStatus: 201,
			responseBody:   `{"id":77,"content":{"raw":"Inline comment"}}`,
			wantCommentID:  "77",
		},
		{
			name: "upstream error propagates",
			req: gitsm.InlineCommentRequest{
				Ref:      gitsm.PullRequestRef{Workspace: "ws", Repo: "repo", Number: 3},
				Body:     "comment",
				FilePath: "main.go",
				Line:     1,
			},
			responseStatus: 400,
			responseBody:   `{"error":{"message":"Bad Request"}}`,
			wantErrCode:    502,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := newBitbucketTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodPost, r.Method)
				assert.Equal(t, "/repositories/ws/repo/pullrequests/3/comments", r.URL.Path)
				var body map[string]interface{}
				require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
				content, ok := body["content"].(map[string]interface{})
				if ok {
					assert.NotEmpty(t, content["raw"])
				}
				if tt.req.FilePath != "" {
					inline, hasInline := body["inline"].(map[string]interface{})
					require.True(t, hasInline)
					assert.Equal(t, tt.req.FilePath, inline["path"])
				}
				w.WriteHeader(tt.responseStatus)
				_, _ = w.Write([]byte(tt.responseBody))
			})

			service := newBitbucketServiceWithServer(server, "token")
			out, err := service.PostInlineComment(mockCtx, tt.req)

			if tt.wantErrCode > 0 {
				require.NotNil(t, err)
				assert.Equal(t, tt.wantErrCode, err.GetHttpCode())
				return
			}
			require.Nil(t, err)
			assert.Equal(t, tt.wantCommentID, out.ProviderCommentID)
		})
	}
}

func TestBitbucketGitService_PostSummaryComment(t *testing.T) {
	tests := []struct {
		name           string
		req            gitsm.SummaryCommentRequest
		responseStatus int
		responseBody   string
		wantCommentID  string
		wantErrCode    int
	}{
		{
			name: "success posts summary comment",
			req: gitsm.SummaryCommentRequest{
				Ref:  gitsm.PullRequestRef{Workspace: "ws", Repo: "repo", Number: 3},
				Body: "Summary comment",
			},
			responseStatus: 201,
			responseBody:   `{"id":88,"content":{"raw":"Summary comment"}}`,
			wantCommentID:  "88",
		},
		{
			name: "upstream error propagates",
			req: gitsm.SummaryCommentRequest{
				Ref:  gitsm.PullRequestRef{Workspace: "ws", Repo: "repo", Number: 3},
				Body: "Summary comment",
			},
			responseStatus: 403,
			responseBody:   `{"error":{"message":"Forbidden"}}`,
			wantErrCode:    403,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := newBitbucketTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodPost, r.Method)
				assert.Equal(t, "/repositories/ws/repo/pullrequests/3/comments", r.URL.Path)
				var body map[string]interface{}
				require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
				content, ok := body["content"].(map[string]interface{})
				require.True(t, ok)
				assert.NotEmpty(t, content["raw"])
				_, hasInline := body["inline"]
				assert.False(t, hasInline)
				w.WriteHeader(tt.responseStatus)
				_, _ = w.Write([]byte(tt.responseBody))
			})

			service := newBitbucketServiceWithServer(server, "token")
			out, err := service.PostSummaryComment(mockCtx, tt.req)

			if tt.wantErrCode > 0 {
				require.NotNil(t, err)
				assert.Equal(t, tt.wantErrCode, err.GetHttpCode())
				return
			}
			require.Nil(t, err)
			assert.Equal(t, tt.wantCommentID, out.ProviderCommentID)
		})
	}
}

func TestBitbucketGitService_UpdateComment(t *testing.T) {
	tests := []struct {
		name           string
		ref            gitsm.CommentRef
		body           string
		responseStatus int
		responseBody   string
		wantErrCode    int
	}{
		{
			name: "success updates comment",
			ref: gitsm.CommentRef{
				Ref:               gitsm.PullRequestRef{Workspace: "ws", Repo: "repo", Number: 3},
				ProviderCommentID: "77",
			},
			body:           "Updated",
			responseStatus: 200,
			responseBody:   `{"id":77}`,
		},
		{
			name: "upstream error propagates",
			ref: gitsm.CommentRef{
				Ref:               gitsm.PullRequestRef{Workspace: "ws", Repo: "repo", Number: 3},
				ProviderCommentID: "77",
			},
			body:           "Updated",
			responseStatus: 404,
			responseBody:   `{"error":{"message":"Not Found"}}`,
			wantErrCode:    404,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := newBitbucketTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodPut, r.Method)
				assert.Equal(t, "/repositories/ws/repo/pullrequests/3/comments/77", r.URL.Path)
				var body map[string]interface{}
				require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
				content, ok := body["content"].(map[string]interface{})
				require.True(t, ok)
				assert.NotEmpty(t, content["raw"])
				w.WriteHeader(tt.responseStatus)
				_, _ = w.Write([]byte(tt.responseBody))
			})

			service := newBitbucketServiceWithServer(server, "token")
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

func TestBitbucketGitService_ResolveComment(t *testing.T) {
	tests := []struct {
		name           string
		ref            gitsm.CommentRef
		responseStatus int
		responseBody   string
		wantErrCode    int
	}{
		{
			name: "success resolves comment",
			ref: gitsm.CommentRef{
				Ref:               gitsm.PullRequestRef{Workspace: "ws", Repo: "repo", Number: 3},
				ProviderCommentID: "77",
			},
			responseStatus: 200,
			responseBody:   `{}`,
		},
		{
			name: "upstream error propagates",
			ref: gitsm.CommentRef{
				Ref:               gitsm.PullRequestRef{Workspace: "ws", Repo: "repo", Number: 3},
				ProviderCommentID: "77",
			},
			responseStatus: 404,
			responseBody:   `{"error":{"message":"Not Found"}}`,
			wantErrCode:    404,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := newBitbucketTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodPost, r.Method)
				assert.Equal(
					t,
					"/repositories/ws/repo/pullrequests/3/comments/77/resolve",
					r.URL.Path,
				)
				w.WriteHeader(tt.responseStatus)
				_, _ = w.Write([]byte(tt.responseBody))
			})

			service := newBitbucketServiceWithServer(server, "token")
			err := service.ResolveComment(mockCtx, tt.ref)

			if tt.wantErrCode > 0 {
				require.NotNil(t, err)
				assert.Equal(t, tt.wantErrCode, err.GetHttpCode())
				return
			}
			require.Nil(t, err)
		})
	}
}

func newBitbucketTestServer(t *testing.T, handler http.HandlerFunc) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return server
}

func newBitbucketServiceWithServer(server *httptest.Server, token string) *BitbucketGitService {
	return &BitbucketGitService{
		meta: providerrpm.ProviderBitbucketMetadata{
			AuthMode: constant.ProviderAuthModePAT,
			Token:    token,
		},
		http: newHTTPClient(server.URL),
	}
}

func TestBitbucketHelpers(t *testing.T) {
	t.Run("map events", func(t *testing.T) {
		assert.Equal(
			t,
			constant.GitWebhookEventPullRequestOpened,
			mapBitbucketEvent("pullrequest:created"),
		)
		assert.Equal(
			t,
			constant.GitWebhookEventPullRequestUpdated,
			mapBitbucketEvent("pullrequest:updated"),
		)
		assert.Equal(t, constant.GitWebhookEventUnsupported, mapBitbucketEvent("git:push"))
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
		assert.Equal(t, constant.GitPullRequestStateMerged, got.State)
		assert.Equal(t, "octo", got.Author)
		assert.Equal(t, "head", got.HeadSHA)
		assert.Equal(t, "base", got.BaseSHA)
		assert.Equal(t, "https://bitbucket.test/pr/11", got.URL)
	})

	t.Run("declined pull request maps to closed", func(t *testing.T) {
		got := bitbucketPullRequest{State: "DECLINED"}.toModel()
		assert.Equal(t, constant.GitPullRequestStateClosed, got.State)
	})

	t.Run("repository mapper", func(t *testing.T) {
		input := bitbucketRepository{
			UUID:      "{uuid}",
			Name:      "reviewly",
			FullName:  "miqdadyyy/reviewly",
			IsPrivate: true,
			Language:  "Go",
		}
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

func TestMapBitbucketCheckStatus(t *testing.T) {
	assert.Equal(t, "INPROGRESS", mapBitbucketCheckStatus(constant.GitCheckStatusQueued, ""))
	assert.Equal(t, "INPROGRESS", mapBitbucketCheckStatus(constant.GitCheckStatusInProgress, ""))
	assert.Equal(
		t,
		"SUCCESSFUL",
		mapBitbucketCheckStatus(
			constant.GitCheckStatusCompleted,
			string(constant.GitCheckConclusionSuccess),
		),
	)
	assert.Equal(
		t,
		"FAILED",
		mapBitbucketCheckStatus(
			constant.GitCheckStatusCompleted,
			string(constant.GitCheckConclusionFailure),
		),
	)
	assert.Equal(
		t,
		"STOPPED",
		mapBitbucketCheckStatus(
			constant.GitCheckStatusCompleted,
			string(constant.GitCheckConclusionCancelled),
		),
	)
	assert.Equal(t, "FAILED", mapBitbucketCheckStatus(constant.GitCheckStatusCompleted, ""))
	assert.Equal(t, "INPROGRESS", mapBitbucketCheckStatus("unknown", ""))
}

func TestBitbucketCheckIDHelpers(t *testing.T) {
	encoded := encodeBitbucketCheckID("sha123", "my-check")
	assert.Equal(t, "sha123|my-check", encoded)

	sha, key := decodeBitbucketCheckID("sha123|my-check")
	assert.Equal(t, "sha123", sha)
	assert.Equal(t, "my-check", key)

	sha, key = decodeBitbucketCheckID("sha123")
	assert.Equal(t, "sha123", sha)
	assert.Equal(t, constant.PRReviewCheckName, key)
}
