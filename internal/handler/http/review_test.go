package http

import (
	stderrors "errors"
	"net/http"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/miqdadyyy/reviewly/internal/pkg/errors"
	reviewucm "github.com/miqdadyyy/reviewly/internal/usecase/review/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func TestHandleGetReviewList(t *testing.T) {
	tests := []struct {
		name       string
		url        string
		mock       func(ta testApp)
		wantStatus int
	}{
		{
			name: "[success] returns 200 with default params",
			url:  "/reviews",
			mock: func(ta testApp) {
				ta.reviewUsecase.On("GetReviewList", mock.Anything, reviewucm.GetReviewListRequest{
					RepositoryID: 0,
					Status:       "",
					Limit:        50,
					Page:         1,
				}).Return(reviewucm.GetReviewListResponse{}, nil)
			},
			wantStatus: fiber.StatusOK,
		},
		{
			name: "[success] returns 200 with explicit params",
			url:  "/reviews?repository_id=5&limit=10&page=2&status=open",
			mock: func(ta testApp) {
				ta.reviewUsecase.On("GetReviewList", mock.Anything, reviewucm.GetReviewListRequest{
					RepositoryID: 5,
					Status:       "open",
					Limit:        10,
					Page:         2,
				}).Return(reviewucm.GetReviewListResponse{Items: []reviewucm.ReviewListItem{}, Total: 0}, nil)
			},
			wantStatus: fiber.StatusOK,
		},
		{
			name:       "[failed] invalid repository_id returns 400",
			url:        "/reviews?repository_id=abc",
			mock:       func(ta testApp) {},
			wantStatus: fiber.StatusBadRequest,
		},
		{
			name:       "[failed] invalid limit returns 400",
			url:        "/reviews?limit=xyz",
			mock:       func(ta testApp) {},
			wantStatus: fiber.StatusBadRequest,
		},
		{
			name:       "[failed] invalid page returns 400",
			url:        "/reviews?page=xyz",
			mock:       func(ta testApp) {},
			wantStatus: fiber.StatusBadRequest,
		},
		{
			name: "[failed] usecase error surfaces http code",
			url:  "/reviews",
			mock: func(ta testApp) {
				ta.reviewUsecase.On("GetReviewList", mock.Anything, mock.Anything).
					Return(reviewucm.GetReviewListResponse{}, errors.New(fiber.StatusInternalServerError, stderrors.New("db error")))
			},
			wantStatus: fiber.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ta := newTestApp(t)
			ta.app.Get("/reviews", ta.handler.HandleGetReviewList)
			tt.mock(ta)

			resp := performRequest(t, ta.app, http.MethodGet, tt.url, nil, "")

			assert.Equal(t, tt.wantStatus, resp.StatusCode)
		})
	}
}

func TestHandleGetReviewDetail(t *testing.T) {
	tests := []struct {
		name       string
		url        string
		mock       func(ta testApp)
		wantStatus int
	}{
		{
			name: "[success] returns 200",
			url:  "/reviews/42",
			mock: func(ta testApp) {
				ta.reviewUsecase.On("GetReviewDetail", mock.Anything, reviewucm.GetReviewDetailRequest{ID: 42}).
					Return(reviewucm.GetReviewDetailResponse{}, nil)
			},
			wantStatus: fiber.StatusOK,
		},
		{
			name:       "[failed] invalid id returns 400",
			url:        "/reviews/abc",
			mock:       func(ta testApp) {},
			wantStatus: fiber.StatusBadRequest,
		},
		{
			name: "[failed] usecase error surfaces http code",
			url:  "/reviews/1",
			mock: func(ta testApp) {
				ta.reviewUsecase.On("GetReviewDetail", mock.Anything, reviewucm.GetReviewDetailRequest{ID: 1}).
					Return(reviewucm.GetReviewDetailResponse{}, errors.New(fiber.StatusNotFound, stderrors.New("not found")))
			},
			wantStatus: fiber.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ta := newTestApp(t)
			ta.app.Get("/reviews/:id", ta.handler.HandleGetReviewDetail)
			tt.mock(ta)

			resp := performRequest(t, ta.app, http.MethodGet, tt.url, nil, "")

			assert.Equal(t, tt.wantStatus, resp.StatusCode)
		})
	}
}
