package implementation

import (
	"context"
	stderrors "errors"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/miqdadyyy/reviewly/internal/constant"
	apperrors "github.com/miqdadyyy/reviewly/internal/pkg/errors"
	aiprompttemplaterpmocks "github.com/miqdadyyy/reviewly/internal/repository/aiprompttemplate/mocks"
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
) {
	t.Helper()
	providerRepository := providerrpmocks.NewMockIProviderRepository(t)
	templateRepository := aiprompttemplaterpmocks.NewMockIPromptTemplateRepository(t)
	llmFactory := llmmocks.NewMockILLMFactory(t)
	return &ReviewUsecase{
		providerRepo: providerRepository,
		templateRepo: templateRepository,
		llmFactory:   llmFactory,
	}, providerRepository, templateRepository, llmFactory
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
			u, providerRepository, _, llmFactory := newReviewUsecase(t)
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
