package implementation

import (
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

func TestGitlabGitService_GetAccessTokenPAT(t *testing.T) {
	service := NewGitlabGitService(
		providerrpm.ProviderGitlabMetadata{
			AuthMode: constant.ProviderAuthModePAT,
			Token:    "pat-token",
		},
		nil,
	)

	token, err := service.GetAccessToken(mockCtx)

	require.Nil(t, err)
	assert.Equal(t, "pat-token", token.Token)
}

func TestGitlabGitService_GetAccessTokenOAuth(t *testing.T) {
	future := time.Now().Add(time.Hour)
	service := NewGitlabGitService(providerrpm.ProviderGitlabMetadata{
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

func TestGitlabGitService_VerifyWebhook(t *testing.T) {
	tests := []struct {
		name    string
		meta    providerrpm.ProviderGitlabMetadata
		req     gitsm.WebhookRequest
		wantErr bool
	}{
		{
			name:    "missing secret fails closed",
			meta:    providerrpm.ProviderGitlabMetadata{},
			req:     gitsm.WebhookRequest{},
			wantErr: true,
		},
		{
			name: "valid token",
			meta: providerrpm.ProviderGitlabMetadata{WebhookSecret: null.StringFrom("secret")},
			req:  gitsm.WebhookRequest{Headers: map[string]string{"x-gitlab-token": "secret"}},
		},
		{
			name:    "invalid token",
			meta:    providerrpm.ProviderGitlabMetadata{WebhookSecret: null.StringFrom("secret")},
			req:     gitsm.WebhookRequest{Headers: map[string]string{"x-gitlab-token": "bad"}},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := &GitlabGitService{meta: tt.meta}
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

func TestGitlabGitService_ParseWebhook(t *testing.T) {
	tests := []struct {
		name    string
		req     gitsm.WebhookRequest
		want    *gitsm.WebhookEvent
		wantErr bool
	}{
		{
			name: "unsupported event",
			req: gitsm.WebhookRequest{
				Headers: map[string]string{"x-gitlab-event": "Push"},
				Body:    []byte(`{}`),
			},
			want: &gitsm.WebhookEvent{
				Type:     constant.GitWebhookEventUnsupported,
				Provider: constant.ProviderTypeGitLab,
			},
		},
		{
			name: "invalid json",
			req: gitsm.WebhookRequest{
				Headers: map[string]string{"x-gitlab-event": "Merge Request Hook"},
				Body:    []byte(`{`),
			},
			wantErr: true,
		},
		{
			name: "merge request opened",
			req: gitsm.WebhookRequest{
				Headers: map[string]string{"x-gitlab-event": "Merge Request Hook"},
				Body: []byte(`{
				"object_attributes":{"iid":7,"action":"open"},
				"project":{"id":42}
			}`),
			},
			want: &gitsm.WebhookEvent{
				Type:     constant.GitWebhookEventPullRequestOpened,
				Provider: constant.ProviderTypeGitLab,
				Ref:      gitsm.PullRequestRef{ProjectID: "42", Number: 7},
			},
		},
	}

	service := &GitlabGitService{}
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

func TestGitlabGitService_CreateCheck(t *testing.T) {
	tests := []struct {
		name           string
		req            gitsm.CreateCheckRequest
		responseStatus int
		responseBody   string
		wantExternalID string
		wantErrCode    int
	}{
		{
			name: "success posts commit status with default name",
			req: gitsm.CreateCheckRequest{
				Ref:     gitsm.PullRequestRef{ProjectID: "42"},
				HeadSHA: "abc123",
				Name:    "reviewly",
				Status:  constant.GitCheckStatusQueued,
			},
			responseStatus: 201,
			responseBody:   `{"id":0,"sha":"abc123","status":"pending"}`,
			wantExternalID: "abc123|reviewly",
		},
		{
			name: "custom name encodes into external id",
			req: gitsm.CreateCheckRequest{
				Ref:     gitsm.PullRequestRef{ProjectID: "42"},
				HeadSHA: "sha999",
				Name:    "my-check",
				Status:  constant.GitCheckStatusQueued,
			},
			responseStatus: 201,
			responseBody:   `{"id":0,"sha":"sha999","status":"pending"}`,
			wantExternalID: "sha999|my-check",
		},
		{
			name: "upstream error propagates",
			req: gitsm.CreateCheckRequest{
				Ref:     gitsm.PullRequestRef{ProjectID: "42"},
				HeadSHA: "abc",
				Name:    "check",
				Status:  constant.GitCheckStatusQueued,
			},
			responseStatus: 403,
			responseBody:   `{"message":"Forbidden"}`,
			wantErrCode:    403,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := newGitlabTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodPost, r.Method)
				assert.Equal(t, "/api/v4/projects/42/statuses/"+tt.req.HeadSHA, r.URL.Path)
				var body map[string]interface{}
				require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
				assert.NotEmpty(t, body["state"])
				assert.Equal(t, tt.req.Name, body["name"])
				w.WriteHeader(tt.responseStatus)
				_, _ = w.Write([]byte(tt.responseBody))
			})

			service := newGitlabServiceWithServer(server, "pat-token")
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

func TestGitlabGitService_UpdateCheck(t *testing.T) {
	tests := []struct {
		name           string
		checkRef       gitsm.CheckRef
		wantSHA        string
		wantName       string
		req            gitsm.UpdateCheckRequest
		responseStatus int
		responseBody   string
		wantErrCode    int
	}{
		{
			name: "success posts updated commit status",
			checkRef: gitsm.CheckRef{
				Ref:        gitsm.PullRequestRef{ProjectID: "42"},
				ExternalID: "abc123|reviewly",
			},
			wantSHA:        "abc123",
			wantName:       "reviewly",
			req:            gitsm.UpdateCheckRequest{Status: constant.GitCheckStatusInProgress},
			responseStatus: 201,
			responseBody:   `{"status":"running"}`,
		},
		{
			name: "custom name round-trips through external id",
			checkRef: gitsm.CheckRef{
				Ref:        gitsm.PullRequestRef{ProjectID: "42"},
				ExternalID: "sha999|my-check",
			},
			wantSHA:  "sha999",
			wantName: "my-check",
			req: gitsm.UpdateCheckRequest{
				Status:     constant.GitCheckStatusCompleted,
				Conclusion: null.StringFrom("success"),
			},
			responseStatus: 201,
			responseBody:   `{"status":"success"}`,
		},
		{
			name: "backward compat: no delimiter falls back to PRReviewCheckName",
			checkRef: gitsm.CheckRef{
				Ref:        gitsm.PullRequestRef{ProjectID: "42"},
				ExternalID: "abc123",
			},
			wantSHA:        "abc123",
			wantName:       constant.PRReviewCheckName,
			req:            gitsm.UpdateCheckRequest{Status: constant.GitCheckStatusInProgress},
			responseStatus: 201,
			responseBody:   `{"status":"running"}`,
		},
		{
			name: "upstream error propagates",
			checkRef: gitsm.CheckRef{
				Ref:        gitsm.PullRequestRef{ProjectID: "42"},
				ExternalID: "abc123|reviewly",
			},
			wantSHA:        "abc123",
			wantName:       "reviewly",
			req:            gitsm.UpdateCheckRequest{Status: constant.GitCheckStatusCompleted},
			responseStatus: 404,
			responseBody:   `{"message":"Not Found"}`,
			wantErrCode:    404,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := newGitlabTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodPost, r.Method)
				assert.Equal(t, "/api/v4/projects/42/statuses/"+tt.wantSHA, r.URL.Path)
				var body map[string]interface{}
				require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
				assert.NotEmpty(t, body["state"])
				assert.Equal(t, tt.wantName, body["name"])
				w.WriteHeader(tt.responseStatus)
				_, _ = w.Write([]byte(tt.responseBody))
			})

			service := newGitlabServiceWithServer(server, "pat-token")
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

func TestGitlabGitService_PostInlineComment(t *testing.T) {
	tests := []struct {
		name           string
		req            gitsm.InlineCommentRequest
		responseStatus int
		responseBody   string
		wantCommentID  string
		wantThreadID   string
		wantErrCode    int
	}{
		{
			name: "success creates discussion",
			req: gitsm.InlineCommentRequest{
				Ref:      gitsm.PullRequestRef{ProjectID: "42", Number: 7},
				HeadSHA:  "headsha",
				FilePath: "main.go",
				Line:     5,
				Body:     "Nice code",
			},
			responseStatus: 201,
			responseBody:   `{"id":"disc-1","notes":[{"id":10,"body":"Nice code"}]}`,
			wantCommentID:  "10",
			wantThreadID:   "disc-1",
		},
		{
			name: "upstream error propagates",
			req: gitsm.InlineCommentRequest{
				Ref:     gitsm.PullRequestRef{ProjectID: "42", Number: 7},
				Body:    "comment",
				HeadSHA: "headsha",
			},
			responseStatus: 400,
			responseBody:   `{"message":"Bad Request"}`,
			wantErrCode:    502,
		},
		{
			name: "empty notes in response returns bad gateway",
			req: gitsm.InlineCommentRequest{
				Ref:     gitsm.PullRequestRef{ProjectID: "42", Number: 7},
				HeadSHA: "headsha",
				Body:    "comment",
			},
			responseStatus: 201,
			responseBody:   `{"id":"disc-2","notes":[]}`,
			wantErrCode:    502,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := newGitlabTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodPost, r.Method)
				assert.Equal(t, "/api/v4/projects/42/merge_requests/7/discussions", r.URL.Path)
				var body map[string]interface{}
				require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
				assert.NotEmpty(t, body["body"])
				pos, ok := body["position"].(map[string]interface{})
				if ok {
					assert.Equal(t, "text", pos["position_type"])
				}
				w.WriteHeader(tt.responseStatus)
				_, _ = w.Write([]byte(tt.responseBody))
			})

			service := newGitlabServiceWithServer(server, "pat-token")
			out, err := service.PostInlineComment(mockCtx, tt.req)

			if tt.wantErrCode > 0 {
				require.NotNil(t, err)
				assert.Equal(t, tt.wantErrCode, err.GetHttpCode())
				return
			}
			require.Nil(t, err)
			assert.Equal(t, tt.wantCommentID, out.ProviderCommentID)
			assert.Equal(t, tt.wantThreadID, out.ProviderThreadID.String)
		})
	}
}

func TestGitlabGitService_PostSummaryComment(t *testing.T) {
	tests := []struct {
		name           string
		req            gitsm.SummaryCommentRequest
		responseStatus int
		responseBody   string
		wantCommentID  string
		wantErrCode    int
	}{
		{
			name: "success creates MR note",
			req: gitsm.SummaryCommentRequest{
				Ref:  gitsm.PullRequestRef{ProjectID: "42", Number: 7},
				Body: "Summary",
			},
			responseStatus: 201,
			responseBody:   `{"id":55,"body":"Summary"}`,
			wantCommentID:  "55",
		},
		{
			name: "upstream error propagates",
			req: gitsm.SummaryCommentRequest{
				Ref:  gitsm.PullRequestRef{ProjectID: "42", Number: 7},
				Body: "Summary",
			},
			responseStatus: 403,
			responseBody:   `{"message":"Forbidden"}`,
			wantErrCode:    403,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := newGitlabTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodPost, r.Method)
				assert.Equal(t, "/api/v4/projects/42/merge_requests/7/notes", r.URL.Path)
				var body map[string]interface{}
				require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
				assert.NotEmpty(t, body["body"])
				w.WriteHeader(tt.responseStatus)
				_, _ = w.Write([]byte(tt.responseBody))
			})

			service := newGitlabServiceWithServer(server, "pat-token")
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

func TestGitlabGitService_UpdateComment(t *testing.T) {
	tests := []struct {
		name           string
		ref            gitsm.CommentRef
		body           string
		responseStatus int
		responseBody   string
		wantErrCode    int
	}{
		{
			name: "success updates MR note",
			ref: gitsm.CommentRef{
				Ref:               gitsm.PullRequestRef{ProjectID: "42", Number: 7},
				ProviderCommentID: "55",
			},
			body:           "Updated",
			responseStatus: 200,
			responseBody:   `{"id":55}`,
		},
		{
			name: "upstream error propagates",
			ref: gitsm.CommentRef{
				Ref:               gitsm.PullRequestRef{ProjectID: "42", Number: 7},
				ProviderCommentID: "55",
			},
			body:           "Updated",
			responseStatus: 404,
			responseBody:   `{"message":"Not Found"}`,
			wantErrCode:    404,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := newGitlabTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodPut, r.Method)
				assert.Equal(t, "/api/v4/projects/42/merge_requests/7/notes/55", r.URL.Path)
				var body map[string]interface{}
				require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
				assert.NotEmpty(t, body["body"])
				w.WriteHeader(tt.responseStatus)
				_, _ = w.Write([]byte(tt.responseBody))
			})

			service := newGitlabServiceWithServer(server, "pat-token")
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

func TestGitlabGitService_ResolveComment(t *testing.T) {
	tests := []struct {
		name           string
		ref            gitsm.CommentRef
		responseStatus int
		responseBody   string
		wantErrCode    int
	}{
		{
			name: "success resolves discussion",
			ref: gitsm.CommentRef{
				Ref:              gitsm.PullRequestRef{ProjectID: "42", Number: 7},
				ProviderThreadID: null.StringFrom("disc-1"),
			},
			responseStatus: 200,
			responseBody:   `{"id":"disc-1","resolved":true}`,
		},
		{
			name:        "missing thread id returns bad request",
			ref:         gitsm.CommentRef{Ref: gitsm.PullRequestRef{ProjectID: "42", Number: 7}},
			wantErrCode: 400,
		},
		{
			name: "upstream error propagates",
			ref: gitsm.CommentRef{
				Ref:              gitsm.PullRequestRef{ProjectID: "42", Number: 7},
				ProviderThreadID: null.StringFrom("disc-x"),
			},
			responseStatus: 404,
			responseBody:   `{"message":"Not Found"}`,
			wantErrCode:    404,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var server *httptest.Server
			if tt.ref.ProviderThreadID.Valid {
				server = newGitlabTestServer(t, func(w http.ResponseWriter, r *http.Request) {
					assert.Equal(t, http.MethodPut, r.Method)
					assert.Contains(t, r.URL.Path, "/discussions/")
					var body map[string]interface{}
					require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
					assert.Equal(t, true, body["resolved"])
					w.WriteHeader(tt.responseStatus)
					_, _ = w.Write([]byte(tt.responseBody))
				})
			}

			var service *GitlabGitService
			if server != nil {
				service = newGitlabServiceWithServer(server, "pat-token")
			} else {
				service = &GitlabGitService{
					meta: providerrpm.ProviderGitlabMetadata{
						AuthMode: constant.ProviderAuthModePAT,
						Token:    "pat-token",
					},
				}
			}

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

func newGitlabTestServer(t *testing.T, handler http.HandlerFunc) *httptest.Server {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return server
}

func newGitlabServiceWithServer(server *httptest.Server, token string) *GitlabGitService {
	return &GitlabGitService{
		meta: providerrpm.ProviderGitlabMetadata{
			AuthMode: constant.ProviderAuthModePAT,
			Token:    token,
		},
		http: newHTTPClient(server.URL + "/api/v4"),
	}
}

func TestGitlabHelpers(t *testing.T) {
	t.Run("map actions", func(t *testing.T) {
		assert.Equal(t, constant.GitWebhookEventPullRequestOpened, mapGitlabAction("open"))
		assert.Equal(t, constant.GitWebhookEventPullRequestOpened, mapGitlabAction("reopen"))
		assert.Equal(t, constant.GitWebhookEventPullRequestUpdated, mapGitlabAction("update"))
		assert.Equal(t, constant.GitWebhookEventUnsupported, mapGitlabAction("close"))
	})

	t.Run("map change types", func(t *testing.T) {
		assert.Equal(
			t,
			constant.GitFileChangeAdded,
			mapGitlabChangeType(gitlabChange{NewFile: true}),
		)
		assert.Equal(
			t,
			constant.GitFileChangeRemoved,
			mapGitlabChangeType(gitlabChange{DeletedFile: true}),
		)
		assert.Equal(
			t,
			constant.GitFileChangeRenamed,
			mapGitlabChangeType(gitlabChange{RenamedFile: true, OldPath: "old", NewPath: "new"}),
		)
		assert.Equal(t, constant.GitFileChangeModified, mapGitlabChangeType(gitlabChange{}))
	})
}

func TestGitlabModelMappers(t *testing.T) {
	t.Run("merge request mapper falls back to sha", func(t *testing.T) {
		input := gitlabMergeRequest{IID: 5, State: "merged", SHA: "fallback"}
		input.Author.Username = "author"

		got := input.toModel()

		assert.Equal(t, int64(5), got.Number)
		assert.Equal(t, constant.GitPullRequestStateMerged, got.State)
		assert.Equal(t, "author", got.Author)
		assert.Equal(t, "fallback", got.HeadSHA)
	})

	t.Run("merge request mapper closed state", func(t *testing.T) {
		got := gitlabMergeRequest{State: "locked"}.toModel()
		assert.Equal(t, constant.GitPullRequestStateClosed, got.State)
	})

	t.Run("change mapper", func(t *testing.T) {
		got := gitlabChange{
			OldPath:     "old.go",
			NewPath:     "new.go",
			RenamedFile: true,
			Diff:        "@@",
		}.toModel()
		assert.Equal(t, "new.go", got.Path)
		assert.Equal(t, constant.GitFileChangeRenamed, got.ChangeType)
		assert.Equal(t, "old.go", got.PreviousPath.String)
		assert.Equal(t, "@@", got.Patch.String)
	})

	t.Run("project mapper", func(t *testing.T) {
		input := gitlabProject{
			ID:                9,
			Name:              "reviewly",
			PathWithNamespace: "miqdadyyy/reviewly",
			DefaultBranch:     "main",
			Visibility:        "private",
			WebURL:            "https://gitlab.test/reviewly",
		}
		input.Namespace.Path = "miqdadyyy"

		got := input.toRepoModel()

		assert.Equal(t, "9", got.ExternalID)
		assert.Equal(t, "miqdadyyy/reviewly", got.FullName)
		assert.True(t, got.Private)
	})
}

func TestMapGitlabCheckStatus(t *testing.T) {
	assert.Equal(t, "pending", mapGitlabCheckStatus(constant.GitCheckStatusQueued, ""))
	assert.Equal(t, "running", mapGitlabCheckStatus(constant.GitCheckStatusInProgress, ""))
	assert.Equal(
		t,
		"success",
		mapGitlabCheckStatus(
			constant.GitCheckStatusCompleted,
			string(constant.GitCheckConclusionSuccess),
		),
	)
	assert.Equal(
		t,
		"failed",
		mapGitlabCheckStatus(
			constant.GitCheckStatusCompleted,
			string(constant.GitCheckConclusionFailure),
		),
	)
	assert.Equal(
		t,
		"canceled",
		mapGitlabCheckStatus(
			constant.GitCheckStatusCompleted,
			string(constant.GitCheckConclusionCancelled),
		),
	)
	assert.Equal(t, "failed", mapGitlabCheckStatus(constant.GitCheckStatusCompleted, ""))
	assert.Equal(t, "pending", mapGitlabCheckStatus("unknown", ""))
}

func TestGitlabCheckIDHelpers(t *testing.T) {
	encoded := encodeGitlabCheckID("sha123", "my-check")
	assert.Equal(t, "sha123|my-check", encoded)

	sha, name := decodeGitlabCheckID("sha123|my-check")
	assert.Equal(t, "sha123", sha)
	assert.Equal(t, "my-check", name)

	sha, name = decodeGitlabCheckID("sha123")
	assert.Equal(t, "sha123", sha)
	assert.Equal(t, constant.PRReviewCheckName, name)
}
