package http

import (
	stderrors "errors"
	"net/http"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/miqdadyyy/reviewly/internal/pkg/errors"
	llmprovucm "github.com/miqdadyyy/reviewly/internal/usecase/llm_provider/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestHandleCreateConnector(t *testing.T) {
	tests := []struct {
		name        string
		body        string
		contentType string
		mock        func(ta testApp)
		wantStatus  int
	}{
		{
			name:        "[success] returns 201",
			body:        `{"provider_type":"openai","api_key":"sk-test","model":"gpt-4"}`,
			contentType: fiber.MIMEApplicationJSON,
			mock: func(ta testApp) {
				ta.llmProviderUsecase.On("CreateLLMProvider", mock.Anything, mock.MatchedBy(func(req llmprovucm.CreateLLMProviderRequest) bool {
					return req.ProviderType == "openai" && req.APIKey == "sk-test" &&
						req.Model == "gpt-4"
				})).
					Return(llmprovucm.CreateLLMProviderResponse{ID: 1}, nil)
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
			body:        `{"provider_type":"openai","api_key":"sk-test","model":"gpt-4"}`,
			contentType: fiber.MIMEApplicationJSON,
			mock: func(ta testApp) {
				ta.llmProviderUsecase.On("CreateLLMProvider", mock.Anything, mock.Anything).
					Return(llmprovucm.CreateLLMProviderResponse{}, errors.New(fiber.StatusInternalServerError, stderrors.New("create failed")))
			},
			wantStatus: fiber.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ta := newTestApp(t)
			ta.app.Post("/connectors", ta.handler.HandleCreateConnector)
			tt.mock(ta)

			resp := performRequest(
				t,
				ta.app,
				http.MethodPost,
				"/connectors",
				strings.NewReader(tt.body),
				tt.contentType,
			)

			assert.Equal(t, tt.wantStatus, resp.StatusCode)
		})
	}
}

func TestHandleListConnectors(t *testing.T) {
	tests := []struct {
		name       string
		mock       func(ta testApp)
		wantStatus int
	}{
		{
			name: "[success] returns 200",
			mock: func(ta testApp) {
				ta.llmProviderUsecase.On("GetLLMProviderList", mock.Anything).
					Return(llmprovucm.GetLLMProviderListResponse{}, nil)
			},
			wantStatus: fiber.StatusOK,
		},
		{
			name: "[failed] usecase error surfaces http code",
			mock: func(ta testApp) {
				ta.llmProviderUsecase.On("GetLLMProviderList", mock.Anything).
					Return(llmprovucm.GetLLMProviderListResponse{}, errors.New(fiber.StatusInternalServerError, stderrors.New("list failed")))
			},
			wantStatus: fiber.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ta := newTestApp(t)
			ta.app.Get("/connectors", ta.handler.HandleListConnectors)
			tt.mock(ta)

			resp := performRequest(t, ta.app, http.MethodGet, "/connectors", nil, "")

			assert.Equal(t, tt.wantStatus, resp.StatusCode)
		})
	}
}

func TestHandleTestConnector(t *testing.T) {
	tests := []struct {
		name        string
		body        string
		contentType string
		mock        func(ta testApp)
		wantStatus  int
	}{
		{
			name:        "[success] returns 200",
			body:        `{"provider_type":"openai","api_key":"sk-test"}`,
			contentType: fiber.MIMEApplicationJSON,
			mock: func(ta testApp) {
				ta.llmProviderUsecase.On("TestLLMProvider", mock.Anything, mock.MatchedBy(func(req llmprovucm.TestLLMProviderRequest) bool {
					return req.ProviderType == "openai" && req.APIKey == "sk-test"
				})).
					Return(llmprovucm.TestLLMProviderResponse{Models: []string{"gpt-4"}}, nil)
			},
			wantStatus: fiber.StatusOK,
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
			body:        `{"provider_type":"anthropic","api_key":"key"}`,
			contentType: fiber.MIMEApplicationJSON,
			mock: func(ta testApp) {
				ta.llmProviderUsecase.On("TestLLMProvider", mock.Anything, mock.Anything).
					Return(llmprovucm.TestLLMProviderResponse{}, errors.New(fiber.StatusBadGateway, stderrors.New("provider unreachable")))
			},
			wantStatus: fiber.StatusBadGateway,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ta := newTestApp(t)
			ta.app.Post("/connectors/test", ta.handler.HandleTestConnector)
			tt.mock(ta)

			resp := performRequest(
				t,
				ta.app,
				http.MethodPost,
				"/connectors/test",
				strings.NewReader(tt.body),
				tt.contentType,
			)

			assert.Equal(t, tt.wantStatus, resp.StatusCode)
		})
	}
}

func TestHandleGetConnector(t *testing.T) {
	tests := []struct {
		name       string
		url        string
		mock       func(ta testApp)
		wantStatus int
	}{
		{
			name: "[success] returns 200",
			url:  "/connectors/7",
			mock: func(ta testApp) {
				ta.llmProviderUsecase.On("GetLLMProviderDetail", mock.Anything, llmprovucm.GetLLMProviderDetailRequest{ID: 7}).
					Return(llmprovucm.GetLLMProviderDetailResponse{}, nil)
			},
			wantStatus: fiber.StatusOK,
		},
		{
			name:       "[failed] invalid id returns 400",
			url:        "/connectors/abc",
			mock:       func(ta testApp) {},
			wantStatus: fiber.StatusBadRequest,
		},
		{
			name: "[failed] usecase error surfaces http code",
			url:  "/connectors/99",
			mock: func(ta testApp) {
				ta.llmProviderUsecase.On("GetLLMProviderDetail", mock.Anything, llmprovucm.GetLLMProviderDetailRequest{ID: 99}).
					Return(llmprovucm.GetLLMProviderDetailResponse{}, errors.New(fiber.StatusNotFound, stderrors.New("not found")))
			},
			wantStatus: fiber.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ta := newTestApp(t)
			ta.app.Get("/connectors/:id", ta.handler.HandleGetConnector)
			tt.mock(ta)

			resp := performRequest(t, ta.app, http.MethodGet, tt.url, nil, "")

			assert.Equal(t, tt.wantStatus, resp.StatusCode)
		})
	}
}

func TestHandleUpdateConnector(t *testing.T) {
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
			url:         "/connectors/3",
			body:        `{}`,
			contentType: fiber.MIMEApplicationJSON,
			mock: func(ta testApp) {
				ta.llmProviderUsecase.On("UpdateLLMProvider", mock.Anything, mock.MatchedBy(func(req llmprovucm.UpdateLLMProviderRequest) bool {
					return req.ID == 3
				})).
					Return(llmprovucm.UpdateLLMProviderResponse{}, nil)
			},
			wantStatus: fiber.StatusOK,
		},
		{
			name:        "[failed] invalid id returns 400",
			url:         "/connectors/xyz",
			body:        `{}`,
			contentType: fiber.MIMEApplicationJSON,
			mock:        func(ta testApp) {},
			wantStatus:  fiber.StatusBadRequest,
		},
		{
			name:        "[failed] invalid json body returns 400",
			url:         "/connectors/1",
			body:        `not-json`,
			contentType: fiber.MIMEApplicationJSON,
			mock:        func(ta testApp) {},
			wantStatus:  fiber.StatusBadRequest,
		},
		{
			name:        "[failed] usecase error surfaces http code",
			url:         "/connectors/5",
			body:        `{}`,
			contentType: fiber.MIMEApplicationJSON,
			mock: func(ta testApp) {
				ta.llmProviderUsecase.On("UpdateLLMProvider", mock.Anything, mock.Anything).
					Return(llmprovucm.UpdateLLMProviderResponse{}, errors.New(fiber.StatusNotFound, stderrors.New("not found")))
			},
			wantStatus: fiber.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ta := newTestApp(t)
			ta.app.Put("/connectors/:id", ta.handler.HandleUpdateConnector)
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

func TestHandleDeleteConnector(t *testing.T) {
	tests := []struct {
		name       string
		url        string
		mock       func(ta testApp)
		wantStatus int
	}{
		{
			name: "[success] returns 200",
			url:  "/connectors/4",
			mock: func(ta testApp) {
				ta.llmProviderUsecase.On("DeleteLLMProvider", mock.Anything, llmprovucm.DeleteLLMProviderRequest{ID: 4}).
					Return(nil)
			},
			wantStatus: fiber.StatusOK,
		},
		{
			name:       "[failed] invalid id returns 400",
			url:        "/connectors/abc",
			mock:       func(ta testApp) {},
			wantStatus: fiber.StatusBadRequest,
		},
		{
			name: "[failed] usecase error surfaces http code",
			url:  "/connectors/8",
			mock: func(ta testApp) {
				ta.llmProviderUsecase.On("DeleteLLMProvider", mock.Anything, llmprovucm.DeleteLLMProviderRequest{ID: 8}).
					Return(errors.New(fiber.StatusNotFound, stderrors.New("not found")))
			},
			wantStatus: fiber.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ta := newTestApp(t)
			ta.app.Delete("/connectors/:id", ta.handler.HandleDeleteConnector)
			tt.mock(ta)

			resp := performRequest(t, ta.app, http.MethodDelete, tt.url, nil, "")

			assert.Equal(t, tt.wantStatus, resp.StatusCode)
		})
	}
}
