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
	"gorm.io/gorm"

	"github.com/miqdadyyy/reviewly/internal/constant"
	apperrors "github.com/miqdadyyy/reviewly/internal/pkg/errors"
	providerrpmocks "github.com/miqdadyyy/reviewly/internal/repository/provider/mocks"
	providerrpm "github.com/miqdadyyy/reviewly/internal/repository/provider/models"
	settingrpmocks "github.com/miqdadyyy/reviewly/internal/repository/setting/mocks"
	settingrpm "github.com/miqdadyyy/reviewly/internal/repository/setting/models"
	llmmocks "github.com/miqdadyyy/reviewly/internal/services/llm/mocks"
	llmprovucm "github.com/miqdadyyy/reviewly/internal/usecase/llm_provider/models"
)

var mockCtx = context.Background()

func newLLMProviderUsecase(
	t *testing.T,
) (*LLMProviderUsecase, *providerrpmocks.MockIProviderRepository, *settingrpmocks.MockISettingRepository, *llmmocks.MockILLMFactory) {
	t.Helper()
	providerRepository := providerrpmocks.NewMockIProviderRepository(t)
	settingRepository := settingrpmocks.NewMockISettingRepository(t)
	llmFactory := llmmocks.NewMockILLMFactory(t)
	return &LLMProviderUsecase{
		providerRepository: providerRepository,
		settingRepository:  settingRepository,
		llmFactory:         llmFactory,
	}, providerRepository, settingRepository, llmFactory
}

func assertIError(t *testing.T, got apperrors.IError, want apperrors.IError) {
	t.Helper()
	require.NotNil(t, got)
	assert.Equal(t, want.GetHttpCode(), got.GetHttpCode())
	assert.EqualError(t, got, want.Error())
}

func aiProvider(t *testing.T, id int64, name, apiKey, model string) *providerrpm.Provider {
	t.Helper()
	provider := &providerrpm.Provider{
		ID:       id,
		Category: constant.ProviderCategoryAI,
		Type:     constant.ProviderTypeOpenAI,
		Name:     name,
	}
	require.NoError(t, provider.SetMetadata(providerrpm.ProviderAIMetadata{
		AuthMode: constant.ProviderAuthModeAPIKey,
		APIKey:   apiKey,
		Model:    model,
		BaseURL:  "https://api.openai.com",
	}))
	return provider
}

func TestNewLLMProviderUsecase(t *testing.T) {
	providerRepository := providerrpmocks.NewMockIProviderRepository(t)
	settingRepository := settingrpmocks.NewMockISettingRepository(t)
	llmFactory := llmmocks.NewMockILLMFactory(t)

	got := NewLLMProviderUsecase(providerRepository, settingRepository, llmFactory)

	usecase, ok := got.(*LLMProviderUsecase)
	require.True(t, ok)
	assert.Same(t, providerRepository, usecase.providerRepository)
	assert.Same(t, settingRepository, usecase.settingRepository)
	assert.Same(t, llmFactory, usecase.llmFactory)
}

func defaultConnectorNotConfigured(settingRepository *settingrpmocks.MockISettingRepository) {
	settingRepository.On("First", mockCtx, settingrpm.FindByPayload{
		Type: null.StringFrom(string(constant.SettingTypeLLM)),
		Key:  null.StringFrom(constant.SettingKeyLLMDefaultConnector),
	}).Return(nil, gorm.ErrRecordNotFound)
}

func TestLLMProviderUsecase_CreateLLMProvider(t *testing.T) {
	tests := []struct {
		name         string
		req          llmprovucm.CreateLLMProviderRequest
		mock         func(*providerrpmocks.MockIProviderRepository, *settingrpmocks.MockISettingRepository)
		wantResponse llmprovucm.CreateLLMProviderResponse
		wantErr      apperrors.IError
	}{
		{
			name: "[success-1] creates openai provider",
			req: llmprovucm.CreateLLMProviderRequest{
				ProviderType: constant.ProviderTypeOpenAI,
				Name:         null.StringFrom("Primary"),
				APIKey:       "sk-secret-key",
				Model:        "gpt-4o-mini",
			},
			mock: func(providerRepository *providerrpmocks.MockIProviderRepository, _ *settingrpmocks.MockISettingRepository) {
				providerRepository.On("CountByPayload", mockCtx, providerrpm.FindByPayload{
					Category: null.StringFrom(string(constant.ProviderCategoryAI)),
				}).Return(int64(1), nil)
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
			wantResponse: llmprovucm.CreateLLMProviderResponse{
				ID:           7,
				ProviderType: "openai",
				Name:         "Primary",
				Model:        "gpt-4o-mini",
			},
		},
		{
			name: "[success-2] creates provider and sets as default",
			req: llmprovucm.CreateLLMProviderRequest{
				ProviderType: constant.ProviderTypeOpenAI,
				Name:         null.StringFrom("Primary"),
				APIKey:       "sk-secret-key",
				Model:        "gpt-4o-mini",
				IsDefault:    null.BoolFrom(true),
			},
			mock: func(providerRepository *providerrpmocks.MockIProviderRepository, settingRepository *settingrpmocks.MockISettingRepository) {
				providerRepository.On("CountByPayload", mockCtx, providerrpm.FindByPayload{
					Category: null.StringFrom(string(constant.ProviderCategoryAI)),
				}).Return(int64(1), nil)
				providerRepository.On("Create", mockCtx, mock.AnythingOfType("*models.Provider")).
					Run(func(args mock.Arguments) {
						provider := args.Get(1).(*providerrpm.Provider)
						provider.ID = 7
					}).Return(nil)
				settingRepository.On("Upsert", mockCtx, mock.MatchedBy(func(s *settingrpm.Setting) bool {
					return s.Type == constant.SettingTypeLLM &&
						s.Key == constant.SettingKeyLLMDefaultConnector &&
						s.Value == "7"
				})).
					Return(nil)
			},
			wantResponse: llmprovucm.CreateLLMProviderResponse{
				ID:           7,
				ProviderType: "openai",
				Name:         "Primary",
				Model:        "gpt-4o-mini",
			},
		},
		{
			name: "[success-3] first provider auto-set as default",
			req: llmprovucm.CreateLLMProviderRequest{
				ProviderType: constant.ProviderTypeOpenAI,
				Name:         null.StringFrom("Primary"),
				APIKey:       "sk-secret-key",
				Model:        "gpt-4o-mini",
			},
			mock: func(providerRepository *providerrpmocks.MockIProviderRepository, settingRepository *settingrpmocks.MockISettingRepository) {
				providerRepository.On("CountByPayload", mockCtx, providerrpm.FindByPayload{
					Category: null.StringFrom(string(constant.ProviderCategoryAI)),
				}).Return(int64(0), nil)
				providerRepository.On("Create", mockCtx, mock.AnythingOfType("*models.Provider")).
					Run(func(args mock.Arguments) {
						provider := args.Get(1).(*providerrpm.Provider)
						provider.ID = 7
					}).Return(nil)
				settingRepository.On("Upsert", mockCtx, mock.MatchedBy(func(s *settingrpm.Setting) bool {
					return s.Type == constant.SettingTypeLLM &&
						s.Key == constant.SettingKeyLLMDefaultConnector &&
						s.Value == "7"
				})).
					Return(nil)
			},
			wantResponse: llmprovucm.CreateLLMProviderResponse{
				ID:           7,
				ProviderType: "openai",
				Name:         "Primary",
				Model:        "gpt-4o-mini",
			},
		},
		{
			name: "[failed-1] create failure is wrapped",
			req: llmprovucm.CreateLLMProviderRequest{
				ProviderType: constant.ProviderTypeAnthropic,
				APIKey:       "sk-anthropic",
				Model:        "claude-3-5-sonnet-latest",
			},
			mock: func(providerRepository *providerrpmocks.MockIProviderRepository, _ *settingrpmocks.MockISettingRepository) {
				providerRepository.On("CountByPayload", mockCtx, providerrpm.FindByPayload{
					Category: null.StringFrom(string(constant.ProviderCategoryAI)),
				}).Return(int64(0), nil)
				providerRepository.On("Create", mockCtx, mock.AnythingOfType("*models.Provider")).
					Return(stderrors.New("insert failed"))
			},
			wantErr: apperrors.New(fiber.StatusInternalServerError, stderrors.New("insert failed")),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			usecase, providerRepository, settingRepository, _ := newLLMProviderUsecase(t)
			tt.mock(providerRepository, settingRepository)

			resp, errs := usecase.CreateLLMProvider(mockCtx, tt.req)

			if tt.wantErr != nil {
				assertIError(t, errs, tt.wantErr)
				return
			}
			require.Nil(t, errs)
			assert.Equal(t, tt.wantResponse, resp)
		})
	}
}

func TestLLMProviderUsecase_GetLLMProviderList(t *testing.T) {
	tests := []struct {
		name         string
		mock         func(*providerrpmocks.MockIProviderRepository, *settingrpmocks.MockISettingRepository)
		assertResult func(*testing.T, llmprovucm.GetLLMProviderListResponse)
		wantErr      apperrors.IError
	}{
		{
			name: "[success-1] masks every provider api key",
			mock: func(providerRepository *providerrpmocks.MockIProviderRepository, settingRepository *settingrpmocks.MockISettingRepository) {
				providerRepository.On("FindByPayload", mockCtx, mock.AnythingOfType("models.FindByPayload")).
					Return([]*providerrpm.Provider{
						aiProvider(t, 1, "primary", "sk-aaaa1111", "gpt-4o-mini"),
						aiProvider(t, 2, "secondary", "sk-bbbb2222", "gpt-4o"),
					}, nil)
				settingRepository.On("First", mockCtx, settingrpm.FindByPayload{
					Type: null.StringFrom(string(constant.SettingTypeLLM)),
					Key:  null.StringFrom(constant.SettingKeyLLMDefaultConnector),
				}).Return(&settingrpm.Setting{Value: "2"}, nil)
			},
			assertResult: func(t *testing.T, resp llmprovucm.GetLLMProviderListResponse) {
				require.Len(t, resp.Items, 2)
				assert.Equal(t, int64(2), resp.Total)
				assert.Equal(t, "******1111", resp.Items[0].APIKey)
				assert.Equal(t, "******2222", resp.Items[1].APIKey)
				assert.False(t, resp.Items[0].IsDefault)
				assert.True(t, resp.Items[1].IsDefault)
			},
		},
		{
			name: "[failed-1] find failure is wrapped",
			mock: func(providerRepository *providerrpmocks.MockIProviderRepository, _ *settingrpmocks.MockISettingRepository) {
				providerRepository.On("FindByPayload", mockCtx, mock.AnythingOfType("models.FindByPayload")).
					Return(nil, stderrors.New("db down"))
			},
			wantErr: apperrors.New(fiber.StatusInternalServerError, stderrors.New("db down")),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			usecase, providerRepository, settingRepository, _ := newLLMProviderUsecase(t)
			tt.mock(providerRepository, settingRepository)

			resp, errs := usecase.GetLLMProviderList(mockCtx)

			if tt.wantErr != nil {
				assertIError(t, errs, tt.wantErr)
				return
			}
			require.Nil(t, errs)
			tt.assertResult(t, resp)
		})
	}
}

func TestLLMProviderUsecase_GetLLMProviderDetail(t *testing.T) {
	tests := []struct {
		name         string
		req          llmprovucm.GetLLMProviderDetailRequest
		mock         func(*providerrpmocks.MockIProviderRepository, *settingrpmocks.MockISettingRepository)
		assertResult func(*testing.T, llmprovucm.GetLLMProviderDetailResponse)
		wantErr      apperrors.IError
	}{
		{
			name: "[success-1] masks api key in detail response",
			req:  llmprovucm.GetLLMProviderDetailRequest{ID: 3},
			mock: func(providerRepository *providerrpmocks.MockIProviderRepository, settingRepository *settingrpmocks.MockISettingRepository) {
				providerRepository.On("First", mockCtx, mock.AnythingOfType("models.FindByPayload")).
					Return(aiProvider(t, 3, "openai", "sk-supersecret1234", "gpt-4o-mini"), nil)
				defaultConnectorNotConfigured(settingRepository)
			},
			assertResult: func(t *testing.T, resp llmprovucm.GetLLMProviderDetailResponse) {
				assert.Equal(t, int64(3), resp.Provider.ID)
				assert.Equal(t, "openai", resp.Provider.ProviderType)
				assert.Equal(t, "gpt-4o-mini", resp.Provider.Model)
				assert.Equal(t, "******1234", resp.Provider.APIKey)
				assert.False(t, resp.Provider.IsDefault)
			},
		},
		{
			name: "[failed-1] provider not found",
			req:  llmprovucm.GetLLMProviderDetailRequest{ID: 404},
			mock: func(providerRepository *providerrpmocks.MockIProviderRepository, _ *settingrpmocks.MockISettingRepository) {
				providerRepository.On("First", mockCtx, mock.AnythingOfType("models.FindByPayload")).
					Return(nil, stderrors.New("record not found"))
			},
			wantErr: apperrors.New(fiber.StatusNotFound, apperrors.ErrConnectorNotFound),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			usecase, providerRepository, settingRepository, _ := newLLMProviderUsecase(t)
			tt.mock(providerRepository, settingRepository)

			resp, errs := usecase.GetLLMProviderDetail(mockCtx, tt.req)

			if tt.wantErr != nil {
				assertIError(t, errs, tt.wantErr)
				return
			}
			require.Nil(t, errs)
			tt.assertResult(t, resp)
		})
	}
}

func TestLLMProviderUsecase_UpdateLLMProvider(t *testing.T) {
	tests := []struct {
		name         string
		req          llmprovucm.UpdateLLMProviderRequest
		mock         func(*providerrpmocks.MockIProviderRepository, *settingrpmocks.MockISettingRepository)
		assertResult func(*testing.T, llmprovucm.UpdateLLMProviderResponse)
		wantErr      apperrors.IError
	}{
		{
			name: "[success-1] updates model and masks key",
			req: llmprovucm.UpdateLLMProviderRequest{
				ID:    9,
				Model: null.StringFrom("gpt-4o"),
			},
			mock: func(providerRepository *providerrpmocks.MockIProviderRepository, settingRepository *settingrpmocks.MockISettingRepository) {
				providerRepository.On("First", mockCtx, mock.AnythingOfType("models.FindByPayload")).
					Return(aiProvider(t, 9, "openai", "sk-original9999", "gpt-4o-mini"), nil)
				providerRepository.On("Update", mockCtx, mock.AnythingOfType("*models.Provider")).
					Run(func(args mock.Arguments) {
						provider := args.Get(1).(*providerrpm.Provider)
						meta, err := provider.AIMetadata()
						require.NoError(t, err)
						assert.Equal(t, "gpt-4o", meta.Model)
					}).Return(nil)
				defaultConnectorNotConfigured(settingRepository)
			},
			assertResult: func(t *testing.T, resp llmprovucm.UpdateLLMProviderResponse) {
				assert.Equal(t, "gpt-4o", resp.Provider.Model)
				assert.Equal(t, "******9999", resp.Provider.APIKey)
			},
		},
		{
			name: "[success-2] sets connector as default",
			req: llmprovucm.UpdateLLMProviderRequest{
				ID:        9,
				IsDefault: null.BoolFrom(true),
			},
			mock: func(providerRepository *providerrpmocks.MockIProviderRepository, settingRepository *settingrpmocks.MockISettingRepository) {
				providerRepository.On("First", mockCtx, mock.AnythingOfType("models.FindByPayload")).
					Return(aiProvider(t, 9, "openai", "sk-original9999", "gpt-4o-mini"), nil)
				providerRepository.On("Update", mockCtx, mock.AnythingOfType("*models.Provider")).
					Return(nil)
				settingRepository.On("Upsert", mockCtx, mock.MatchedBy(func(s *settingrpm.Setting) bool {
					return s.Key == constant.SettingKeyLLMDefaultConnector && s.Value == "9"
				})).
					Return(nil)
				settingRepository.On("First", mockCtx, settingrpm.FindByPayload{
					Type: null.StringFrom(string(constant.SettingTypeLLM)),
					Key:  null.StringFrom(constant.SettingKeyLLMDefaultConnector),
				}).Return(&settingrpm.Setting{Value: "9"}, nil)
			},
			assertResult: func(t *testing.T, resp llmprovucm.UpdateLLMProviderResponse) {
				assert.True(t, resp.Provider.IsDefault)
			},
		},
		{
			name: "[failed-1] provider not found",
			req:  llmprovucm.UpdateLLMProviderRequest{ID: 9},
			mock: func(providerRepository *providerrpmocks.MockIProviderRepository, _ *settingrpmocks.MockISettingRepository) {
				providerRepository.On("First", mockCtx, mock.AnythingOfType("models.FindByPayload")).
					Return(nil, stderrors.New("record not found"))
			},
			wantErr: apperrors.New(fiber.StatusNotFound, apperrors.ErrConnectorNotFound),
		},
		{
			name: "[failed-2] update failure is wrapped",
			req: llmprovucm.UpdateLLMProviderRequest{
				ID:     9,
				Name:   null.StringFrom("renamed"),
				APIKey: null.StringFrom("sk-new-key"),
			},
			mock: func(providerRepository *providerrpmocks.MockIProviderRepository, _ *settingrpmocks.MockISettingRepository) {
				providerRepository.On("First", mockCtx, mock.AnythingOfType("models.FindByPayload")).
					Return(aiProvider(t, 9, "openai", "sk-original", "gpt-4o-mini"), nil)
				providerRepository.On("Update", mockCtx, mock.AnythingOfType("*models.Provider")).
					Return(stderrors.New("update failed"))
			},
			wantErr: apperrors.New(fiber.StatusInternalServerError, stderrors.New("update failed")),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			usecase, providerRepository, settingRepository, _ := newLLMProviderUsecase(t)
			tt.mock(providerRepository, settingRepository)

			resp, errs := usecase.UpdateLLMProvider(mockCtx, tt.req)

			if tt.wantErr != nil {
				assertIError(t, errs, tt.wantErr)
				return
			}
			require.Nil(t, errs)
			tt.assertResult(t, resp)
		})
	}
}

func TestLLMProviderUsecase_DeleteLLMProvider(t *testing.T) {
	tests := []struct {
		name    string
		req     llmprovucm.DeleteLLMProviderRequest
		mock    func(*providerrpmocks.MockIProviderRepository, *settingrpmocks.MockISettingRepository)
		wantErr apperrors.IError
	}{
		{
			name: "[success-1] deletes provider",
			req:  llmprovucm.DeleteLLMProviderRequest{ID: 5},
			mock: func(providerRepository *providerrpmocks.MockIProviderRepository, settingRepository *settingrpmocks.MockISettingRepository) {
				defaultConnectorNotConfigured(settingRepository)
				providerRepository.On("Delete", mockCtx, int64(5)).Return(nil)
			},
		},
		{
			name: "[success-2] clears default when deleting default connector",
			req:  llmprovucm.DeleteLLMProviderRequest{ID: 5},
			mock: func(providerRepository *providerrpmocks.MockIProviderRepository, settingRepository *settingrpmocks.MockISettingRepository) {
				settingRepository.On("First", mockCtx, settingrpm.FindByPayload{
					Type: null.StringFrom(string(constant.SettingTypeLLM)),
					Key:  null.StringFrom(constant.SettingKeyLLMDefaultConnector),
				}).Return(&settingrpm.Setting{Value: "5"}, nil)
				settingRepository.On("Upsert", mockCtx, mock.MatchedBy(func(s *settingrpm.Setting) bool {
					return s.Key == constant.SettingKeyLLMDefaultConnector && s.Value == ""
				})).
					Return(nil)
				providerRepository.On("Delete", mockCtx, int64(5)).Return(nil)
			},
		},
		{
			name: "[failed-1] delete failure is wrapped",
			req:  llmprovucm.DeleteLLMProviderRequest{ID: 6},
			mock: func(providerRepository *providerrpmocks.MockIProviderRepository, settingRepository *settingrpmocks.MockISettingRepository) {
				defaultConnectorNotConfigured(settingRepository)
				providerRepository.On("Delete", mockCtx, int64(6)).
					Return(stderrors.New("delete failed"))
			},
			wantErr: apperrors.New(fiber.StatusInternalServerError, stderrors.New("delete failed")),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			usecase, providerRepository, settingRepository, _ := newLLMProviderUsecase(t)
			tt.mock(providerRepository, settingRepository)

			errs := usecase.DeleteLLMProvider(mockCtx, tt.req)

			if tt.wantErr != nil {
				assertIError(t, errs, tt.wantErr)
				return
			}
			require.Nil(t, errs)
		})
	}
}

func TestLLMProviderUsecase_TestLLMProvider(t *testing.T) {
	tests := []struct {
		name       string
		req        llmprovucm.TestLLMProviderRequest
		mock       func(*llmmocks.MockILLMFactory)
		wantModels []string
		wantErr    apperrors.IError
	}{
		{
			name: "[success-1] returns models from llm service",
			req: llmprovucm.TestLLMProviderRequest{
				ProviderType: constant.ProviderTypeOpenAI,
				APIKey:       "sk-key",
			},
			mock: func(llmFactory *llmmocks.MockILLMFactory) {
				service := llmmocks.NewMockILLMService(t)
				service.On("ListModels", mockCtx).Return([]string{"gpt-4o", "gpt-4o-mini"}, nil)
				llmFactory.On("ForProvider", mock.AnythingOfType("*models.Provider")).
					Return(service, nil)
			},
			wantModels: []string{"gpt-4o", "gpt-4o-mini"},
		},
		{
			name: "[failed-1] factory failure is wrapped",
			req: llmprovucm.TestLLMProviderRequest{
				ProviderType: constant.ProviderTypeOpenAI,
				APIKey:       "sk-key",
			},
			mock: func(llmFactory *llmmocks.MockILLMFactory) {
				llmFactory.On("ForProvider", mock.AnythingOfType("*models.Provider")).
					Return(nil, stderrors.New("factory failed"))
			},
			wantErr: apperrors.New(
				fiber.StatusInternalServerError,
				stderrors.New("factory failed"),
			),
		},
		{
			name: "[failed-2] list models failure is propagated",
			req: llmprovucm.TestLLMProviderRequest{
				ProviderType: constant.ProviderTypeOpenAI,
				APIKey:       "sk-key",
			},
			mock: func(llmFactory *llmmocks.MockILLMFactory) {
				service := llmmocks.NewMockILLMService(t)
				service.On("ListModels", mockCtx).
					Return(nil, apperrors.New(fiber.StatusBadGateway, stderrors.New("upstream error")))
				llmFactory.On("ForProvider", mock.AnythingOfType("*models.Provider")).
					Return(service, nil)
			},
			wantErr: apperrors.New(fiber.StatusBadGateway, stderrors.New("upstream error")),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			usecase, _, _, llmFactory := newLLMProviderUsecase(t)
			tt.mock(llmFactory)

			resp, errs := usecase.TestLLMProvider(mockCtx, tt.req)

			if tt.wantErr != nil {
				assertIError(t, errs, tt.wantErr)
				return
			}
			require.Nil(t, errs)
			assert.Equal(t, tt.wantModels, resp.Models)
		})
	}
}
