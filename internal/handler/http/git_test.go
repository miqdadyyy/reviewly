package http

import (
	stderrors "errors"
	"net/http"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/miqdadyyy/reviewly/internal/pkg/errors"
	gitucm "github.com/miqdadyyy/reviewly/internal/usecase/git/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestHandleListGitRepositories(t *testing.T) {
	tests := []struct {
		name       string
		mock       func(ta testApp)
		wantStatus int
	}{
		{
			name: "[success] returns 200",
			mock: func(ta testApp) {
				ta.gitUsecase.On("ListGitRepositories", mock.Anything).
					Return(gitucm.ListGitRepositoriesResponse{}, nil)
			},
			wantStatus: fiber.StatusOK,
		},
		{
			name: "[failed] usecase error surfaces http code",
			mock: func(ta testApp) {
				ta.gitUsecase.On("ListGitRepositories", mock.Anything).
					Return(gitucm.ListGitRepositoriesResponse{}, errors.New(fiber.StatusInternalServerError, stderrors.New("db error")))
			},
			wantStatus: fiber.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ta := newTestApp(t)
			ta.app.Get("/git/repositories", ta.handler.HandleListGitRepositories)
			tt.mock(ta)

			resp := performRequest(t, ta.app, http.MethodGet, "/git/repositories", nil, "")

			assert.Equal(t, tt.wantStatus, resp.StatusCode)
		})
	}
}

func TestHandleDisconnectGitRepository(t *testing.T) {
	tests := []struct {
		name       string
		url        string
		mock       func(ta testApp)
		wantStatus int
	}{
		{
			name: "[success] returns 200",
			url:  "/git/repositories/12",
			mock: func(ta testApp) {
				ta.gitUsecase.On("DisconnectGitRepository", mock.Anything, gitucm.DisconnectGitRepositoryRequest{ID: 12}).
					Return(nil)
			},
			wantStatus: fiber.StatusOK,
		},
		{
			name:       "[failed] invalid id returns 400",
			url:        "/git/repositories/abc",
			mock:       func(ta testApp) {},
			wantStatus: fiber.StatusBadRequest,
		},
		{
			name: "[failed] usecase error surfaces http code",
			url:  "/git/repositories/1",
			mock: func(ta testApp) {
				ta.gitUsecase.On("DisconnectGitRepository", mock.Anything, gitucm.DisconnectGitRepositoryRequest{ID: 1}).
					Return(errors.New(fiber.StatusNotFound, stderrors.New("repo not found")))
			},
			wantStatus: fiber.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ta := newTestApp(t)
			ta.app.Delete("/git/repositories/:id", ta.handler.HandleDisconnectGitRepository)
			tt.mock(ta)

			resp := performRequest(t, ta.app, http.MethodDelete, tt.url, nil, "")

			assert.Equal(t, tt.wantStatus, resp.StatusCode)
		})
	}
}

func TestHandleUpdateGitRepositoryStatus(t *testing.T) {
	tests := []struct {
		name        string
		url         string
		body        string
		contentType string
		mock        func(ta testApp)
		wantStatus  int
	}{
		{
			name:        "[success] returns 200",
			url:         "/git/repositories/2/status",
			body:        `{"status":1}`,
			contentType: fiber.MIMEApplicationJSON,
			mock: func(ta testApp) {
				ta.gitUsecase.On("UpdateGitRepositoryStatus", mock.Anything, mock.MatchedBy(func(req gitucm.UpdateGitRepositoryStatusRequest) bool {
					return req.ID == 2 && req.Status == 1
				})).
					Return(nil)
			},
			wantStatus: fiber.StatusOK,
		},
		{
			name:        "[failed] invalid id returns 400",
			url:         "/git/repositories/abc/status",
			body:        `{"status":1}`,
			contentType: fiber.MIMEApplicationJSON,
			mock:        func(ta testApp) {},
			wantStatus:  fiber.StatusBadRequest,
		},
		{
			name:        "[failed] invalid json body returns 400",
			url:         "/git/repositories/1/status",
			body:        `not-json`,
			contentType: fiber.MIMEApplicationJSON,
			mock:        func(ta testApp) {},
			wantStatus:  fiber.StatusBadRequest,
		},
		{
			name:        "[failed] missing required status returns 422",
			url:         "/git/repositories/1/status",
			body:        `{}`,
			contentType: fiber.MIMEApplicationJSON,
			mock:        func(ta testApp) {},
			wantStatus:  fiber.StatusUnprocessableEntity,
		},
		{
			name:        "[failed] usecase error surfaces http code",
			url:         "/git/repositories/3/status",
			body:        `{"status":1}`,
			contentType: fiber.MIMEApplicationJSON,
			mock: func(ta testApp) {
				ta.gitUsecase.On("UpdateGitRepositoryStatus", mock.Anything, mock.Anything).
					Return(errors.New(fiber.StatusNotFound, stderrors.New("not found")))
			},
			wantStatus: fiber.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ta := newTestApp(t)
			ta.app.Put("/git/repositories/:id/status", ta.handler.HandleUpdateGitRepositoryStatus)
			tt.mock(ta)

			resp := performRequest(
				t,
				ta.app,
				http.MethodPut,
				tt.url,
				strings.NewReader(tt.body),
				tt.contentType,
			)

			assert.Equal(t, tt.wantStatus, resp.StatusCode)
		})
	}
}

func TestHandleUpdateGitRepositoryAIConnector(t *testing.T) {
	tests := []struct {
		name        string
		url         string
		body        string
		contentType string
		mock        func(ta testApp)
		wantStatus  int
	}{
		{
			name:        "[success] returns 200",
			url:         "/git/repositories/5/ai-connector",
			body:        `{}`,
			contentType: fiber.MIMEApplicationJSON,
			mock: func(ta testApp) {
				ta.gitUsecase.On("UpdateGitRepositoryAIConnector", mock.Anything, mock.MatchedBy(func(req gitucm.UpdateGitRepositoryAIConnectorRequest) bool {
					return req.ID == 5
				})).
					Return(nil)
			},
			wantStatus: fiber.StatusOK,
		},
		{
			name:        "[failed] invalid id returns 400",
			url:         "/git/repositories/abc/ai-connector",
			body:        `{}`,
			contentType: fiber.MIMEApplicationJSON,
			mock:        func(ta testApp) {},
			wantStatus:  fiber.StatusBadRequest,
		},
		{
			name:        "[failed] invalid json body returns 400",
			url:         "/git/repositories/1/ai-connector",
			body:        `not-json`,
			contentType: fiber.MIMEApplicationJSON,
			mock:        func(ta testApp) {},
			wantStatus:  fiber.StatusBadRequest,
		},
		{
			name:        "[failed] usecase error surfaces http code",
			url:         "/git/repositories/6/ai-connector",
			body:        `{}`,
			contentType: fiber.MIMEApplicationJSON,
			mock: func(ta testApp) {
				ta.gitUsecase.On("UpdateGitRepositoryAIConnector", mock.Anything, mock.Anything).
					Return(errors.New(fiber.StatusInternalServerError, stderrors.New("update failed")))
			},
			wantStatus: fiber.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ta := newTestApp(t)
			ta.app.Put(
				"/git/repositories/:id/ai-connector",
				ta.handler.HandleUpdateGitRepositoryAIConnector,
			)
			tt.mock(ta)

			resp := performRequest(
				t,
				ta.app,
				http.MethodPut,
				tt.url,
				strings.NewReader(tt.body),
				tt.contentType,
			)

			assert.Equal(t, tt.wantStatus, resp.StatusCode)
		})
	}
}

func TestHandleRegisterGitProvider(t *testing.T) {
	tests := []struct {
		name        string
		body        string
		contentType string
		mock        func(ta testApp)
		wantStatus  int
	}{
		{
			name:        "[success] returns 201",
			body:        `{"provider_type":"github","client_id":"cid","client_secret":"csecret","redirect_url":"https://example.com/callback"}`,
			contentType: fiber.MIMEApplicationJSON,
			mock: func(ta testApp) {
				ta.gitUsecase.On("RegisterGitProvider", mock.Anything, mock.MatchedBy(func(req gitucm.RegisterGitProviderRequest) bool {
					return req.ProviderType == "github" && req.ClientID == "cid"
				})).
					Return(gitucm.RegisterGitProviderResponse{ProviderID: 1}, nil)
			},
			wantStatus: fiber.StatusCreated,
		},
		{
			name:        "[failed] missing required fields returns 422",
			body:        `{}`,
			contentType: fiber.MIMEApplicationJSON,
			mock:        func(ta testApp) {},
			wantStatus:  fiber.StatusUnprocessableEntity,
		},
		{
			name:        "[failed] invalid json body returns 400",
			body:        `not-json`,
			contentType: fiber.MIMEApplicationJSON,
			mock:        func(ta testApp) {},
			wantStatus:  fiber.StatusBadRequest,
		},
		{
			name:        "[failed] usecase error surfaces http code",
			body:        `{"provider_type":"github","client_id":"cid","client_secret":"csecret","redirect_url":"https://example.com/callback"}`,
			contentType: fiber.MIMEApplicationJSON,
			mock: func(ta testApp) {
				ta.gitUsecase.On("RegisterGitProvider", mock.Anything, mock.Anything).
					Return(gitucm.RegisterGitProviderResponse{}, errors.New(fiber.StatusBadRequest, stderrors.New("unsupported provider")))
			},
			wantStatus: fiber.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ta := newTestApp(t)
			ta.app.Post("/git/providers", ta.handler.HandleRegisterGitProvider)
			tt.mock(ta)

			resp := performRequest(
				t,
				ta.app,
				http.MethodPost,
				"/git/providers",
				strings.NewReader(tt.body),
				tt.contentType,
			)

			assert.Equal(t, tt.wantStatus, resp.StatusCode)
		})
	}
}

func TestHandleConnectGitProvider(t *testing.T) {
	tests := []struct {
		name       string
		url        string
		mock       func(ta testApp)
		wantStatus int
	}{
		{
			name: "[success] returns 200",
			url:  "/git/providers/9/connect",
			mock: func(ta testApp) {
				ta.gitUsecase.On("ConnectGitProvider", mock.Anything, gitucm.ConnectGitProviderRequest{ID: 9}).
					Return(gitucm.ConnectGitProviderResponse{AuthorizeURL: "https://github.com/oauth"}, nil)
			},
			wantStatus: fiber.StatusOK,
		},
		{
			name:       "[failed] invalid provider_id returns 400",
			url:        "/git/providers/abc/connect",
			mock:       func(ta testApp) {},
			wantStatus: fiber.StatusBadRequest,
		},
		{
			name: "[failed] usecase error surfaces http code",
			url:  "/git/providers/2/connect",
			mock: func(ta testApp) {
				ta.gitUsecase.On("ConnectGitProvider", mock.Anything, gitucm.ConnectGitProviderRequest{ID: 2}).
					Return(gitucm.ConnectGitProviderResponse{}, errors.New(fiber.StatusNotFound, stderrors.New("provider not found")))
			},
			wantStatus: fiber.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ta := newTestApp(t)
			ta.app.Get("/git/providers/:provider_id/connect", ta.handler.HandleConnectGitProvider)
			tt.mock(ta)

			resp := performRequest(t, ta.app, http.MethodGet, tt.url, nil, "")

			assert.Equal(t, tt.wantStatus, resp.StatusCode)
		})
	}
}

func TestHandleProcessGitCallback(t *testing.T) {
	tests := []struct {
		name       string
		url        string
		mock       func(ta testApp)
		wantStatus int
	}{
		{
			name: "[success] returns 200 when no redirect",
			url:  "/git/callback?code=mycode&state=mystate",
			mock: func(ta testApp) {
				ta.gitUsecase.On("ProcessGitCallback", mock.Anything, mock.MatchedBy(func(req gitucm.ProcessGitCallbackRequest) bool {
					return req.Code == "mycode" && req.State == "mystate"
				})).
					Return(gitucm.ProcessGitCallbackResponse{}, nil)
			},
			wantStatus: fiber.StatusOK,
		},
		{
			name:       "[failed] missing code returns 422",
			url:        "/git/callback?state=mystate",
			mock:       func(ta testApp) {},
			wantStatus: fiber.StatusUnprocessableEntity,
		},
		{
			name: "[failed] usecase error surfaces http code",
			url:  "/git/callback?code=c&state=s",
			mock: func(ta testApp) {
				ta.gitUsecase.On("ProcessGitCallback", mock.Anything, mock.Anything).
					Return(gitucm.ProcessGitCallbackResponse{}, errors.New(fiber.StatusBadRequest, stderrors.New("invalid state")))
			},
			wantStatus: fiber.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ta := newTestApp(t)
			ta.app.Get("/git/callback", ta.handler.HandleProcessGitCallback)
			tt.mock(ta)

			resp := performRequest(t, ta.app, http.MethodGet, tt.url, nil, "")

			assert.Equal(t, tt.wantStatus, resp.StatusCode)
		})
	}
}

func TestHandleGenerateGithubAppManifest(t *testing.T) {
	tests := []struct {
		name        string
		body        string
		contentType string
		mock        func(ta testApp)
		wantStatus  int
	}{
		{
			name:        "[success] returns 200",
			body:        `{"organization":false}`,
			contentType: fiber.MIMEApplicationJSON,
			mock: func(ta testApp) {
				ta.gitUsecase.On("GenerateGithubAppManifest", mock.Anything, mock.Anything).
					Return(gitucm.GithubAppManifestResponse{ActionURL: "https://github.com/apps", Manifest: "{}", State: "abc"}, nil)
			},
			wantStatus: fiber.StatusOK,
		},
		{
			name:        "[failed] invalid json body returns 400",
			body:        `not-json`,
			contentType: fiber.MIMEApplicationJSON,
			mock:        func(ta testApp) {},
			wantStatus:  fiber.StatusBadRequest,
		},
		{
			name:        "[failed] usecase error surfaces http code",
			body:        `{"organization":true}`,
			contentType: fiber.MIMEApplicationJSON,
			mock: func(ta testApp) {
				ta.gitUsecase.On("GenerateGithubAppManifest", mock.Anything, mock.Anything).
					Return(gitucm.GithubAppManifestResponse{}, errors.New(fiber.StatusInternalServerError, stderrors.New("manifest error")))
			},
			wantStatus: fiber.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ta := newTestApp(t)
			ta.app.Post("/git/github/manifest", ta.handler.HandleGenerateGithubAppManifest)
			tt.mock(ta)

			resp := performRequest(
				t,
				ta.app,
				http.MethodPost,
				"/git/github/manifest",
				strings.NewReader(tt.body),
				tt.contentType,
			)

			assert.Equal(t, tt.wantStatus, resp.StatusCode)
		})
	}
}

func TestHandleGetGithubAppInstallURL(t *testing.T) {
	tests := []struct {
		name       string
		url        string
		mock       func(ta testApp)
		wantStatus int
	}{
		{
			name: "[success] returns 200",
			url:  "/git/providers/3/install-url",
			mock: func(ta testApp) {
				ta.gitUsecase.On("GetGithubAppInstallURL", mock.Anything, gitucm.GetGithubAppInstallURLRequest{ProviderID: 3}).
					Return(gitucm.GetGithubAppInstallURLResponse{InstallationURL: "https://github.com/apps/install"}, nil)
			},
			wantStatus: fiber.StatusOK,
		},
		{
			name:       "[failed] invalid provider_id returns 400",
			url:        "/git/providers/abc/install-url",
			mock:       func(ta testApp) {},
			wantStatus: fiber.StatusBadRequest,
		},
		{
			name: "[failed] usecase error surfaces http code",
			url:  "/git/providers/10/install-url",
			mock: func(ta testApp) {
				ta.gitUsecase.On("GetGithubAppInstallURL", mock.Anything, gitucm.GetGithubAppInstallURLRequest{ProviderID: 10}).
					Return(gitucm.GetGithubAppInstallURLResponse{}, errors.New(fiber.StatusNotFound, stderrors.New("not found")))
			},
			wantStatus: fiber.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ta := newTestApp(t)
			ta.app.Get(
				"/git/providers/:provider_id/install-url",
				ta.handler.HandleGetGithubAppInstallURL,
			)
			tt.mock(ta)

			resp := performRequest(t, ta.app, http.MethodGet, tt.url, nil, "")

			assert.Equal(t, tt.wantStatus, resp.StatusCode)
		})
	}
}

func TestHandleProcessWebhook(t *testing.T) {
	tests := []struct {
		name        string
		url         string
		body        string
		contentType string
		mock        func(ta testApp)
		wantStatus  int
	}{
		{
			name:        "[success] returns 200",
			url:         "/git/webhook/github",
			body:        `{"action":"opened"}`,
			contentType: fiber.MIMEApplicationJSON,
			mock: func(ta testApp) {
				ta.gitUsecase.On("ProcessIncomingWebhook", mock.Anything, mock.MatchedBy(func(req gitucm.ProcessIncomingWebhookRequest) bool {
					return req.Provider == "github"
				})).
					Return(gitucm.ProcessIncomingWebhookResponse{}, nil)
			},
			wantStatus: fiber.StatusOK,
		},
		{
			name:        "[failed] invalid provider returns 422",
			url:         "/git/webhook/unknown",
			body:        `{}`,
			contentType: fiber.MIMEApplicationJSON,
			mock:        func(ta testApp) {},
			wantStatus:  fiber.StatusUnprocessableEntity,
		},
		{
			name:        "[failed] usecase error surfaces http code",
			url:         "/git/webhook/gitlab",
			body:        `{}`,
			contentType: fiber.MIMEApplicationJSON,
			mock: func(ta testApp) {
				ta.gitUsecase.On("ProcessIncomingWebhook", mock.Anything, mock.Anything).
					Return(gitucm.ProcessIncomingWebhookResponse{}, errors.New(fiber.StatusInternalServerError, stderrors.New("process error")))
			},
			wantStatus: fiber.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ta := newTestApp(t)
			ta.app.Post("/git/webhook/:provider", ta.handler.HandleProcessWebhook)
			tt.mock(ta)

			resp := performRequest(
				t,
				ta.app,
				http.MethodPost,
				tt.url,
				strings.NewReader(tt.body),
				tt.contentType,
			)

			assert.Equal(t, tt.wantStatus, resp.StatusCode)
		})
	}
}
