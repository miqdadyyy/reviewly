package worker

import (
	"context"
	"encoding/json"
	"testing"

	stderrors "errors"
	"github.com/gofiber/fiber/v3"
	"github.com/miqdadyyy/reviewly/internal/pkg/errors"
	"github.com/miqdadyyy/reviewly/internal/pkg/log"
	"github.com/miqdadyyy/reviewly/internal/pkg/pubsub"
	exampleucmocks "github.com/miqdadyyy/reviewly/internal/usecase/example/mocks"
	reviewucmocks "github.com/miqdadyyy/reviewly/internal/usecase/review/mocks"
	reviewucm "github.com/miqdadyyy/reviewly/internal/usecase/review/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

func mustMarshal(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return b
}

func newWorkerHandler(t *testing.T) (*Handler, *reviewucmocks.MockIReviewUsecase) {
	t.Helper()
	reviewUsecase := reviewucmocks.NewMockIReviewUsecase(t)
	handler := NewHandler(&log.Logger{}, exampleucmocks.NewMockIExampleUsecase(t), reviewUsecase)
	return handler, reviewUsecase
}

func TestHandleProcessAnalyzeSourceCode(t *testing.T) {
	tests := []struct {
		name    string
		message *pubsub.Message
		mock    func(reviewUsecase *reviewucmocks.MockIReviewUsecase)
		wantErr bool
	}{
		{
			name: "[success] processes valid message",
			message: &pubsub.Message{
				Body: mustMarshal(reviewucm.AnalyzeSourceCodeRequest{ReviewID: 10}),
			},
			mock: func(reviewUsecase *reviewucmocks.MockIReviewUsecase) {
				reviewUsecase.On("AnalyzeSourceCode", mock.Anything, reviewucm.AnalyzeSourceCodeRequest{ReviewID: 10}).
					Return(reviewucm.AnalyzeSourceCodeResponse{}, nil)
			},
			wantErr: false,
		},
		{
			name:    "[failed] invalid json body returns error",
			message: &pubsub.Message{Body: []byte("not-json")},
			mock:    func(reviewUsecase *reviewucmocks.MockIReviewUsecase) {},
			wantErr: true,
		},
		{
			name: "[failed] usecase error is surfaced",
			message: &pubsub.Message{
				Body: mustMarshal(reviewucm.AnalyzeSourceCodeRequest{ReviewID: 99}),
			},
			mock: func(reviewUsecase *reviewucmocks.MockIReviewUsecase) {
				reviewUsecase.On("AnalyzeSourceCode", mock.Anything, reviewucm.AnalyzeSourceCodeRequest{ReviewID: 99}).
					Return(reviewucm.AnalyzeSourceCodeResponse{}, errors.New(fiber.StatusInternalServerError, stderrors.New("analyze failed")))
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler, reviewUsecase := newWorkerHandler(t)
			tt.mock(reviewUsecase)

			err := handler.HandleProcessAnalyzeSourceCode(context.Background(), tt.message)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestHandleProcessPostAnalyzeSourceCode(t *testing.T) {
	tests := []struct {
		name    string
		message *pubsub.Message
		mock    func(reviewUsecase *reviewucmocks.MockIReviewUsecase)
		wantErr bool
	}{
		{
			name: "[success] processes valid message",
			message: &pubsub.Message{
				Body: mustMarshal(reviewucm.PostAnalyzedSourceCodeResultRequest{ReviewID: 5}),
			},
			mock: func(reviewUsecase *reviewucmocks.MockIReviewUsecase) {
				reviewUsecase.On("PostAnalyzedSourceCodeResult", mock.Anything, reviewucm.PostAnalyzedSourceCodeResultRequest{ReviewID: 5}).
					Return(reviewucm.PostAnalyzedSourceCodeResultResponse{}, nil)
			},
			wantErr: false,
		},
		{
			name:    "[failed] invalid json body returns error",
			message: &pubsub.Message{Body: []byte("{invalid")},
			mock:    func(reviewUsecase *reviewucmocks.MockIReviewUsecase) {},
			wantErr: true,
		},
		{
			name: "[failed] usecase error is surfaced",
			message: &pubsub.Message{
				Body: mustMarshal(reviewucm.PostAnalyzedSourceCodeResultRequest{ReviewID: 7}),
			},
			mock: func(reviewUsecase *reviewucmocks.MockIReviewUsecase) {
				reviewUsecase.On("PostAnalyzedSourceCodeResult", mock.Anything, reviewucm.PostAnalyzedSourceCodeResultRequest{ReviewID: 7}).
					Return(reviewucm.PostAnalyzedSourceCodeResultResponse{}, errors.New(fiber.StatusInternalServerError, stderrors.New("post failed")))
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler, reviewUsecase := newWorkerHandler(t)
			tt.mock(reviewUsecase)

			err := handler.HandleProcessPostAnalyzeSourceCode(context.Background(), tt.message)

			if tt.wantErr {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}
