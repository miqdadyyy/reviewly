package http

import (
	stderrors "errors"
	"net/http"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/miqdadyyy/reviewly/internal/pkg/errors"
	exampleucmocks "github.com/miqdadyyy/reviewly/internal/usecase/example/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestHandleExample(t *testing.T) {
	app, handler, exampleUsecase, _ := newTestApp(t)
	app.Get("/example", handler.HandleExample)
	exampleUsecase.On("TestExample", mock.Anything).Return()

	resp := performRequest(t, app, http.MethodGet, "/example", nil, "")

	assert.Equal(t, fiber.StatusOK, resp.StatusCode)
}

func TestHandleExampleSuccess(t *testing.T) {
	tests := []struct {
		name       string
		mock       func(*exampleucmocks.MockIExampleUsecase)
		wantStatus int
	}{
		{
			name: "usecase failure surfaces error code",
			mock: func(exampleUsecase *exampleucmocks.MockIExampleUsecase) {
				exampleUsecase.On("TestHttpSuccess", mock.Anything).
					Return(nil, errors.New(fiber.StatusInternalServerError, stderrors.New("boom")))
			},
			wantStatus: fiber.StatusInternalServerError,
		},
		{
			name: "success returns 200",
			mock: func(exampleUsecase *exampleucmocks.MockIExampleUsecase) {
				exampleUsecase.On("TestHttpSuccess", mock.Anything).
					Return(map[string]string{"k": "v"}, nil)
			},
			wantStatus: fiber.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app, handler, exampleUsecase, _ := newTestApp(t)
			app.Get("/example/success", handler.HandleExampleSuccess)
			tt.mock(exampleUsecase)

			resp := performRequest(t, app, http.MethodGet, "/example/success", nil, "")

			assert.Equal(t, tt.wantStatus, resp.StatusCode)
		})
	}
}

func TestHandleExampleBadRequest(t *testing.T) {
	app, handler, exampleUsecase, _ := newTestApp(t)
	app.Get("/example/bad-request", handler.HandleExampleBadRequest)
	exampleUsecase.On("TestHttpBadRequest", mock.Anything).
		Return(errors.New(fiber.StatusBadRequest, stderrors.New("bad request")))

	resp := performRequest(t, app, http.MethodGet, "/example/bad-request", nil, "")

	assert.Equal(t, fiber.StatusBadRequest, resp.StatusCode)
}
