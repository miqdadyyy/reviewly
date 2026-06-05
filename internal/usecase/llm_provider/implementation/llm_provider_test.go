package implementation

import (
	"context"
	stderrors "errors"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"gopkg.in/guregu/null.v4"

	"github.com/miqdadyyy/reviewly/internal/constant"
	apperrors "github.com/miqdadyyy/reviewly/internal/pkg/errors"
	providerrpmocks "github.com/miqdadyyy/reviewly/internal/repository/provider/mocks"
	providerrpm "github.com/miqdadyyy/reviewly/internal/repository/provider/models"
	aiconnectorucm "github.com/miqdadyyy/reviewly/internal/usecase/llm_provider/models"
)

var mockCtx = context.Background()

func newAIConnectorUsecase(
	t *testing.T,
) (*LLMConnectorUsecase, *providerrpmocks.MockIProviderRepository) {
	t.Helper()
	providerRepository := providerrpmocks.NewMockIProviderRepository(t)
	return &LLMConnectorUsecase{providerRepository: providerRepository}, providerRepository
}

func assertIError(t *testing.T, got apperrors.IError, want apperrors.IError) {
	t.Helper()
	require.NotNil(t, got)
	assert.Equal(t, want.GetHttpCode(), got.GetHttpCode())
	assert.EqualError(t, got, want.Error())
}

func aiConnector(t *testing.T, id int64, apiKey, model string) *providerrpm.Provider {
	t.Helper()
	provider := &providerrpm.Provider{
		ID:       id,
		Category: constant.ProviderCategoryAI,
		Type:     constant.ProviderTypeOpenAI,
		Name:     "openai",
	}
	require.NoError(t, provider.SetMetadata(providerrpm.ProviderAIMetadata{
		AuthMode: constant.ProviderAuthModeAPIKey,
		APIKey:   apiKey,
		Model:    model,
	}))
	return provider
}

func TestAIConnectorUsecase_Create(t *testing.T) {
	tests := []struct {
		name         string
		req          aiconnectorucm.CreateLLMProviderRequest
		mock         func(*providerrpmocks.MockIProviderRepository)
		wantResponse *aiconnectorucm.CreateLLMProviderResponse
		wantErr      apperrors.IError
	}{
		{
			name: "[success-1] creates openai connector",
			req: aiconnectorucm.CreateLLMProviderRequest{
				ProviderType: constant.ProviderTypeOpenAI,
				Name:         null.StringFrom("Primary"),
				APIKey:       "sk-secret-key",
				Model:        "gpt-4o-mini",
			},
			mock: func(providerRepository *providerrpmocks.MockIProviderRepository) {
				providerRepository.On("Create", mockCtx, mock.AnythingOfType("*models.Provider")).
					Run(func(args mock.Arguments) {
						provider := args.Get(1).(*providerrpm.Provider)
						assert.Equal(t, constant.ProviderCategoryAI, provider.Category)
						assert.Equal(t, constant.ProviderTypeOpenAI, provider.Type)
						assert.Equal(t, "Primary", provider.Name)

						meta, err := provider.AIMetadata()
						require.NoError(t, err)
						assert.Equal(t, "sk-secret-key", meta.APIKey)
						assert.Equal(t, "gpt-4o-mini", meta.Model)

						provider.ID = 7
					}).Return(nil)
			},
			wantResponse: &aiconnectorucm.CreateLLMProviderResponse{
				ID:           7,
				ProviderType: "openai",
				Name:         "Primary",
				Model:        "gpt-4o-mini",
			},
		},
		{
			name: "[failed-1] create failure is wrapped",
			req: aiconnectorucm.CreateLLMProviderRequest{
				ProviderType: constant.ProviderTypeAnthropic,
				APIKey:       "sk-anthropic",
				Model:        "claude-3-5-sonnet-latest",
			},
			mock: func(providerRepository *providerrpmocks.MockIProviderRepository) {
				providerRepository.On("Create", mockCtx, mock.AnythingOfType("*models.Provider")).
					Return(stderrors.New("insert failed"))
			},
			wantErr: apperrors.New(fiber.StatusInternalServerError, stderrors.New("insert failed")),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			u, providerRepository := newAIConnectorUsecase(t)
			tt.mock(providerRepository)

			resp, errs := u.Create(mockCtx, tt.req)

			if tt.wantErr != nil {
				assert.Nil(t, resp)
				assertIError(t, errs, tt.wantErr)
				return
			}
			require.Nil(t, errs)
			assert.Equal(t, tt.wantResponse, resp)
		})
	}
}

func TestAIConnectorUsecase_Get(t *testing.T) {
	tests := []struct {
		name         string
		id           int64
		mock         func(*providerrpmocks.MockIProviderRepository)
		wantResponse *aiconnectorucm.ConnectorResponse
		wantErr      apperrors.IError
	}{
		{
			name: "[success-1] masks api key in response",
			id:   3,
			mock: func(providerRepository *providerrpmocks.MockIProviderRepository) {
				providerRepository.On("First", mockCtx, mock.AnythingOfType("models.FindByPayload")).
					Return(aiConnector(t, 3, "sk-supersecret1234", "gpt-4o-mini"), nil)
			},
			wantResponse: &aiconnectorucm.ConnectorResponse{
				ID:           3,
				ProviderType: "openai",
				Name:         "openai",
				Model:        "gpt-4o-mini",
				APIKey:       "******1234",
			},
		},
		{
			name: "[failed-1] connector not found",
			id:   404,
			mock: func(providerRepository *providerrpmocks.MockIProviderRepository) {
				providerRepository.On("First", mockCtx, mock.AnythingOfType("models.FindByPayload")).
					Return(nil, stderrors.New("record not found"))
			},
			wantErr: apperrors.New(fiber.StatusNotFound, apperrors.ErrConnectorNotFound),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			u, providerRepository := newAIConnectorUsecase(t)
			tt.mock(providerRepository)

			resp, errs := u.Get(mockCtx, tt.id)

			if tt.wantErr != nil {
				assert.Nil(t, resp)
				assertIError(t, errs, tt.wantErr)
				return
			}
			require.Nil(t, errs)
			assert.Equal(t, tt.wantResponse, resp)
		})
	}
}

func TestAIConnectorUsecase_ListAndUpdate(t *testing.T) {
	t.Run("[success-1] list masks every connector key", func(t *testing.T) {
		u, providerRepository := newAIConnectorUsecase(t)
		providerRepository.On("FindByPayload", mockCtx, mock.AnythingOfType("models.FindByPayload")).
			Return([]*providerrpm.Provider{
				aiConnector(t, 1, "sk-aaaa1111", "gpt-4o-mini"),
				aiConnector(t, 2, "sk-bbbb2222", "gpt-4o"),
			}, nil)

		resp, errs := u.List(mockCtx)
		require.Nil(t, errs)
		require.Len(t, resp, 2)
		assert.Equal(t, "******1111", resp[0].APIKey)
		assert.Equal(t, "******2222", resp[1].APIKey)
	})

	t.Run("[failed-1] list git error is wrapped", func(t *testing.T) {
		u, providerRepository := newAIConnectorUsecase(t)
		providerRepository.On("FindByPayload", mockCtx, mock.AnythingOfType("models.FindByPayload")).
			Return(nil, stderrors.New("db down"))

		resp, errs := u.List(mockCtx)
		assert.Nil(t, resp)
		assertIError(
			t,
			errs,
			apperrors.New(fiber.StatusInternalServerError, stderrors.New("db down")),
		)
	})

	t.Run("[success-2] update changes model and masks key", func(t *testing.T) {
		u, providerRepository := newAIConnectorUsecase(t)
		providerRepository.On("First", mockCtx, mock.AnythingOfType("models.FindByPayload")).
			Return(aiConnector(t, 9, "sk-original9999", "gpt-4o-mini"), nil)
		providerRepository.On("Update", mockCtx, mock.AnythingOfType("*models.Provider")).
			Run(func(args mock.Arguments) {
				provider := args.Get(1).(*providerrpm.Provider)
				meta, err := provider.AIMetadata()
				require.NoError(t, err)
				assert.Equal(t, "gpt-4o", meta.Model)
			}).Return(nil)

		resp, errs := u.Update(mockCtx, 9, aiconnectorucm.UpdateLLMProviderRequest{
			Model: null.StringFrom("gpt-4o"),
		})
		require.Nil(t, errs)
		assert.Equal(t, "gpt-4o", resp.Model)
		assert.Equal(t, "******9999", resp.APIKey)
	})

	t.Run("[failed-2] update missing connector", func(t *testing.T) {
		u, providerRepository := newAIConnectorUsecase(t)
		providerRepository.On("First", mockCtx, mock.AnythingOfType("models.FindByPayload")).
			Return(nil, stderrors.New("record not found"))

		resp, errs := u.Update(mockCtx, 9, aiconnectorucm.UpdateLLMProviderRequest{})
		assert.Nil(t, resp)
		assertIError(t, errs, apperrors.New(fiber.StatusNotFound, apperrors.ErrConnectorNotFound))
	})
}

func TestAIConnectorUsecase_Delete(t *testing.T) {
	tests := []struct {
		name    string
		id      int64
		mock    func(*providerrpmocks.MockIProviderRepository)
		wantErr apperrors.IError
	}{
		{
			name: "[success-1] deletes existing connector",
			id:   5,
			mock: func(providerRepository *providerrpmocks.MockIProviderRepository) {
				providerRepository.On("First", mockCtx, mock.AnythingOfType("models.FindByPayload")).
					Return(aiConnector(t, 5, "sk-key", "gpt-4o-mini"), nil)
				providerRepository.On("Delete", mockCtx, int64(5)).Return(nil)
			},
		},
		{
			name: "[failed-1] missing connector is rejected",
			id:   6,
			mock: func(providerRepository *providerrpmocks.MockIProviderRepository) {
				providerRepository.On("First", mockCtx, mock.AnythingOfType("models.FindByPayload")).
					Return(nil, stderrors.New("record not found"))
			},
			wantErr: apperrors.New(fiber.StatusNotFound, apperrors.ErrConnectorNotFound),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			u, providerRepository := newAIConnectorUsecase(t)
			tt.mock(providerRepository)

			errs := u.Delete(mockCtx, tt.id)

			if tt.wantErr != nil {
				assertIError(t, errs, tt.wantErr)
				return
			}
			require.Nil(t, errs)
		})
	}
}
