package http

import (
	stderrors "errors"
	"net/http"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/miqdadyyy/reviewly/internal/pkg/errors"
	overviewucm "github.com/miqdadyyy/reviewly/internal/usecase/overview/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestHandleGetOverview(t *testing.T) {
	tests := []struct {
		name       string
		mock       func(ta testApp)
		wantStatus int
	}{
		{
			name: "[success] returns 200",
			mock: func(ta testApp) {
				ta.overviewUsecase.On("GetOverview", mock.Anything).
					Return(overviewucm.GetOverviewResponse{}, nil)
			},
			wantStatus: fiber.StatusOK,
		},
		{
			name: "[failed] usecase error surfaces http code",
			mock: func(ta testApp) {
				ta.overviewUsecase.On("GetOverview", mock.Anything).
					Return(overviewucm.GetOverviewResponse{}, errors.New(fiber.StatusInternalServerError, stderrors.New("db error")))
			},
			wantStatus: fiber.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ta := newTestApp(t)
			ta.app.Get("/overview", ta.handler.HandleGetOverview)
			tt.mock(ta)

			resp := performRequest(t, ta.app, http.MethodGet, "/overview", nil, "")

			assert.Equal(t, tt.wantStatus, resp.StatusCode)
		})
	}
}
