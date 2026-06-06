package implementation

import (
	"context"
	stderrors "errors"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"gopkg.in/guregu/null.v4"
	"gorm.io/gorm"

	"github.com/miqdadyyy/reviewly/internal/constant"
	"github.com/miqdadyyy/reviewly/internal/pkg/config"
	apperrors "github.com/miqdadyyy/reviewly/internal/pkg/errors"
	jwtmocks "github.com/miqdadyyy/reviewly/internal/pkg/jwt/mocks"
	jwtpkgm "github.com/miqdadyyy/reviewly/internal/pkg/jwt/models"
	pubsubmocks "github.com/miqdadyyy/reviewly/internal/pkg/pubsub/mocks"
	providerrpmocks "github.com/miqdadyyy/reviewly/internal/repository/provider/mocks"
	providerrpm "github.com/miqdadyyy/reviewly/internal/repository/provider/models"
	repositoryrpmocks "github.com/miqdadyyy/reviewly/internal/repository/repository/mocks"
	repositoryrpm "github.com/miqdadyyy/reviewly/internal/repository/repository/models"
	settingrpmocks "github.com/miqdadyyy/reviewly/internal/repository/setting/mocks"
	settingrpm "github.com/miqdadyyy/reviewly/internal/repository/setting/models"
	gitsvc "github.com/miqdadyyy/reviewly/internal/services/git"
	gitsmocks "github.com/miqdadyyy/reviewly/internal/services/git/mocks"
	gitsm "github.com/miqdadyyy/reviewly/internal/services/git/models"
	gitucm "github.com/miqdadyyy/reviewly/internal/usecase/git/models"
	reviewucmocks "github.com/miqdadyyy/reviewly/internal/usecase/review/mocks"
	reviewucm "github.com/miqdadyyy/reviewly/internal/usecase/review/models"
)

const (
	mockProviderID = int64(1)
	mockDashboard  = "https://reviewly.test/dashboard"
)

var mockCtx = context.Background()

type gitMocks struct {
	jwtClient          *jwtmocks.MockIJWTClient
	pubSubClient       *pubsubmocks.MockIPubSub
	gitHostFactory     *gitsmocks.MockIGitFactory
	providerRepository *providerrpmocks.MockIProviderRepository
	gitRepository      *repositoryrpmocks.MockIRepository
	settingRepository  *settingrpmocks.MockISettingRepository
	reviewUsecase      *reviewucmocks.MockIReviewUsecase
}

func newGitUsecase(t *testing.T) (*GitUsecase, gitMocks) {
	t.Helper()

	m := gitMocks{
		jwtClient:          jwtmocks.NewMockIJWTClient(t),
		pubSubClient:       pubsubmocks.NewMockIPubSub(t),
		gitHostFactory:     gitsmocks.NewMockIGitFactory(t),
		providerRepository: providerrpmocks.NewMockIProviderRepository(t),
		gitRepository:      repositoryrpmocks.NewMockIRepository(t),
		settingRepository:  settingrpmocks.NewMockISettingRepository(t),
		reviewUsecase:      reviewucmocks.NewMockIReviewUsecase(t),
	}

	return &GitUsecase{
		cfg: config.Config{
			OAuth:   config.OAuthConfig{DashboardURL: mockDashboard},
			HttpApp: config.HttpAppConfig{PublicURL: "https://reviewly.test"},
		},
		jwtClient:          m.jwtClient,
		pubSubClient:       m.pubSubClient,
		gitHostFactory:     m.gitHostFactory,
		providerRepository: m.providerRepository,
		gitRepository:      m.gitRepository,
		settingRepository:  m.settingRepository,
		reviewUsecase:      m.reviewUsecase,
	}, m
}

func assertIError(t *testing.T, got apperrors.IError, want apperrors.IError) {
	t.Helper()
	require.NotNil(t, got)
	assert.Equal(t, want.GetHttpCode(), got.GetHttpCode())
	assert.EqualError(t, got, want.Error())
}

func providerWithMetadata(
	t *testing.T,
	id int64,
	providerType constant.ProviderType,
) *providerrpm.Provider {
	t.Helper()

	provider := &providerrpm.Provider{
		ID:       id,
		Category: constant.ProviderCategoryVCS,
		Type:     providerType,
		Name:     string(providerType),
	}

	var meta any
	switch providerType {
	case constant.ProviderTypeGitHub:
		meta = providerrpm.ProviderGithubMetadata{AuthMode: constant.ProviderAuthModeOAuth}
	case constant.ProviderTypeGitLab:
		meta = providerrpm.ProviderGitlabMetadata{AuthMode: constant.ProviderAuthModeOAuth}
	case constant.ProviderTypeBitbucket:
		meta = providerrpm.ProviderBitbucketMetadata{AuthMode: constant.ProviderAuthModeOAuth}
	case constant.ProviderTypeOpenAI:
		provider.Category = constant.ProviderCategoryAI
		meta = providerrpm.ProviderAIMetadata{
			AuthMode: constant.ProviderAuthModeAPIKey,
			APIKey:   "test-key",
			Model:    "gpt-test",
		}
	default:
		require.FailNowf(t, "unsupported provider type", "%s", providerType)
	}
	require.NoError(t, provider.SetMetadata(meta))
	return provider
}

func TestNewGitUsecase(t *testing.T) {
	jwtClient := jwtmocks.NewMockIJWTClient(t)
	gitHostFactory := gitsmocks.NewMockIGitFactory(t)
	providerRepository := providerrpmocks.NewMockIProviderRepository(t)
	gitRepository := repositoryrpmocks.NewMockIRepository(t)
	settingRepository := settingrpmocks.NewMockISettingRepository(t)
	reviewUsecase := reviewucmocks.NewMockIReviewUsecase(t)
	cfg := config.Config{OAuth: config.OAuthConfig{DashboardURL: mockDashboard}}

	got := NewGitUsecase(
		cfg,
		jwtClient,
		gitHostFactory,
		providerRepository,
		gitRepository,
		settingRepository,
		reviewUsecase,
	)

	usecase, ok := got.(*GitUsecase)
	require.True(t, ok)
	assert.Same(t, jwtClient, usecase.jwtClient)
	assert.Same(t, gitHostFactory, usecase.gitHostFactory)
	assert.Same(t, providerRepository, usecase.providerRepository)
	assert.Same(t, gitRepository, usecase.gitRepository)
	assert.Same(t, settingRepository, usecase.settingRepository)
	assert.Same(t, reviewUsecase, usecase.reviewUsecase)
}

func TestGitUsecase_RegisterGitProvider(t *testing.T) {
	tests := []struct {
		name         string
		req          gitucm.RegisterGitProviderRequest
		mock         func(*providerrpmocks.MockIProviderRepository)
		wantResponse gitucm.RegisterGitProviderResponse
		wantErr      apperrors.IError
	}{
		{
			name: "[success-1] creates github provider",
			req: gitucm.RegisterGitProviderRequest{
				ProviderType: constant.ProviderTypeGitHub,
				Name:         null.StringFrom("Engineering GitHub"),
				ClientID:     "client-id",
				ClientSecret: "client-secret",
				RedirectURL:  "https://reviewly.test/oauth/callback",
			},
			mock: func(providerRepository *providerrpmocks.MockIProviderRepository) {
				providerRepository.On("Create", mockCtx, mock.AnythingOfType("*models.Provider")).
					Run(func(args mock.Arguments) {
						provider := args.Get(1).(*providerrpm.Provider)
						assert.Equal(t, constant.ProviderCategoryVCS, provider.Category)
						assert.Equal(t, constant.ProviderTypeGitHub, provider.Type)
						assert.Equal(t, "Engineering GitHub", provider.Name)

						var meta providerrpm.ProviderGithubMetadata
						require.NoError(t, provider.GetMetadata(&meta))
						assert.Equal(t, constant.ProviderAuthModeOAuth, meta.AuthMode)
						require.NotNil(t, meta.OAuthApp)
						assert.Equal(t, "client-id", meta.OAuthApp.ClientID)

						provider.ID = 99
					}).Return(nil)
			},
			wantResponse: gitucm.RegisterGitProviderResponse{
				ProviderID:   99,
				ProviderType: "github",
				Name:         "Engineering GitHub",
			},
		},
		{
			name: "[success-2] gitlab uses default name and base url",
			req: gitucm.RegisterGitProviderRequest{
				ProviderType: constant.ProviderTypeGitLab,
				ClientID:     "id",
				ClientSecret: "secret",
				RedirectURL:  "https://reviewly.test/oauth/callback",
				BaseURL:      null.StringFrom("https://gitlab.example.com"),
			},
			mock: func(providerRepository *providerrpmocks.MockIProviderRepository) {
				providerRepository.On("Create", mockCtx, mock.AnythingOfType("*models.Provider")).
					Run(func(args mock.Arguments) {
						provider := args.Get(1).(*providerrpm.Provider)
						assert.Equal(t, "gitlab", provider.Name)
						var meta providerrpm.ProviderGitlabMetadata
						require.NoError(t, provider.GetMetadata(&meta))
						assert.Equal(t, "https://gitlab.example.com", meta.BaseURL)
					}).Return(nil)
			},
			wantResponse: gitucm.RegisterGitProviderResponse{
				ProviderType: "gitlab",
				Name:         "gitlab",
			},
		},
		{
			name: "[failed-1] create failure is wrapped",
			req: gitucm.RegisterGitProviderRequest{
				ProviderType: constant.ProviderTypeBitbucket,
				ClientID:     "id",
				ClientSecret: "secret",
				RedirectURL:  "https://reviewly.test/oauth/callback",
			},
			mock: func(providerRepository *providerrpmocks.MockIProviderRepository) {
				providerRepository.On("Create", mockCtx, mock.AnythingOfType("*models.Provider")).
					Return(stderrors.New("insert failed"))
			},
			wantErr: apperrors.New(fiber.StatusInternalServerError, stderrors.New("insert failed")),
		},
		{
			name: "[failed-2] unsupported provider rejected before create",
			req: gitucm.RegisterGitProviderRequest{
				ProviderType: constant.ProviderTypeJira,
				ClientID:     "id",
				ClientSecret: "secret",
				RedirectURL:  "https://reviewly.test/oauth/callback",
			},
			mock:    func(*providerrpmocks.MockIProviderRepository) {},
			wantErr: apperrors.New(fiber.StatusBadRequest, apperrors.ErrUnsupportedProvider),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			u, m := newGitUsecase(t)
			tt.mock(m.providerRepository)

			resp, errs := u.RegisterGitProvider(mockCtx, tt.req)

			if tt.wantErr != nil {
				assertIError(t, errs, tt.wantErr)
				return
			}
			require.Nil(t, errs)
			assert.Equal(t, tt.wantResponse, resp)
		})
	}
}

func TestGitUsecase_ConnectGitProvider(t *testing.T) {
	tests := []struct {
		name         string
		mock         func(gitMocks)
		assertResult func(*testing.T, gitucm.ConnectGitProviderResponse)
		wantErr      apperrors.IError
	}{
		{
			name: "[failed-1] load provider fails",
			mock: func(m gitMocks) {
				m.providerRepository.On("First", mockCtx, providerrpm.FindByPayload{ID: null.IntFrom(mockProviderID)}).
					Return(nil, stderrors.New("not found"))
			},
			wantErr: apperrors.New(fiber.StatusNotFound, apperrors.ErrProviderNotFound),
		},
		{
			name: "[failed-2] git host factory fails",
			mock: func(m gitMocks) {
				provider := providerWithMetadata(t, mockProviderID, constant.ProviderTypeGitHub)
				m.providerRepository.On("First", mockCtx, providerrpm.FindByPayload{ID: null.IntFrom(mockProviderID)}).
					Return(provider, nil)
				m.gitHostFactory.On("ForProvider", provider, mock.Anything).
					Return(nil, apperrors.New(fiber.StatusInternalServerError, stderrors.New("factory failed")))
			},
			wantErr: apperrors.New(
				fiber.StatusInternalServerError,
				stderrors.New("factory failed"),
			),
		},
		{
			name: "[failed-3] sign state fails",
			mock: func(m gitMocks) {
				provider := providerWithMetadata(t, mockProviderID, constant.ProviderTypeGitHub)
				gitService := gitsmocks.NewMockIGitService(t)
				m.providerRepository.On("First", mockCtx, providerrpm.FindByPayload{ID: null.IntFrom(mockProviderID)}).
					Return(provider, nil)
				m.gitHostFactory.On("ForProvider", provider, mock.Anything).Return(gitService, nil)
				m.jwtClient.On("SignGithubAppState", mockCtx, mock.AnythingOfType("models.SignGithubAppStatePayload")).
					Return("", stderrors.New("sign failed"))
			},
			wantErr: apperrors.New(fiber.StatusInternalServerError, stderrors.New("sign failed")),
		},
		{
			name: "[failed-4] authorize url fails",
			mock: func(m gitMocks) {
				provider := providerWithMetadata(t, mockProviderID, constant.ProviderTypeGitHub)
				gitService := gitsmocks.NewMockIGitService(t)
				m.providerRepository.On("First", mockCtx, providerrpm.FindByPayload{ID: null.IntFrom(mockProviderID)}).
					Return(provider, nil)
				m.gitHostFactory.On("ForProvider", provider, mock.Anything).Return(gitService, nil)
				m.jwtClient.On("SignGithubAppState", mockCtx, mock.AnythingOfType("models.SignGithubAppStatePayload")).
					Return("state-token", nil)
				gitService.On("AuthorizeURL", "state-token").
					Return("", apperrors.New(fiber.StatusInternalServerError, stderrors.New("authorize failed")))
			},
			wantErr: apperrors.New(
				fiber.StatusInternalServerError,
				stderrors.New("authorize failed"),
			),
		},
		{
			name: "[success-1] returns authorize url and signed state",
			mock: func(m gitMocks) {
				provider := providerWithMetadata(t, mockProviderID, constant.ProviderTypeGitHub)
				gitService := gitsmocks.NewMockIGitService(t)
				m.providerRepository.On("First", mockCtx, providerrpm.FindByPayload{ID: null.IntFrom(mockProviderID)}).
					Return(provider, nil)
				m.gitHostFactory.On("ForProvider", provider, mock.Anything).Return(gitService, nil)
				m.jwtClient.On("SignGithubAppState", mockCtx, mock.AnythingOfType("models.SignGithubAppStatePayload")).
					Return("state-token", nil)
				gitService.On("AuthorizeURL", "state-token").
					Return("https://github.com/login/oauth/authorize", nil)
			},
			assertResult: func(t *testing.T, resp gitucm.ConnectGitProviderResponse) {
				assert.Equal(t, "https://github.com/login/oauth/authorize", resp.AuthorizeURL)
				assert.Equal(t, "state-token", resp.State)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			u, m := newGitUsecase(t)
			tt.mock(m)

			resp, errs := u.ConnectGitProvider(
				mockCtx,
				gitucm.ConnectGitProviderRequest{ID: mockProviderID},
			)

			if tt.wantErr != nil {
				assertIError(t, errs, tt.wantErr)
				return
			}
			require.Nil(t, errs)
			tt.assertResult(t, resp)
		})
	}
}

func TestGitUsecase_ProcessGitCallback(t *testing.T) {
	tokens := providerrpm.OAuthTokens{
		AccessToken:  "access-token",
		RefreshToken: "refresh-token",
		TokenType:    "bearer",
	}
	repos := []*gitsm.Repository{
		{
			ExternalID:    "git-1",
			Name:          "reviewly",
			FullName:      "miqdadyyy/reviewly",
			Owner:         "miqdadyyy",
			DefaultBranch: "main",
			Language:      "Go",
			Private:       true,
			HTMLURL:       "https://github.com/miqdadyyy/reviewly",
		},
	}
	validClaims := jwtpkgm.GithubAppStateClaims{ID: null.IntFrom(mockProviderID)}

	tests := []struct {
		name         string
		req          gitucm.ProcessGitCallbackRequest
		mock         func(gitMocks)
		wantResponse gitucm.ProcessGitCallbackResponse
		wantErr      apperrors.IError
	}{
		{
			name: "[failed-1] provider returned oauth error",
			req:  gitucm.ProcessGitCallbackRequest{Error: null.StringFrom("access_denied")},
			mock: func(gitMocks) {},
			wantErr: apperrors.New(
				fiber.StatusBadRequest,
				apperrors.ErrOAuthProviderFailed,
			),
		},
		{
			name: "[failed-2] verify state fails",
			req:  gitucm.ProcessGitCallbackRequest{Code: "code", State: "bad-state"},
			mock: func(m gitMocks) {
				m.jwtClient.On("VerifyGithubAppState", mockCtx, mock.AnythingOfType("models.VerifyGithubAppStatePayload")).
					Return(jwtpkgm.GithubAppStateClaims{}, stderrors.New("verify failed"))
			},
			wantErr: apperrors.New(fiber.StatusBadRequest, stderrors.New("verify failed")),
		},
		{
			name: "[failed-3] state missing provider id",
			req:  gitucm.ProcessGitCallbackRequest{Code: "code", State: "state"},
			mock: func(m gitMocks) {
				m.jwtClient.On("VerifyGithubAppState", mockCtx, mock.AnythingOfType("models.VerifyGithubAppStatePayload")).
					Return(jwtpkgm.GithubAppStateClaims{}, nil)
			},
			wantErr: apperrors.New(fiber.StatusBadRequest, apperrors.ErrOAuthProviderFailed),
		},
		{
			name: "[failed-4] load provider fails",
			req:  gitucm.ProcessGitCallbackRequest{Code: "code", State: "state"},
			mock: func(m gitMocks) {
				m.jwtClient.On("VerifyGithubAppState", mockCtx, mock.AnythingOfType("models.VerifyGithubAppStatePayload")).
					Return(validClaims, nil)
				m.providerRepository.On("First", mockCtx, providerrpm.FindByPayload{ID: null.IntFrom(mockProviderID)}).
					Return(nil, stderrors.New("missing"))
			},
			wantErr: apperrors.New(fiber.StatusNotFound, apperrors.ErrProviderNotFound),
		},
		{
			name: "[failed-5] exchange code fails",
			req:  gitucm.ProcessGitCallbackRequest{Code: "bad-code", State: "state"},
			mock: func(m gitMocks) {
				provider := providerWithMetadata(t, mockProviderID, constant.ProviderTypeGitHub)
				gitService := gitsmocks.NewMockIGitService(t)
				m.jwtClient.On("VerifyGithubAppState", mockCtx, mock.AnythingOfType("models.VerifyGithubAppStatePayload")).
					Return(validClaims, nil)
				m.providerRepository.On("First", mockCtx, providerrpm.FindByPayload{ID: null.IntFrom(mockProviderID)}).
					Return(provider, nil)
				m.gitHostFactory.On("ForProvider", provider, mock.Anything).Return(gitService, nil)
				gitService.On("ExchangeCode", mockCtx, "bad-code").
					Return(providerrpm.OAuthTokens{}, apperrors.New(fiber.StatusBadRequest, stderrors.New("bad code")))
			},
			wantErr: apperrors.New(fiber.StatusBadRequest, stderrors.New("bad code")),
		},
		{
			name: "[failed-6] update tokens fails",
			req:  gitucm.ProcessGitCallbackRequest{Code: "code", State: "state"},
			mock: func(m gitMocks) {
				provider := providerWithMetadata(t, mockProviderID, constant.ProviderTypeGitHub)
				gitService := gitsmocks.NewMockIGitService(t)
				m.jwtClient.On("VerifyGithubAppState", mockCtx, mock.AnythingOfType("models.VerifyGithubAppStatePayload")).
					Return(validClaims, nil)
				m.providerRepository.On("First", mockCtx, providerrpm.FindByPayload{ID: null.IntFrom(mockProviderID)}).
					Return(provider, nil)
				m.gitHostFactory.On("ForProvider", provider, mock.Anything).Return(gitService, nil)
				gitService.On("ExchangeCode", mockCtx, "code").Return(tokens, nil)
				m.providerRepository.On("UpdateOAuthTokens", mockCtx, mockProviderID, tokens).
					Return(stderrors.New("update failed"))
			},
			wantErr: apperrors.New(fiber.StatusInternalServerError, stderrors.New("update failed")),
		},
		{
			name: "[success-1] exchanges code, persists tokens and syncs repos",
			req:  gitucm.ProcessGitCallbackRequest{Code: "code", State: "state"},
			mock: func(m gitMocks) {
				provider := providerWithMetadata(t, mockProviderID, constant.ProviderTypeGitHub)
				refreshed := providerWithMetadata(t, mockProviderID, constant.ProviderTypeGitHub)
				refreshed.Name = "refreshed github"
				callbackService := gitsmocks.NewMockIGitService(t)
				syncService := gitsmocks.NewMockIGitService(t)

				m.jwtClient.On("VerifyGithubAppState", mockCtx, mock.AnythingOfType("models.VerifyGithubAppStatePayload")).
					Return(validClaims, nil)
				m.providerRepository.On("First", mockCtx, providerrpm.FindByPayload{ID: null.IntFrom(mockProviderID)}).
					Return(provider, nil).
					Once()
				m.gitHostFactory.On("ForProvider", provider, mock.Anything).
					Return(callbackService, nil)
				callbackService.On("ExchangeCode", mockCtx, "code").Return(tokens, nil)
				m.providerRepository.On("UpdateOAuthTokens", mockCtx, mockProviderID, tokens).
					Return(nil)
				m.providerRepository.On("First", mockCtx, providerrpm.FindByPayload{ID: null.IntFrom(mockProviderID)}).
					Return(refreshed, nil).
					Once()
				m.gitHostFactory.On("WithUpdateOAuthTokenPersist", refreshed).
					Return(gitsvc.TokenPersister(nil))
				m.gitHostFactory.On("ForProvider", refreshed, mock.Anything).
					Return(syncService, nil)
				syncService.On("ListRepos", mockCtx).Return(repos, nil)
				m.gitRepository.On("BulkUpsert", mockCtx, mock.AnythingOfType("[]*models.Repository")).
					Run(func(args mock.Arguments) {
						rows := args.Get(1).([]*repositoryrpm.Repository)
						require.Len(t, rows, 1)
						assert.Equal(t, mockProviderID, rows[0].ProviderID)
						assert.Equal(t, "git-1", rows[0].ExternalID)
						assert.Equal(t, constant.GitStatusInactive, rows[0].Status)
						require.NotNil(t, rows[0].LastSyncedAt)
					}).
					Return(nil)
			},
			wantResponse: gitucm.ProcessGitCallbackResponse{
				ProviderID:  mockProviderID,
				RepoCount:   1,
				RedirectURL: mockDashboard,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			u, m := newGitUsecase(t)
			tt.mock(m)

			resp, errs := u.ProcessGitCallback(mockCtx, tt.req)

			if tt.wantErr != nil {
				assertIError(t, errs, tt.wantErr)
				return
			}
			require.Nil(t, errs)
			assert.Equal(t, tt.wantResponse, resp)
		})
	}
}

func TestGitUsecase_ListGitRepositories(t *testing.T) {
	now := time.Now()
	provider := providerWithMetadata(t, mockProviderID, constant.ProviderTypeGitHub)
	provider.Name = "Engineering GitHub"
	aiProvider := providerWithMetadata(t, 9, constant.ProviderTypeOpenAI)
	aiProvider.Category = constant.ProviderCategoryAI
	aiProvider.Name = "OpenAI"

	tests := []struct {
		name         string
		mock         func(gitMocks)
		assertResult func(*testing.T, gitucm.ListGitRepositoriesResponse)
		wantErr      apperrors.IError
	}{
		{
			name: "[failed-1] find failure is wrapped",
			mock: func(m gitMocks) {
				m.gitRepository.On("FindByPayload", mockCtx, repositoryrpm.FindByPayload{}).
					Return(nil, stderrors.New("find failed"))
			},
			wantErr: apperrors.New(fiber.StatusInternalServerError, stderrors.New("find failed")),
		},
		{
			name: "[success-1] maps connected repositories",
			mock: func(m gitMocks) {
				m.gitRepository.On("FindByPayload", mockCtx, repositoryrpm.FindByPayload{}).
					Return([]*repositoryrpm.Repository{
						{
							ID:            7,
							ProviderID:    mockProviderID,
							Provider:      provider,
							ExternalID:    "git-1",
							Name:          "reviewly",
							FullName:      "miqdadyyy/reviewly",
							Owner:         "miqdadyyy",
							DefaultBranch: "main",
							Language:      "Go",
							Private:       true,
							Status:        constant.GitStatusActive,
							HTMLURL:       "https://github.com/miqdadyyy/reviewly",
							LastSyncedAt:  &now,
						},
						{
							ID:         8,
							ProviderID: 2,
							ExternalID: "git-2",
							Name:       "tools",
							FullName:   "miqdadyyy/tools",
						},
					}, nil)
				m.providerRepository.On("First", mockCtx, providerrpm.FindByPayload{
					Category: null.StringFrom(string(constant.ProviderCategoryAI)),
				}).Return(aiProvider, nil)
				m.settingRepository.On("First", mockCtx, settingrpm.FindByPayload{
					Type: null.StringFrom(string(constant.SettingTypeLLM)),
					Key:  null.StringFrom(constant.SettingKeyLLMDefaultConnector),
				}).Return(nil, gorm.ErrRecordNotFound)
			},
			assertResult: func(t *testing.T, resp gitucm.ListGitRepositoriesResponse) {
				require.Len(t, resp.Repositories, 2)
				assert.Equal(t, int64(7), resp.Repositories[0].ID)
				assert.Equal(t, "github", resp.Repositories[0].ProviderType)
				assert.Equal(t, "Engineering GitHub", resp.Repositories[0].ProviderName)
				assert.Equal(t, "git-1", resp.Repositories[0].ExternalID)
				assert.Equal(t, aiProvider.ID, resp.DefaultAIConnector.ID)
				assert.Equal(t, "OpenAI", resp.DefaultAIConnector.Name)
				assert.Empty(t, resp.Repositories[1].ProviderType)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			u, m := newGitUsecase(t)
			tt.mock(m)

			resp, errs := u.ListGitRepositories(mockCtx)

			if tt.wantErr != nil {
				assertIError(t, errs, tt.wantErr)
				return
			}
			require.Nil(t, errs)
			tt.assertResult(t, resp)
		})
	}
}

func TestGitUsecase_UpdateGitRepositoryStatus(t *testing.T) {
	tests := []struct {
		name    string
		req     gitucm.UpdateGitRepositoryStatusRequest
		mock    func(*repositoryrpmocks.MockIRepository)
		wantErr apperrors.IError
	}{
		{
			name:    "[failed-1] invalid status rejected",
			req:     gitucm.UpdateGitRepositoryStatusRequest{ID: 7, Status: 99},
			mock:    func(*repositoryrpmocks.MockIRepository) {},
			wantErr: apperrors.New(fiber.StatusBadRequest, apperrors.ErrInvalidRepoStatus),
		},
		{
			name: "[failed-2] missing repository",
			req:  gitucm.UpdateGitRepositoryStatusRequest{ID: 7, Status: constant.GitStatusActive},
			mock: func(gitRepository *repositoryrpmocks.MockIRepository) {
				gitRepository.On("First", mockCtx, repositoryrpm.FindByPayload{ID: null.IntFrom(7)}).
					Return(nil, stderrors.New("missing"))
			},
			wantErr: apperrors.New(fiber.StatusNotFound, apperrors.ErrRepositoryNotFound),
		},
		{
			name: "[failed-3] update failure is wrapped",
			req: gitucm.UpdateGitRepositoryStatusRequest{
				ID:     7,
				Status: constant.GitStatusInactive,
			},
			mock: func(gitRepository *repositoryrpmocks.MockIRepository) {
				gitRepository.On("First", mockCtx, repositoryrpm.FindByPayload{ID: null.IntFrom(7)}).
					Return(&repositoryrpm.Repository{ID: 7}, nil)
				gitRepository.On("UpdateStatus", mockCtx, int64(7), constant.GitStatusInactive).
					Return(stderrors.New("update failed"))
			},
			wantErr: apperrors.New(fiber.StatusInternalServerError, stderrors.New("update failed")),
		},
		{
			name: "[success-1] updates status",
			req:  gitucm.UpdateGitRepositoryStatusRequest{ID: 7, Status: constant.GitStatusActive},
			mock: func(gitRepository *repositoryrpmocks.MockIRepository) {
				gitRepository.On("First", mockCtx, repositoryrpm.FindByPayload{ID: null.IntFrom(7)}).
					Return(&repositoryrpm.Repository{ID: 7}, nil)
				gitRepository.On("UpdateStatus", mockCtx, int64(7), constant.GitStatusActive).
					Return(nil)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			u, m := newGitUsecase(t)
			tt.mock(m.gitRepository)

			errs := u.UpdateGitRepositoryStatus(mockCtx, tt.req)

			if tt.wantErr != nil {
				assertIError(t, errs, tt.wantErr)
				return
			}
			require.Nil(t, errs)
		})
	}
}

func TestGitUsecase_UpdateGitRepositoryAIConnector(t *testing.T) {
	aiCategory := null.StringFrom(string(constant.ProviderCategoryAI))
	tests := []struct {
		name    string
		req     gitucm.UpdateGitRepositoryAIConnectorRequest
		mock    func(gitMocks)
		wantErr apperrors.IError
	}{
		{
			name: "[failed-1] missing repository",
			req:  gitucm.UpdateGitRepositoryAIConnectorRequest{ID: 7},
			mock: func(m gitMocks) {
				m.gitRepository.On("First", mockCtx, repositoryrpm.FindByPayload{ID: null.IntFrom(7)}).
					Return(nil, stderrors.New("missing"))
			},
			wantErr: apperrors.New(fiber.StatusNotFound, apperrors.ErrRepositoryNotFound),
		},
		{
			name: "[failed-2] invalid ai connector id rejected",
			req: gitucm.UpdateGitRepositoryAIConnectorRequest{
				ID:            7,
				AIConnectorID: null.IntFrom(0),
			},
			mock: func(m gitMocks) {
				m.gitRepository.On("First", mockCtx, repositoryrpm.FindByPayload{ID: null.IntFrom(7)}).
					Return(&repositoryrpm.Repository{ID: 7}, nil)
			},
			wantErr: apperrors.New(fiber.StatusBadRequest, apperrors.ErrConnectorNotFound),
		},
		{
			name: "[failed-3] ai connector not found",
			req: gitucm.UpdateGitRepositoryAIConnectorRequest{
				ID:            7,
				AIConnectorID: null.IntFrom(9),
			},
			mock: func(m gitMocks) {
				m.gitRepository.On("First", mockCtx, repositoryrpm.FindByPayload{ID: null.IntFrom(7)}).
					Return(&repositoryrpm.Repository{ID: 7}, nil)
				m.providerRepository.On("First", mockCtx, providerrpm.FindByPayload{
					ID:       null.IntFrom(9),
					Category: aiCategory,
				}).Return(nil, stderrors.New("missing"))
			},
			wantErr: apperrors.New(fiber.StatusNotFound, apperrors.ErrConnectorNotFound),
		},
		{
			name: "[failed-4] update failure is wrapped",
			req: gitucm.UpdateGitRepositoryAIConnectorRequest{
				ID:            7,
				AIConnectorID: null.IntFrom(9),
			},
			mock: func(m gitMocks) {
				m.gitRepository.On("First", mockCtx, repositoryrpm.FindByPayload{ID: null.IntFrom(7)}).
					Return(&repositoryrpm.Repository{ID: 7}, nil)
				m.providerRepository.On("First", mockCtx, providerrpm.FindByPayload{
					ID:       null.IntFrom(9),
					Category: aiCategory,
				}).Return(&providerrpm.Provider{ID: 9}, nil)
				m.gitRepository.On("UpdateAIConnector", mockCtx, int64(7), null.IntFrom(9)).
					Return(stderrors.New("update failed"))
			},
			wantErr: apperrors.New(fiber.StatusInternalServerError, stderrors.New("update failed")),
		},
		{
			name: "[success-1] sets ai connector",
			req: gitucm.UpdateGitRepositoryAIConnectorRequest{
				ID:            7,
				AIConnectorID: null.IntFrom(9),
			},
			mock: func(m gitMocks) {
				m.gitRepository.On("First", mockCtx, repositoryrpm.FindByPayload{ID: null.IntFrom(7)}).
					Return(&repositoryrpm.Repository{ID: 7}, nil)
				m.providerRepository.On("First", mockCtx, providerrpm.FindByPayload{
					ID:       null.IntFrom(9),
					Category: aiCategory,
				}).Return(&providerrpm.Provider{ID: 9}, nil)
				m.gitRepository.On("UpdateAIConnector", mockCtx, int64(7), null.IntFrom(9)).
					Return(nil)
			},
		},
		{
			name: "[success-2] clears ai connector to default",
			req:  gitucm.UpdateGitRepositoryAIConnectorRequest{ID: 7},
			mock: func(m gitMocks) {
				m.gitRepository.On("First", mockCtx, repositoryrpm.FindByPayload{ID: null.IntFrom(7)}).
					Return(&repositoryrpm.Repository{ID: 7}, nil)
				m.gitRepository.On("UpdateAIConnector", mockCtx, int64(7), null.Int{}).
					Return(nil)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			u, m := newGitUsecase(t)
			tt.mock(m)

			errs := u.UpdateGitRepositoryAIConnector(mockCtx, tt.req)

			if tt.wantErr != nil {
				assertIError(t, errs, tt.wantErr)
				return
			}
			require.Nil(t, errs)
		})
	}
}

func TestGitUsecase_DisconnectGitRepository(t *testing.T) {
	tests := []struct {
		name    string
		mock    func(*repositoryrpmocks.MockIRepository)
		wantErr apperrors.IError
	}{
		{
			name: "[failed-1] delete failure is wrapped",
			mock: func(gitRepository *repositoryrpmocks.MockIRepository) {
				gitRepository.On("Delete", mockCtx, int64(7)).
					Return(stderrors.New("delete failed"))
			},
			wantErr: apperrors.New(fiber.StatusInternalServerError, stderrors.New("delete failed")),
		},
		{
			name: "[success-1] disconnects repository",
			mock: func(gitRepository *repositoryrpmocks.MockIRepository) {
				gitRepository.On("Delete", mockCtx, int64(7)).Return(nil)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			u, m := newGitUsecase(t)
			tt.mock(m.gitRepository)

			errs := u.DisconnectGitRepository(
				mockCtx,
				gitucm.DisconnectGitRepositoryRequest{ID: 7},
			)

			if tt.wantErr != nil {
				assertIError(t, errs, tt.wantErr)
				return
			}
			require.Nil(t, errs)
		})
	}
}

func TestGitUsecase_ProcessIncomingWebhook(t *testing.T) {
	tests := []struct {
		name    string
		req     gitucm.ProcessIncomingWebhookRequest
		mock    func(gitMocks)
		wantErr apperrors.IError
	}{
		{
			name: "[failed-1] provider lookup fails",
			req:  gitucm.ProcessIncomingWebhookRequest{Provider: "github"},
			mock: func(m gitMocks) {
				m.providerRepository.On("First", mockCtx, mock.AnythingOfType("models.FindByPayload")).
					Return(nil, stderrors.New("not found"))
			},
			wantErr: apperrors.New(fiber.StatusBadRequest, stderrors.New("not found")),
		},
		{
			name: "[failed-2] parse webhook fails",
			req:  gitucm.ProcessIncomingWebhookRequest{Provider: "github", Content: []byte("{}")},
			mock: func(m gitMocks) {
				provider := providerWithMetadata(t, mockProviderID, constant.ProviderTypeGitHub)
				gitService := gitsmocks.NewMockIGitService(t)
				m.providerRepository.On("First", mockCtx, mock.AnythingOfType("models.FindByPayload")).
					Return(provider, nil)
				m.gitHostFactory.On("ForProvider", provider, mock.Anything).Return(gitService, nil)
				gitService.On("ParseWebhook", mockCtx, mock.Anything).
					Return(nil, apperrors.New(fiber.StatusBadRequest, stderrors.New("bad payload")))
			},
			wantErr: apperrors.New(fiber.StatusBadRequest, stderrors.New("bad payload")),
		},
		{
			name: "[failed-3] unsupported event returns not handled",
			req:  gitucm.ProcessIncomingWebhookRequest{Provider: "github", Content: []byte("{}")},
			mock: func(m gitMocks) {
				provider := providerWithMetadata(t, mockProviderID, constant.ProviderTypeGitHub)
				gitService := gitsmocks.NewMockIGitService(t)
				m.providerRepository.On("First", mockCtx, mock.AnythingOfType("models.FindByPayload")).
					Return(provider, nil)
				m.gitHostFactory.On("ForProvider", provider, mock.Anything).Return(gitService, nil)
				gitService.On("ParseWebhook", mockCtx, mock.Anything).
					Return(&gitsm.WebhookEvent{Type: constant.GitWebhookEventUnsupported}, nil)
			},
			wantErr: apperrors.New(fiber.StatusOK, apperrors.ErrEventNotHandled),
		},
		{
			name: "[success-1] supported event publishes review request",
			req:  gitucm.ProcessIncomingWebhookRequest{Provider: "github", Content: []byte("{}")},
			mock: func(m gitMocks) {
				provider := providerWithMetadata(t, mockProviderID, constant.ProviderTypeGitHub)
				gitService := gitsmocks.NewMockIGitService(t)
				m.providerRepository.On("First", mockCtx, mock.AnythingOfType("models.FindByPayload")).
					Return(provider, nil)
				m.gitHostFactory.On("ForProvider", provider, mock.Anything).Return(gitService, nil)
				gitService.On("ParseWebhook", mockCtx, mock.Anything).
					Return(&gitsm.WebhookEvent{
						Type: constant.GitWebhookEventPullRequestOpened,
						Ref:  gitsm.PullRequestRef{Owner: "miqdadyyy", Repo: "reviewly", Number: 7},
					}, nil)
				m.reviewUsecase.On("ProcessReview", mockCtx, reviewucm.ProcessReviewRequest{
					ProviderID: provider.ID,
					Ref: gitsm.PullRequestRef{
						Owner:  "miqdadyyy",
						Repo:   "reviewly",
						Number: 7,
					},
				}).Return(reviewucm.ProcessReviewResponse{}, nil)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			u, m := newGitUsecase(t)
			tt.mock(m)

			_, errs := u.ProcessIncomingWebhook(mockCtx, tt.req)

			if tt.wantErr != nil {
				assertIError(t, errs, tt.wantErr)
				return
			}
			require.Nil(t, errs)
		})
	}
}
