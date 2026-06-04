package worker

import (
	"context"
	stderrors "errors"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	apperrors "github.com/miqdadyyy/reviewly/internal/pkg/errors"
	"github.com/miqdadyyy/reviewly/internal/pkg/log"
	"github.com/miqdadyyy/reviewly/internal/pkg/pubsub"
	reviewucmocks "github.com/miqdadyyy/reviewly/internal/usecase/review/mocks"
	reviewucm "github.com/miqdadyyy/reviewly/internal/usecase/review/models"
)

func TestHandler_HandleReviewDiff(t *testing.T) {
	tests := []struct {
		name    string
		body    []byte
		mock    func(*reviewucmocks.MockIReviewUsecase)
		wantErr bool
	}{
		{
			name: "[success-1] valid job is processed",
			body: []byte(`{"connector_id":1,"diff":"diff"}`),
			mock: func(reviewUsecase *reviewucmocks.MockIReviewUsecase) {
				reviewUsecase.On("ReviewDiff", mock.Anything, mock.AnythingOfType("models.ReviewDiffRequest")).
					Return(&reviewucm.ReviewDiffResponse{ConnectorID: 1, Comments: []reviewucm.ReviewComment{{Title: "x"}}}, nil)
			},
		},
		{
			name:    "[failed-1] invalid json returns error",
			body:    []byte(`{not-json`),
			mock:    func(*reviewucmocks.MockIReviewUsecase) {},
			wantErr: true,
		},
		{
			name: "[failed-2] usecase error is propagated",
			body: []byte(`{"connector_id":1,"diff":"diff"}`),
			mock: func(reviewUsecase *reviewucmocks.MockIReviewUsecase) {
				reviewUsecase.On("ReviewDiff", mock.Anything, mock.AnythingOfType("models.ReviewDiffRequest")).
					Return(nil, apperrors.New(fiber.StatusBadGateway, stderrors.New("llm failed")))
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reviewUsecase := reviewucmocks.NewMockIReviewUsecase(t)
			tt.mock(reviewUsecase)

			h := &Handler{
				logger:        &log.Logger{},
				reviewUsecase: reviewUsecase,
			}

			err := h.HandleReviewDiff(context.Background(), &pubsub.Message{Body: tt.body})

			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
		})
	}
}
