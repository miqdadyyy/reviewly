package implementation

import (
	"context"
	stderrors "errors"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"gopkg.in/guregu/null.v4"

	"github.com/miqdadyyy/reviewly/internal/constant"
	apperrors "github.com/miqdadyyy/reviewly/internal/pkg/errors"
	pubsubmocks "github.com/miqdadyyy/reviewly/internal/pkg/pubsub/mocks"
	aiprompttemplaterpmocks "github.com/miqdadyyy/reviewly/internal/repository/aiprompttemplate/mocks"
	aiprompttemplaterpm "github.com/miqdadyyy/reviewly/internal/repository/aiprompttemplate/models"
	providerrpmocks "github.com/miqdadyyy/reviewly/internal/repository/provider/mocks"
	providerrpm "github.com/miqdadyyy/reviewly/internal/repository/provider/models"
	llmmocks "github.com/miqdadyyy/reviewly/internal/services/llm/mocks"
	llmsm "github.com/miqdadyyy/reviewly/internal/services/llm/models"
	reviewucm "github.com/miqdadyyy/reviewly/internal/usecase/review/models"
)

var mockCtx = context.Background()

func newReviewUsecase(t *testing.T) (
	*ReviewUsecase,
	*providerrpmocks.MockIProviderRepository,
	*aiprompttemplaterpmocks.MockIPromptTemplateRepository,
	*llmmocks.MockILLMFactory,
	*pubsubmocks.MockIPubSub,
) {
	t.Helper()
	providerRepository := providerrpmocks.NewMockIProviderRepository(t)
	templateRepository := aiprompttemplaterpmocks.NewMockIPromptTemplateRepository(t)
	llmFactory := llmmocks.NewMockILLMFactory(t)
	pubsubClient := pubsubmocks.NewMockIPubSub(t)
	return &ReviewUsecase{
		providerRepo: providerRepository,
		templateRepo: templateRepository,
		llmFactory:   llmFactory,
		pubsubClient: pubsubClient,
	}, providerRepository, templateRepository, llmFactory, pubsubClient
}

func assertIError(t *testing.T, got apperrors.IError, want apperrors.IError) {
	t.Helper()
	require.NotNil(t, got)
	assert.Equal(t, want.GetHttpCode(), got.GetHttpCode())
	assert.EqualError(t, got, want.Error())
}

func aiConnector(t *testing.T, id int64) *providerrpm.Provider {
	t.Helper()
	provider := &providerrpm.Provider{
		ID:       id,
		Category: constant.ProviderCategoryAI,
		Type:     constant.ProviderTypeOpenAI,
		Name:     "openai",
	}
	require.NoError(t, provider.SetMetadata(providerrpm.ProviderAIMetadata{
		AuthMode: constant.ProviderAuthModeAPIKey,
		APIKey:   "sk-key",
		Model:    "gpt-4o-mini",
	}))
	return provider
}

func TestReviewUsecase_ReviewDiff(t *testing.T) {
	tests := []struct {
		name    string
		req     reviewucm.ReviewDiffRequest
		mock    func(*providerrpmocks.MockIProviderRepository, *llmmocks.MockILLMFactory)
		assert  func(*testing.T, *reviewucm.ReviewDiffResponse)
		wantErr apperrors.IError
	}{
		{
			name: "[success-1] parses structured comments from json",
			req: reviewucm.ReviewDiffRequest{
				ConnectorID: 1,
				Diff:        "diff --git a/x.go b/x.go",
			},
			mock: func(providerRepository *providerrpmocks.MockIProviderRepository, llmFactory *llmmocks.MockILLMFactory) {
				providerRepository.On("First", mockCtx, mock.AnythingOfType("models.FindByPayload")).
					Return(aiConnector(t, 1), nil)

				service := llmmocks.NewMockILLMService(t)
				service.On("Complete", mockCtx, mock.AnythingOfType("models.CompletionRequest")).
					Return(&llmsm.CompletionResult{
						Content: "```json\n{\"comments\":[{\"file_path\":\"x.go\",\"line\":10,\"severity\":\"warning\",\"title\":\"Nil check\",\"body\":\"Possible nil deref\"}]}\n```",
						Model:   "gpt-4o-mini",
						Usage:   llmsm.TokenUsage{PromptTokens: 100, CompletionTokens: 20, TotalTokens: 120},
					}, nil)

				llmFactory.On("ForProvider", mock.AnythingOfType("*models.Provider")).Return(service, nil)
			},
			assert: func(t *testing.T, resp *reviewucm.ReviewDiffResponse) {
				require.Len(t, resp.Comments, 1)
				assert.Equal(t, "x.go", resp.Comments[0].FilePath)
				assert.Equal(t, 10, resp.Comments[0].Line)
				assert.Equal(t, constant.ReviewSeverityWarning, resp.Comments[0].Severity)
				assert.Equal(t, "gpt-4o-mini", resp.Model)
				assert.Equal(t, 120, resp.Usage.TotalTokens)
				assert.Greater(t, resp.EstimatedUsage.TotalTokens, 0)
			},
		},
		{
			name: "[failed-1] connector not found",
			req: reviewucm.ReviewDiffRequest{
				ConnectorID: 404,
				Diff:        "diff",
			},
			mock: func(providerRepository *providerrpmocks.MockIProviderRepository, _ *llmmocks.MockILLMFactory) {
				providerRepository.On("First", mockCtx, mock.AnythingOfType("models.FindByPayload")).
					Return(nil, stderrors.New("record not found"))
			},
			wantErr: apperrors.New(fiber.StatusNotFound, apperrors.ErrConnectorNotFound),
		},
		{
			name: "[failed-2] non-json response fails parsing",
			req: reviewucm.ReviewDiffRequest{
				ConnectorID: 1,
				Diff:        "diff",
			},
			mock: func(providerRepository *providerrpmocks.MockIProviderRepository, llmFactory *llmmocks.MockILLMFactory) {
				providerRepository.On("First", mockCtx, mock.AnythingOfType("models.FindByPayload")).
					Return(aiConnector(t, 1), nil)

				service := llmmocks.NewMockILLMService(t)
				service.On("Complete", mockCtx, mock.AnythingOfType("models.CompletionRequest")).
					Return(&llmsm.CompletionResult{Content: "no json here", Model: "gpt-4o-mini"}, nil)

				llmFactory.On("ForProvider", mock.AnythingOfType("*models.Provider")).Return(service, nil)
			},
			wantErr: apperrors.New(fiber.StatusBadGateway, apperrors.ErrReviewParseFailed),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			u, providerRepository, _, llmFactory, _ := newReviewUsecase(t)
			tt.mock(providerRepository, llmFactory)

			resp, errs := u.ReviewDiff(mockCtx, tt.req)

			if tt.wantErr != nil {
				assert.Nil(t, resp)
				assertIError(t, errs, tt.wantErr)
				return
			}
			require.Nil(t, errs)
			require.NotNil(t, resp)
			tt.assert(t, resp)
		})
	}
}

func TestReviewUsecase_ReviewDiff_PromptTemplate(t *testing.T) {
	u, providerRepository, templateRepository, llmFactory, _ := newReviewUsecase(t)

	providerRepository.On("First", mockCtx, mock.AnythingOfType("models.FindByPayload")).
		Return(aiConnector(t, 1), nil)
	templateRepository.On("First", mockCtx, mock.AnythingOfType("models.FindByPayload")).
		Return(&aiprompttemplaterpm.PromptTemplate{
			Name:         "strict",
			SystemPrompt: "Be strict.",
			UserPrompt:   "Custom header.",
		}, nil)

	service := llmmocks.NewMockILLMService(t)
	service.On("Complete", mockCtx, mock.MatchedBy(func(req llmsm.CompletionRequest) bool {
		return req.System == "Be strict." &&
			len(req.Messages) == 1 &&
			strings.Contains(req.Messages[0].Content, "Custom header.")
	})).Return(&llmsm.CompletionResult{
		Content: `{"comments":[]}`,
		Model:   "gpt-4o-mini",
	}, nil)
	llmFactory.On("ForProvider", mock.AnythingOfType("*models.Provider")).Return(service, nil)

	resp, errs := u.ReviewDiff(mockCtx, reviewucm.ReviewDiffRequest{
		ConnectorID:    1,
		PromptTemplate: null.StringFrom("strict"),
		Diff:           "diff body",
	})
	require.Nil(t, errs)
	require.NotNil(t, resp)
	assert.Empty(t, resp.Comments)
}

func TestReviewUsecase_EnqueueReviewDiff(t *testing.T) {
	t.Run("[success-1] publishes job for valid connector", func(t *testing.T) {
		u, providerRepository, _, _, pubsubClient := newReviewUsecase(t)
		providerRepository.On("First", mockCtx, mock.AnythingOfType("models.FindByPayload")).
			Return(aiConnector(t, 1), nil)
		pubsubClient.On("Publish",
			mockCtx,
			constant.PubSubTopicReviewDiff,
			mock.AnythingOfType("models.ReviewDiffRequest"),
			mock.Anything,
		).Return(nil)

		resp, errs := u.EnqueueReviewDiff(mockCtx, reviewucm.ReviewDiffRequest{
			ConnectorID: 1,
			Diff:        "diff",
		})
		require.Nil(t, errs)
		require.NotNil(t, resp)
		assert.Equal(t, int64(1), resp.ConnectorID)
		assert.Equal(t, constant.ReviewJobStatusQueued, resp.Status)
		assert.NotEmpty(t, resp.JobID)
	})

	t.Run("[failed-1] connector not found is not published", func(t *testing.T) {
		u, providerRepository, _, _, _ := newReviewUsecase(t)
		providerRepository.On("First", mockCtx, mock.AnythingOfType("models.FindByPayload")).
			Return(nil, stderrors.New("record not found"))

		resp, errs := u.EnqueueReviewDiff(mockCtx, reviewucm.ReviewDiffRequest{
			ConnectorID: 404,
			Diff:        "diff",
		})
		assert.Nil(t, resp)
		assertIError(t, errs, apperrors.New(fiber.StatusNotFound, apperrors.ErrConnectorNotFound))
	})

	t.Run("[failed-2] publish error is wrapped", func(t *testing.T) {
		u, providerRepository, _, _, pubsubClient := newReviewUsecase(t)
		providerRepository.On("First", mockCtx, mock.AnythingOfType("models.FindByPayload")).
			Return(aiConnector(t, 1), nil)
		pubsubClient.On("Publish",
			mockCtx,
			constant.PubSubTopicReviewDiff,
			mock.AnythingOfType("models.ReviewDiffRequest"),
			mock.Anything,
		).Return(stderrors.New("broker down"))

		resp, errs := u.EnqueueReviewDiff(mockCtx, reviewucm.ReviewDiffRequest{
			ConnectorID: 1,
			Diff:        "diff",
		})
		assert.Nil(t, resp)
		assertIError(t, errs, apperrors.New(fiber.StatusInternalServerError, stderrors.New("broker down")))
	})
}
