package implementation

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	pubsubmocks "github.com/miqdadyyy/reviewly/internal/pkg/pubsub/mocks"
	providerrpmocks "github.com/miqdadyyy/reviewly/internal/repository/provider/mocks"
	gitmocks "github.com/miqdadyyy/reviewly/internal/services/git/mocks"
	llmmocks "github.com/miqdadyyy/reviewly/internal/services/llm/mocks"
	reviewsvmocks "github.com/miqdadyyy/reviewly/internal/services/review/mocks"
	reviewucm "github.com/miqdadyyy/reviewly/internal/usecase/review/models"
)

var reviewCtx = context.Background()

func newReviewUsecase(
	t *testing.T,
) (*ReviewUsecase, *pubsubmocks.MockIPubSub, *reviewsvmocks.MockIReviewMethodServiceFactory) {
	t.Helper()
	pubSubClient := pubsubmocks.NewMockIPubSub(t)
	providerRepository := providerrpmocks.NewMockIProviderRepository(t)
	reviewMethodServiceFactory := reviewsvmocks.NewMockIReviewMethodServiceFactory(t)
	gitHostServiceFactory := gitmocks.NewMockIGitFactory(t)
	llmServiceFactory := llmmocks.NewMockILLMFactory(t)
	return &ReviewUsecase{
		pubSubClient:               pubSubClient,
		providerRepository:         providerRepository,
		reviewMethodServiceFactory: reviewMethodServiceFactory,
		gitHostServiceFactory:      gitHostServiceFactory,
		llmServiceFactory:          llmServiceFactory,
	}, pubSubClient, reviewMethodServiceFactory
}

func TestNewReviewUsecase(t *testing.T) {
	pubSubClient := pubsubmocks.NewMockIPubSub(t)
	providerRepository := providerrpmocks.NewMockIProviderRepository(t)
	reviewMethodServiceFactory := reviewsvmocks.NewMockIReviewMethodServiceFactory(t)
	gitHostServiceFactory := gitmocks.NewMockIGitFactory(t)
	llmServiceFactory := llmmocks.NewMockILLMFactory(t)

	got := NewReviewUsecase(
		pubSubClient,
		providerRepository,
		reviewMethodServiceFactory,
		gitHostServiceFactory,
		llmServiceFactory,
	)

	usecase, ok := got.(*ReviewUsecase)
	require.True(t, ok)
	assert.Same(t, pubSubClient, usecase.pubSubClient)
	assert.Same(t, providerRepository, usecase.providerRepository)
	assert.Same(t, reviewMethodServiceFactory, usecase.reviewMethodServiceFactory)
	assert.Same(t, gitHostServiceFactory, usecase.gitHostServiceFactory)
	assert.Same(t, llmServiceFactory, usecase.llmServiceFactory)
}

// These methods currently panic with "implement me"; the panic assertions
// pin that contract and must become behavioural assertions once implemented.
func TestReviewUsecase_UnimplementedMethods(t *testing.T) {
	tests := []struct {
		name   string
		invoke func(*ReviewUsecase)
	}{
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
