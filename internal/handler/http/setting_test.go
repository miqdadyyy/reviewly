package http

import (
	stderrors "errors"
	"net/http"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/miqdadyyy/reviewly/internal/pkg/errors"
	settingucm "github.com/miqdadyyy/reviewly/internal/usecase/setting/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestHandleGetReviewMethodSetting(t *testing.T) {
	tests := []struct {
		name       string
		mock       func(ta testApp)
		wantStatus int
	}{
		{
			name: "[success] returns 200",
			mock: func(ta testApp) {
				ta.settingUsecase.On("GetReviewMethodSetting", mock.Anything).
					Return(settingucm.GetReviewMethodSettingResponse{}, nil)
			},
			wantStatus: fiber.StatusOK,
		},
		{
			name: "[failed] usecase error surfaces http code",
			mock: func(ta testApp) {
				ta.settingUsecase.On("GetReviewMethodSetting", mock.Anything).
					Return(settingucm.GetReviewMethodSettingResponse{}, errors.New(fiber.StatusInternalServerError, stderrors.New("storage error")))
			},
			wantStatus: fiber.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ta := newTestApp(t)
			ta.app.Get("/setting/review-method", ta.handler.HandleGetReviewMethodSetting)
			tt.mock(ta)

			resp := performRequest(t, ta.app, http.MethodGet, "/setting/review-method", nil, "")

			assert.Equal(t, tt.wantStatus, resp.StatusCode)
		})
	}
}

func TestHandleUpdateReviewMethodSetting(t *testing.T) {
	tests := []struct {
		name        string
		body        string
		contentType string
		mock        func(ta testApp)
		wantStatus  int
	}{
		{
			name:        "[success] returns 200",
			body:        `{"selected_method":"file_by_file"}`,
			contentType: fiber.MIMEApplicationJSON,
			mock: func(ta testApp) {
				ta.settingUsecase.On("UpdateReviewMethodSetting", mock.Anything, mock.MatchedBy(func(req settingucm.UpdateReviewMethodSettingRequest) bool {
					return req.SelectedMethod == "file_by_file"
				})).
					Return(settingucm.UpdateReviewMethodSettingResponse{}, nil)
			},
			wantStatus: fiber.StatusOK,
		},
		{
			name:        "[failed] validation error returns 422",
			body:        `{"selected_method":""}`,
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
			body:        `{"selected_method":"diff_only"}`,
			contentType: fiber.MIMEApplicationJSON,
			mock: func(ta testApp) {
				ta.settingUsecase.On("UpdateReviewMethodSetting", mock.Anything, mock.Anything).
					Return(settingucm.UpdateReviewMethodSettingResponse{}, errors.New(fiber.StatusInternalServerError, stderrors.New("update failed")))
			},
			wantStatus: fiber.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ta := newTestApp(t)
			ta.app.Put("/setting/review-method", ta.handler.HandleUpdateReviewMethodSetting)
			tt.mock(ta)

			resp := performRequest(
				t,
				ta.app,
				http.MethodPut,
				"/setting/review-method",
				strings.NewReader(tt.body),
				tt.contentType,
			)

			assert.Equal(t, tt.wantStatus, resp.StatusCode)
		})
	}
}
