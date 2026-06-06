package implementation

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	pubsubmocks "github.com/miqdadyyy/reviewly/internal/pkg/pubsub/mocks"
	reviewsvmocks "github.com/miqdadyyy/reviewly/internal/services/review/mocks"
	reviewucm "github.com/miqdadyyy/reviewly/internal/usecase/review/models"
)

var reviewCtx = context.Background()

func newReviewUsecase(
	t *testing.T,
) (*ReviewUsecase, *pubsubmocks.MockIPubSub, *reviewsvmocks.MockIReviewMethodServiceFactory) {
	t.Helper()
	pubSubClient := pubsubmocks.NewMockIPubSub(t)
	reviewMethodServiceFactory := reviewsvmocks.NewMockIReviewMethodServiceFactory(t)
	return &ReviewUsecase{
		pubSubClient:               pubSubClient,
		reviewMethodServiceFactory: reviewMethodServiceFactory,
	}, pubSubClient, reviewMethodServiceFactory
}

func TestNewReviewUsecase(t *testing.T) {
	pubSubClient := pubsubmocks.NewMockIPubSub(t)
	reviewMethodServiceFactory := reviewsvmocks.NewMockIReviewMethodServiceFactory(t)

	got := NewReviewUsecase(pubSubClient, reviewMethodServiceFactory)

	usecase, ok := got.(*ReviewUsecase)
	require.True(t, ok)
	assert.Same(t, pubSubClient, usecase.pubSubClient)
	assert.Same(t, reviewMethodServiceFactory, usecase.reviewMethodServiceFactory)
}

// These methods currently panic with "implement me"; the panic assertions
// pin that contract and must become behavioural assertions once implemented.
func TestReviewUsecase_UnimplementedMethods(t *testing.T) {
	tests := []struct {
		name   string
		invoke func(*ReviewUsecase)
	}{
		{
			name: "ProcessReview panics until implemented",
			invoke: func(u *ReviewUsecase) {
				_, _ = u.ProcessReview(reviewCtx, reviewucm.ProcessReviewRequest{})
			},
		},
		{
			name: "UpdateCheckStatus panics until implemented",
			invoke: func(u *ReviewUsecase) {
				_, _ = u.UpdateCheckStatus(reviewCtx, reviewucm.UpdateCheckStatusRequest{})
			},
		},
		{
			name: "AnalyzeSourceCode panics until implemented",
			invoke: func(u *ReviewUsecase) {
				_, _ = u.AnalyzeSourceCode(reviewCtx, reviewucm.AnalyzeSourceCodeRequest{})
			},
		},
		{
			name: "PostAnalyzedSourceCodeResult panics until implemented",
			invoke: func(u *ReviewUsecase) {
				_, _ = u.PostAnalyzedSourceCodeResult(
					reviewCtx,
					reviewucm.PostAnalyzedSourceCodeResultRequest{},
				)
			},
		},
		{
			name: "GetReviewList panics until implemented",
			invoke: func(u *ReviewUsecase) {
				_, _ = u.GetReviewList(reviewCtx, reviewucm.GetReviewListRequest{})
			},
		},
		{
			name: "GetReviewDetail panics until implemented",
			invoke: func(u *ReviewUsecase) {
				_, _ = u.GetReviewDetail(reviewCtx, reviewucm.GetReviewDetailRequest{})
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			u, _, _ := newReviewUsecase(t)
			assert.Panics(t, func() {
				tt.invoke(u)
			})
		})
	}
}
