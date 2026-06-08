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

func TestHandleGetRepositoryRule(t *testing.T) {
	tests := []struct {
		name       string
		url        string
		mock       func(ta testApp)
		wantStatus int
	}{
		{
			name: "[success] returns 200",
			url:  "/repository-rule?repository_id=10",
			mock: func(ta testApp) {
				ta.settingUsecase.On("GetRepositoryRule", mock.Anything, settingucm.GetRepositoryRuleRequest{RepositoryID: 10}).
					Return(settingucm.GetRepositoryRuleResponse{}, nil)
			},
			wantStatus: fiber.StatusOK,
		},
		{
			name:       "[failed] missing repository_id returns 400",
			url:        "/repository-rule",
			mock:       func(ta testApp) {},
			wantStatus: fiber.StatusBadRequest,
		},
		{
			name:       "[failed] repository_id=0 returns 400",
			url:        "/repository-rule?repository_id=0",
			mock:       func(ta testApp) {},
			wantStatus: fiber.StatusBadRequest,
		},
		{
			name:       "[failed] non-numeric repository_id returns 400",
			url:        "/repository-rule?repository_id=abc",
			mock:       func(ta testApp) {},
			wantStatus: fiber.StatusBadRequest,
		},
		{
			name: "[failed] usecase error surfaces http code",
			url:  "/repository-rule?repository_id=1",
			mock: func(ta testApp) {
				ta.settingUsecase.On("GetRepositoryRule", mock.Anything, mock.Anything).
					Return(settingucm.GetRepositoryRuleResponse{}, errors.New(fiber.StatusNotFound, stderrors.New("not found")))
			},
			wantStatus: fiber.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ta := newTestApp(t)
			ta.app.Get("/repository-rule", ta.handler.HandleGetRepositoryRule)
			tt.mock(ta)

			resp := performRequest(t, ta.app, http.MethodGet, tt.url, nil, "")

			assert.Equal(t, tt.wantStatus, resp.StatusCode)
		})
	}
}

func TestHandleUpsertRepositoryRule(t *testing.T) {
	tests := []struct {
		name        string
		body        string
		contentType string
		mock        func(ta testApp)
		wantStatus  int
	}{
		{
			name:        "[success] returns 200",
			body:        `{"repository_id":1,"content":"no debug statements"}`,
			contentType: fiber.MIMEApplicationJSON,
			mock: func(ta testApp) {
				ta.settingUsecase.On("UpsertRepositoryRule", mock.Anything, mock.MatchedBy(func(req settingucm.UpsertRepositoryRuleRequest) bool {
					return req.RepositoryID == 1 && req.Content == "no debug statements"
				})).
					Return(settingucm.UpsertRepositoryRuleResponse{}, nil)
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
			body:        `{"repository_id":1,"content":"rule"}`,
			contentType: fiber.MIMEApplicationJSON,
			mock: func(ta testApp) {
				ta.settingUsecase.On("UpsertRepositoryRule", mock.Anything, mock.Anything).
					Return(settingucm.UpsertRepositoryRuleResponse{}, errors.New(fiber.StatusInternalServerError, stderrors.New("save failed")))
			},
			wantStatus: fiber.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ta := newTestApp(t)
			ta.app.Post("/repository-rule", ta.handler.HandleUpsertRepositoryRule)
			tt.mock(ta)

			resp := performRequest(
				t,
				ta.app,
				http.MethodPost,
				"/repository-rule",
				strings.NewReader(tt.body),
				tt.contentType,
			)

			assert.Equal(t, tt.wantStatus, resp.StatusCode)
		})
	}
}
