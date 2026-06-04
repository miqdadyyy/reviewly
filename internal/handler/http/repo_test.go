package http

import (
	"bytes"
	"context"
	stderrors "errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/miqdadyyy/reviewly/internal/constant"
	"github.com/miqdadyyy/reviewly/internal/pkg/config"
	"github.com/miqdadyyy/reviewly/internal/pkg/errors"
	"github.com/miqdadyyy/reviewly/internal/pkg/log"
	"github.com/miqdadyyy/reviewly/internal/pkg/validator"
	aiconnectorucmocks "github.com/miqdadyyy/reviewly/internal/usecase/aiconnector/mocks"
	exampleucmocks "github.com/miqdadyyy/reviewly/internal/usecase/example/mocks"
	prfetcherucmocks "github.com/miqdadyyy/reviewly/internal/usecase/prfetcher/mocks"
	repoucmocks "github.com/miqdadyyy/reviewly/internal/usecase/repo/mocks"
	repoucm "github.com/miqdadyyy/reviewly/internal/usecase/repo/models"
	reviewucmocks "github.com/miqdadyyy/reviewly/internal/usecase/review/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func newTestApp(t *testing.T) (*fiber.App, *Handler, *exampleucmocks.MockIExampleUsecase, *repoucmocks.MockIRepoUsecase) {
	t.Helper()

	exampleUsecase := exampleucmocks.NewMockIExampleUsecase(t)
	repoUsecase := repoucmocks.NewMockIRepoUsecase(t)
	handler := NewHandler(
		config.Config{},
		&log.Logger{},
		nil,
		validator.NewValidator(),
		exampleUsecase,
		repoUsecase,
		prfetcherucmocks.NewMockIPRFetcherUsecase(t),
		aiconnectorucmocks.NewMockIAIConnectorUsecase(t),
		reviewucmocks.NewMockIReviewUsecase(t),
	)

	app := fiber.New()
	app.Use(func(ctx fiber.Ctx) error {
		userContext := context.Background()
		userContext = context.WithValue(userContext, constant.ContextRequestUUID, uuid.NewString())
		userContext = context.WithValue(userContext, constant.ContextRequestStartTime, time.Now())
		ctx.SetContext(userContext)
		return ctx.Next()
	})
	return app, handler, exampleUsecase, repoUsecase
}

func performRequest(t *testing.T, app *fiber.App, method, target string, body io.Reader, contentType string) *http.Response {
	t.Helper()

	req := httptest.NewRequest(method, target, body)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}

	resp, err := app.Test(req)
	require.NoError(t, err)
	return resp
}

func TestHandleRegisterProvider(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		mock       func(*repoucmocks.MockIRepoUsecase)
		wantStatus int
	}{
		{
			name:       "invalid json returns bad request",
			body:       "{",
			mock:       func(*repoucmocks.MockIRepoUsecase) {},
			wantStatus: fiber.StatusBadRequest,
		},
		{
			name:       "missing required fields returns 422",
			body:       `{"provider_type":"github"}`,
			mock:       func(*repoucmocks.MockIRepoUsecase) {},
			wantStatus: fiber.StatusUnprocessableEntity,
		},
		{
			name: "usecase failure surfaces error code",
			body: `{"provider_type":"github","client_id":"id","client_secret":"secret","redirect_url":"https://reviewly.test/cb"}`,
			mock: func(repoUsecase *repoucmocks.MockIRepoUsecase) {
				repoUsecase.On("RegisterProvider", mock.Anything, mock.Anything).
					Return(nil, errors.New(fiber.StatusInternalServerError, stderrors.New("boom")))
			},
			wantStatus: fiber.StatusInternalServerError,
		},
		{
			name: "success returns 201",
			body: `{"provider_type":"github","client_id":"id","client_secret":"secret","redirect_url":"https://reviewly.test/cb"}`,
			mock: func(repoUsecase *repoucmocks.MockIRepoUsecase) {
				repoUsecase.On("RegisterProvider", mock.Anything, mock.Anything).
					Return(&repoucm.RegisterProviderResponse{ProviderID: 1, ProviderType: "github", Name: "github"}, nil)
			},
			wantStatus: fiber.StatusCreated,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app, handler, _, repoUsecase := newTestApp(t)
			app.Post("/providers", handler.HandleRegisterProvider)
			tt.mock(repoUsecase)

			resp := performRequest(t, app, http.MethodPost, "/providers", bytes.NewBufferString(tt.body), fiber.MIMEApplicationJSON)

			assert.Equal(t, tt.wantStatus, resp.StatusCode)
		})
	}
}

func TestHandleConnectRepo(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		mock       func(*repoucmocks.MockIRepoUsecase)
		wantStatus int
	}{
		{
			name:       "invalid provider id returns 400",
			path:       "/providers/abc/connect",
			mock:       func(*repoucmocks.MockIRepoUsecase) {},
			wantStatus: fiber.StatusBadRequest,
		},
		{
			name: "usecase error surfaces",
			path: "/providers/1/connect",
			mock: func(repoUsecase *repoucmocks.MockIRepoUsecase) {
				repoUsecase.On("Connect", mock.Anything, int64(1)).
					Return(nil, errors.New(fiber.StatusNotFound, stderrors.New("missing")))
			},
			wantStatus: fiber.StatusNotFound,
		},
		{
			name: "success returns 200",
			path: "/providers/1/connect",
			mock: func(repoUsecase *repoucmocks.MockIRepoUsecase) {
				repoUsecase.On("Connect", mock.Anything, int64(1)).
					Return(&repoucm.ConnectResponse{AuthorizeURL: "https://github.com/login", State: "state"}, nil)
			},
			wantStatus: fiber.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app, handler, _, repoUsecase := newTestApp(t)
			app.Get("/providers/:provider_id/connect", handler.HandleConnectRepo)
			tt.mock(repoUsecase)

			resp := performRequest(t, app, http.MethodGet, tt.path, nil, "")

			assert.Equal(t, tt.wantStatus, resp.StatusCode)
		})
	}
}

func TestHandleRepoCallback(t *testing.T) {
	tests := []struct {
		name       string
		query      string
		mock       func(*repoucmocks.MockIRepoUsecase)
		wantStatus int
	}{
		{
			name:       "missing required fields returns 422",
			query:      "",
			mock:       func(*repoucmocks.MockIRepoUsecase) {},
			wantStatus: fiber.StatusUnprocessableEntity,
		},
		{
			name:  "provider error path forwards error to usecase",
			query: "?error=access_denied",
			mock: func(repoUsecase *repoucmocks.MockIRepoUsecase) {
				repoUsecase.On("HandleCallback", mock.Anything, mock.MatchedBy(func(req repoucm.CallbackRequest) bool {
					return req.Error.Valid && req.Error.String == "access_denied"
				})).Return(nil, errors.New(fiber.StatusBadRequest, stderrors.New("oauth provider failed")))
			},
			wantStatus: fiber.StatusBadRequest,
		},
		{
			name:  "redirect on success",
			query: "?code=abc&state=state",
			mock: func(repoUsecase *repoucmocks.MockIRepoUsecase) {
				repoUsecase.On("HandleCallback", mock.Anything, mock.Anything).
					Return(&repoucm.CallbackResponse{ProviderID: 1, RepoCount: 2, RedirectURL: "https://reviewly.test/dashboard"}, nil)
			},
			wantStatus: fiber.StatusSeeOther,
		},
		{
			name:  "json response when redirect url empty",
			query: "?code=abc&state=state",
			mock: func(repoUsecase *repoucmocks.MockIRepoUsecase) {
				repoUsecase.On("HandleCallback", mock.Anything, mock.Anything).
					Return(&repoucm.CallbackResponse{ProviderID: 1, RepoCount: 0}, nil)
			},
			wantStatus: fiber.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app, handler, _, repoUsecase := newTestApp(t)
			app.Get("/repos/callback", handler.HandleRepoCallback)
			tt.mock(repoUsecase)

			resp := performRequest(t, app, http.MethodGet, "/repos/callback"+tt.query, nil, "")

			assert.Equal(t, tt.wantStatus, resp.StatusCode)
		})
	}
}

func TestHandleListRepos(t *testing.T) {
	tests := []struct {
		name       string
		mock       func(*repoucmocks.MockIRepoUsecase)
		wantStatus int
	}{
		{
			name: "usecase error surfaces",
			mock: func(repoUsecase *repoucmocks.MockIRepoUsecase) {
				repoUsecase.On("List", mock.Anything).
					Return(nil, errors.New(fiber.StatusInternalServerError, stderrors.New("db down")))
			},
			wantStatus: fiber.StatusInternalServerError,
		},
		{
			name: "success returns 200",
			mock: func(repoUsecase *repoucmocks.MockIRepoUsecase) {
				repoUsecase.On("List", mock.Anything).
					Return([]*repoucm.RepoResponse{{ID: 1, Name: "reviewly"}}, nil)
			},
			wantStatus: fiber.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app, handler, _, repoUsecase := newTestApp(t)
			app.Get("/repos", handler.HandleListRepos)
			tt.mock(repoUsecase)

			resp := performRequest(t, app, http.MethodGet, "/repos", nil, "")

			assert.Equal(t, tt.wantStatus, resp.StatusCode)
		})
	}
}

func TestHandleUpdateRepoStatus(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		body       string
		mock       func(*repoucmocks.MockIRepoUsecase)
		wantStatus int
	}{
		{
			name:       "invalid id returns 400",
			path:       "/repos/abc/status",
			body:       `{"status":200}`,
			mock:       func(*repoucmocks.MockIRepoUsecase) {},
			wantStatus: fiber.StatusBadRequest,
		},
		{
			name:       "invalid json returns 400",
			path:       "/repos/1/status",
			body:       `{`,
			mock:       func(*repoucmocks.MockIRepoUsecase) {},
			wantStatus: fiber.StatusBadRequest,
		},
		{
			name:       "invalid status returns 422",
			path:       "/repos/1/status",
			body:       `{"status":1}`,
			mock:       func(*repoucmocks.MockIRepoUsecase) {},
			wantStatus: fiber.StatusUnprocessableEntity,
		},
		{
			name: "usecase error surfaces",
			path: "/repos/1/status",
			body: `{"status":200}`,
			mock: func(repoUsecase *repoucmocks.MockIRepoUsecase) {
				repoUsecase.On("UpdateStatus", mock.Anything, int64(1), repoucm.UpdateRepoStatusRequest{Status: constant.RepoStatusActive}).
					Return(errors.New(fiber.StatusInternalServerError, stderrors.New("update failed")))
			},
			wantStatus: fiber.StatusInternalServerError,
		},
		{
			name: "success returns 200",
			path: "/repos/1/status",
			body: `{"status":0}`,
			mock: func(repoUsecase *repoucmocks.MockIRepoUsecase) {
				repoUsecase.On("UpdateStatus", mock.Anything, int64(1), repoucm.UpdateRepoStatusRequest{Status: constant.RepoStatusInactive}).Return(nil)
			},
			wantStatus: fiber.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app, handler, _, repoUsecase := newTestApp(t)
			app.Put("/repos/:id/status", handler.HandleUpdateRepoStatus)
			tt.mock(repoUsecase)

			resp := performRequest(t, app, http.MethodPut, tt.path, bytes.NewBufferString(tt.body), fiber.MIMEApplicationJSON)

			assert.Equal(t, tt.wantStatus, resp.StatusCode)
		})
	}
}

func TestHandleDisconnectRepo(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		mock       func(*repoucmocks.MockIRepoUsecase)
		wantStatus int
	}{
		{
			name:       "invalid id returns 400",
			path:       "/repos/abc",
			mock:       func(*repoucmocks.MockIRepoUsecase) {},
			wantStatus: fiber.StatusBadRequest,
		},
		{
			name: "usecase error surfaces",
			path: "/repos/1",
			mock: func(repoUsecase *repoucmocks.MockIRepoUsecase) {
				repoUsecase.On("Disconnect", mock.Anything, int64(1)).
					Return(errors.New(fiber.StatusInternalServerError, stderrors.New("delete failed")))
			},
			wantStatus: fiber.StatusInternalServerError,
		},
		{
			name: "success returns 200",
			path: "/repos/1",
			mock: func(repoUsecase *repoucmocks.MockIRepoUsecase) {
				repoUsecase.On("Disconnect", mock.Anything, int64(1)).Return(nil)
			},
			wantStatus: fiber.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app, handler, _, repoUsecase := newTestApp(t)
			app.Delete("/repos/:id", handler.HandleDisconnectRepo)
			tt.mock(repoUsecase)

			resp := performRequest(t, app, http.MethodDelete, tt.path, nil, "")

			assert.Equal(t, tt.wantStatus, resp.StatusCode)
		})
	}
}
