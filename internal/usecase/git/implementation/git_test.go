package implementation

import (
	"context"
	stderrors "errors"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt"
	"github.com/miqdadyyy/reviewly/internal/constant"
	"github.com/miqdadyyy/reviewly/internal/pkg/config"
	apperrors "github.com/miqdadyyy/reviewly/internal/pkg/errors"
	connectedreporpmocks "github.com/miqdadyyy/reviewly/internal/repository/connectedrepo/mocks"
	connectedreporpm "github.com/miqdadyyy/reviewly/internal/repository/connectedrepo/models"
	providerrpmocks "github.com/miqdadyyy/reviewly/internal/repository/provider/mocks"
	providerrpm "github.com/miqdadyyy/reviewly/internal/repository/provider/models"
	vcssmocks "github.com/miqdadyyy/reviewly/internal/services/vcs/mocks"
	vcssm "github.com/miqdadyyy/reviewly/internal/services/vcs/models"
	repoucm "github.com/miqdadyyy/reviewly/internal/usecase/git/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"gopkg.in/guregu/null.v4"
)

const (
	mockProviderID = int64(1)
	mockSecretKey  = "test-secret"
	mockDashboard  = "https://reviewly.test/dashboard"
)

var mockCtx = context.Background()

func newRepoUsecase(
	t *testing.T,
) (*RepoUsecase, *vcssmocks.MockIVCSFactory, *providerrpmocks.MockIProviderRepository, *connectedreporpmocks.MockIConnectedRepoRepository) {
	t.Helper()

	vcsFactory := vcssmocks.NewMockIVCSFactory(t)
	providerRepository := providerrpmocks.NewMockIProviderRepository(t)
	connectedRepoRepository := connectedreporpmocks.NewMockIConnectedRepoRepository(t)

	return &RepoUsecase{
		cfg: config.Config{
			JWT:   config.JWTConfig{SecretKey: mockSecretKey},
			OAuth: config.OAuthConfig{DashboardURL: mockDashboard},
		},
		vcsFactory:         vcsFactory,
		providerRepository: providerRepository,
		connectedRepo:      connectedRepoRepository,
	}, vcsFactory, providerRepository, connectedRepoRepository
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
	default:
		require.FailNowf(t, "unsupported provider type", "%s", providerType)
	}
	require.NoError(t, provider.SetMetadata(meta))
	return provider
}

func TestRepoUsecase_RegisterProvider(t *testing.T) {
	tests := []struct {
		name         string
		req          repoucm.RegisterProviderRequest
		mock         func(*providerrpmocks.MockIProviderRepository)
		wantResponse *repoucm.RegisterProviderResponse
		wantErr      apperrors.IError
	}{
		{
			name: "success creates github provider",
			req: repoucm.RegisterProviderRequest{
				ProviderType: constant.ProviderTypeGitHub,
				Name:         null.StringFrom("Engineering GitHub"),
				ClientID:     "client-id",
				ClientSecret: "client-secret",
				RedirectURL:  "https://reviewly.test/oauth/callback",
				Scopes:       []string{"git", "read:user"},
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
						assert.Equal(t, []string{"git", "read:user"}, meta.OAuthApp.Scopes)

						provider.ID = 99
					}).Return(nil)
			},
			wantResponse: &repoucm.RegisterProviderResponse{
				ProviderID:   99,
				ProviderType: "github",
				Name:         "Engineering GitHub",
			},
		},
		{
			name: "create failure is wrapped",
			req: repoucm.RegisterProviderRequest{
				ProviderType: constant.ProviderTypeGitLab,
				ClientID:     "client-id",
				ClientSecret: "client-secret",
				RedirectURL:  "https://reviewly.test/oauth/callback",
			},
			mock: func(providerRepository *providerrpmocks.MockIProviderRepository) {
				providerRepository.On("Create", mockCtx, mock.AnythingOfType("*models.Provider")).
					Return(stderrors.New("insert failed"))
			},
			wantErr: apperrors.New(fiber.StatusInternalServerError, stderrors.New("insert failed")),
		},
		{
			name: "unsupported provider fails before create",
			req: repoucm.RegisterProviderRequest{
				ProviderType: constant.ProviderTypeJira,
				ClientID:     "client-id",
				ClientSecret: "client-secret",
				RedirectURL:  "https://reviewly.test/oauth/callback",
			},
			mock:    func(*providerrpmocks.MockIProviderRepository) {},
			wantErr: apperrors.New(fiber.StatusBadRequest, apperrors.ErrUnsupportedProvider),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			u, _, providerRepository, _ := newRepoUsecase(t)
			tt.mock(providerRepository)

			resp, errs := u.RegisterProvider(mockCtx, tt.req)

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

func TestRepoUsecase_Connect(t *testing.T) {
	tests := []struct {
		name         string
		mock         func(*vcssmocks.MockIVCSFactory, *providerrpmocks.MockIProviderRepository)
		wantResponse func(*testing.T, *repoucm.ConnectGitProviderResponse)
		wantErr      apperrors.IError
	}{
		{
			name: "failed to load git provider",
			mock: func(_ *vcssmocks.MockIVCSFactory, providerRepository *providerrpmocks.MockIProviderRepository) {
				providerRepository.On("First", mockCtx, providerrpm.FindByPayload{ID: null.IntFrom(mockProviderID)}).
					Return(nil, stderrors.New("not found"))
			},
			wantErr: apperrors.New(fiber.StatusNotFound, apperrors.ErrProviderNotFound),
		},
		{
			name: "failed to create vcs service",
			mock: func(vcsFactory *vcssmocks.MockIVCSFactory, providerRepository *providerrpmocks.MockIProviderRepository) {
				provider := providerWithMetadata(t, mockProviderID, constant.ProviderTypeGitHub)
				providerRepository.On("First", mockCtx, providerrpm.FindByPayload{ID: null.IntFrom(mockProviderID)}).
					Return(provider, nil)
				vcsFactory.On("ForProvider", provider, mock.Anything).
					Return(nil, apperrors.New(fiber.StatusInternalServerError, apperrors.ErrProviderMetadataIsEmpty))
			},
			wantErr: apperrors.New(
				fiber.StatusInternalServerError,
				apperrors.ErrProviderMetadataIsEmpty,
			),
		},
		{
			name: "failed to build authorize url",
			mock: func(vcsFactory *vcssmocks.MockIVCSFactory, providerRepository *providerrpmocks.MockIProviderRepository) {
				provider := providerWithMetadata(t, mockProviderID, constant.ProviderTypeGitHub)
				vcsService := vcssmocks.NewMockIVCSService(t)
				providerRepository.On("First", mockCtx, providerrpm.FindByPayload{ID: null.IntFrom(mockProviderID)}).
					Return(provider, nil)
				vcsFactory.On("ForProvider", provider, mock.Anything).Return(vcsService, nil)
				vcsService.On("AuthorizeURL", mock.AnythingOfType("string")).
					Return("", apperrors.New(fiber.StatusInternalServerError, stderrors.New("authorize failed")))
			},
			wantErr: apperrors.New(
				fiber.StatusInternalServerError,
				stderrors.New("authorize failed"),
			),
		},
		{
			name: "success returns authorize url and signed state",
			mock: func(vcsFactory *vcssmocks.MockIVCSFactory, providerRepository *providerrpmocks.MockIProviderRepository) {
				provider := providerWithMetadata(t, mockProviderID, constant.ProviderTypeGitHub)
				vcsService := vcssmocks.NewMockIVCSService(t)
				providerRepository.On("First", mockCtx, providerrpm.FindByPayload{ID: null.IntFrom(mockProviderID)}).
					Return(provider, nil)
				vcsFactory.On("ForProvider", provider, mock.Anything).Return(vcsService, nil)
				vcsService.On("AuthorizeURL", mock.AnythingOfType("string")).
					Return("https://github.com/login/oauth/authorize", nil)
			},
			wantResponse: func(t *testing.T, resp *repoucm.ConnectGitProviderResponse) {
				t.Helper()
				require.NotNil(t, resp)
				assert.Equal(t, "https://github.com/login/oauth/authorize", resp.AuthorizeURL)
				assert.NotEmpty(t, resp.State)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			u, vcsFactory, providerRepository, _ := newRepoUsecase(t)
			tt.mock(vcsFactory, providerRepository)

			resp, errs := u.Connect(mockCtx, mockProviderID)

			if tt.wantErr != nil {
				assert.Nil(t, resp)
				assertIError(t, errs, tt.wantErr)
				return
			}
			require.Nil(t, errs)
			tt.wantResponse(t, resp)
		})
	}
}

func TestRepoUsecase_HandleCallback(t *testing.T) {
	tokens := providerrpm.OAuthTokens{
		AccessToken:  "access-token",
		RefreshToken: "refresh-token",
		TokenType:    "bearer",
	}
	repos := []*vcssm.Repository{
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
		{
			ExternalID:    "git-2",
			Name:          "tools",
			FullName:      "miqdadyyy/tools",
			Owner:         "miqdadyyy",
			DefaultBranch: "develop",
			Language:      "Go",
			HTMLURL:       "https://github.com/miqdadyyy/tools",
		},
	}

	tests := []struct {
		name         string
		makeRequest  func(*RepoUsecase) repoucm.CallbackRequest
		mock         func(*vcssmocks.MockIVCSFactory, *providerrpmocks.MockIProviderRepository, *connectedreporpmocks.MockIConnectedRepoRepository)
		wantResponse *repoucm.CallbackResponse
		wantErr      apperrors.IError
	}{
		{
			name: "provider returned oauth error",
			makeRequest: func(*RepoUsecase) repoucm.CallbackRequest {
				return repoucm.CallbackRequest{Error: null.StringFrom("access_denied")}
			},
			mock: func(*vcssmocks.MockIVCSFactory, *providerrpmocks.MockIProviderRepository, *connectedreporpmocks.MockIConnectedRepoRepository) {
			},
			wantErr: apperrors.New(fiber.StatusBadRequest, apperrors.ErrOAuthProviderFailed),
		},
		{
			name: "invalid state fails",
			makeRequest: func(*RepoUsecase) repoucm.CallbackRequest {
				return repoucm.CallbackRequest{Code: "code", State: "not-a-jwt"}
			},
			mock: func(*vcssmocks.MockIVCSFactory, *providerrpmocks.MockIProviderRepository, *connectedreporpmocks.MockIConnectedRepoRepository) {
			},
			wantErr: apperrors.New(fiber.StatusBadRequest, apperrors.ErrInvalidOAuthState),
		},
		{
			name: "load provider fails",
			makeRequest: func(u *RepoUsecase) repoucm.CallbackRequest {
				state, errs := u.signState(mockCtx, mockProviderID)
				require.Nil(t, errs)
				return repoucm.CallbackRequest{Code: "code", State: state}
			},
			mock: func(_ *vcssmocks.MockIVCSFactory, providerRepository *providerrpmocks.MockIProviderRepository, _ *connectedreporpmocks.MockIConnectedRepoRepository) {
				providerRepository.On("First", mockCtx, providerrpm.FindByPayload{ID: null.IntFrom(mockProviderID)}).
					Return(nil, stderrors.New("missing"))
			},
			wantErr: apperrors.New(fiber.StatusNotFound, apperrors.ErrProviderNotFound),
		},
		{
			name: "callback vcs service factory fails",
			makeRequest: func(u *RepoUsecase) repoucm.CallbackRequest {
				state, errs := u.signState(mockCtx, mockProviderID)
				require.Nil(t, errs)
				return repoucm.CallbackRequest{Code: "code", State: state}
			},
			mock: func(vcsFactory *vcssmocks.MockIVCSFactory, providerRepository *providerrpmocks.MockIProviderRepository, _ *connectedreporpmocks.MockIConnectedRepoRepository) {
				provider := providerWithMetadata(t, mockProviderID, constant.ProviderTypeGitHub)
				providerRepository.On("First", mockCtx, providerrpm.FindByPayload{ID: null.IntFrom(mockProviderID)}).
					Return(provider, nil)
				vcsFactory.On("ForProvider", provider, mock.Anything).
					Return(nil, apperrors.New(fiber.StatusInternalServerError, apperrors.ErrProviderMetadataIsEmpty))
			},
			wantErr: apperrors.New(
				fiber.StatusInternalServerError,
				apperrors.ErrProviderMetadataIsEmpty,
			),
		},
		{
			name: "exchange code fails",
			makeRequest: func(u *RepoUsecase) repoucm.CallbackRequest {
				state, errs := u.signState(mockCtx, mockProviderID)
				require.Nil(t, errs)
				return repoucm.CallbackRequest{Code: "bad-code", State: state}
			},
			mock: func(vcsFactory *vcssmocks.MockIVCSFactory, providerRepository *providerrpmocks.MockIProviderRepository, _ *connectedreporpmocks.MockIConnectedRepoRepository) {
				provider := providerWithMetadata(t, mockProviderID, constant.ProviderTypeGitHub)
				vcsService := vcssmocks.NewMockIVCSService(t)
				providerRepository.On("First", mockCtx, providerrpm.FindByPayload{ID: null.IntFrom(mockProviderID)}).
					Return(provider, nil)
				vcsFactory.On("ForProvider", provider, mock.Anything).Return(vcsService, nil)
				vcsService.On("ExchangeCode", mockCtx, "bad-code").
					Return(providerrpm.OAuthTokens{}, apperrors.New(fiber.StatusBadRequest, stderrors.New("bad code")))
			},
			wantErr: apperrors.New(fiber.StatusBadRequest, stderrors.New("bad code")),
		},
		{
			name: "update tokens fails",
			makeRequest: func(u *RepoUsecase) repoucm.CallbackRequest {
				state, errs := u.signState(mockCtx, mockProviderID)
				require.Nil(t, errs)
				return repoucm.CallbackRequest{Code: "code", State: state}
			},
			mock: func(vcsFactory *vcssmocks.MockIVCSFactory, providerRepository *providerrpmocks.MockIProviderRepository, _ *connectedreporpmocks.MockIConnectedRepoRepository) {
				provider := providerWithMetadata(t, mockProviderID, constant.ProviderTypeGitHub)
				vcsService := vcssmocks.NewMockIVCSService(t)
				providerRepository.On("First", mockCtx, providerrpm.FindByPayload{ID: null.IntFrom(mockProviderID)}).
					Return(provider, nil)
				vcsFactory.On("ForProvider", provider, mock.Anything).Return(vcsService, nil)
				vcsService.On("ExchangeCode", mockCtx, "code").Return(tokens, nil)
				providerRepository.On("UpdateOAuthTokens", mockCtx, mockProviderID, tokens).
					Return(stderrors.New("update failed"))
			},
			wantErr: apperrors.New(fiber.StatusInternalServerError, stderrors.New("update failed")),
		},
		{
			name: "reload provider fails after token update",
			makeRequest: func(u *RepoUsecase) repoucm.CallbackRequest {
				state, errs := u.signState(mockCtx, mockProviderID)
				require.Nil(t, errs)
				return repoucm.CallbackRequest{Code: "code", State: state}
			},
			mock: func(vcsFactory *vcssmocks.MockIVCSFactory, providerRepository *providerrpmocks.MockIProviderRepository, _ *connectedreporpmocks.MockIConnectedRepoRepository) {
				provider := providerWithMetadata(t, mockProviderID, constant.ProviderTypeGitHub)
				vcsService := vcssmocks.NewMockIVCSService(t)
				providerRepository.On("First", mockCtx, providerrpm.FindByPayload{ID: null.IntFrom(mockProviderID)}).
					Return(provider, nil).
					Once()
				vcsFactory.On("ForProvider", provider, mock.Anything).Return(vcsService, nil)
				vcsService.On("ExchangeCode", mockCtx, "code").Return(tokens, nil)
				providerRepository.On("UpdateOAuthTokens", mockCtx, mockProviderID, tokens).
					Return(nil)
				providerRepository.On("First", mockCtx, providerrpm.FindByPayload{ID: null.IntFrom(mockProviderID)}).
					Return(nil, stderrors.New("reload failed")).
					Once()
			},
			wantErr: apperrors.New(fiber.StatusNotFound, apperrors.ErrProviderNotFound),
		},
		{
			name: "sync factory fails",
			makeRequest: func(u *RepoUsecase) repoucm.CallbackRequest {
				state, errs := u.signState(mockCtx, mockProviderID)
				require.Nil(t, errs)
				return repoucm.CallbackRequest{Code: "code", State: state}
			},
			mock: func(vcsFactory *vcssmocks.MockIVCSFactory, providerRepository *providerrpmocks.MockIProviderRepository, _ *connectedreporpmocks.MockIConnectedRepoRepository) {
				provider := providerWithMetadata(t, mockProviderID, constant.ProviderTypeGitHub)
				refreshed := providerWithMetadata(t, mockProviderID, constant.ProviderTypeGitHub)
				refreshed.Name = "refreshed github"
				vcsService := vcssmocks.NewMockIVCSService(t)
				providerRepository.On("First", mockCtx, providerrpm.FindByPayload{ID: null.IntFrom(mockProviderID)}).
					Return(provider, nil).
					Once()
				vcsFactory.On("ForProvider", provider, mock.Anything).Return(vcsService, nil)
				vcsService.On("ExchangeCode", mockCtx, "code").Return(tokens, nil)
				providerRepository.On("UpdateOAuthTokens", mockCtx, mockProviderID, tokens).
					Return(nil)
				providerRepository.On("First", mockCtx, providerrpm.FindByPayload{ID: null.IntFrom(mockProviderID)}).
					Return(refreshed, nil).
					Once()
				vcsFactory.On("ForProvider", refreshed, mock.Anything).
					Return(nil, apperrors.New(fiber.StatusInternalServerError, stderrors.New("factory failed")))
			},
			wantErr: apperrors.New(
				fiber.StatusInternalServerError,
				stderrors.New("factory failed"),
			),
		},
		{
			name: "list repos fails",
			makeRequest: func(u *RepoUsecase) repoucm.CallbackRequest {
				state, errs := u.signState(mockCtx, mockProviderID)
				require.Nil(t, errs)
				return repoucm.CallbackRequest{Code: "code", State: state}
			},
			mock: func(vcsFactory *vcssmocks.MockIVCSFactory, providerRepository *providerrpmocks.MockIProviderRepository, _ *connectedreporpmocks.MockIConnectedRepoRepository) {
				provider := providerWithMetadata(t, mockProviderID, constant.ProviderTypeGitHub)
				refreshed := providerWithMetadata(t, mockProviderID, constant.ProviderTypeGitHub)
				refreshed.Name = "refreshed github"
				callbackService := vcssmocks.NewMockIVCSService(t)
				syncService := vcssmocks.NewMockIVCSService(t)
				providerRepository.On("First", mockCtx, providerrpm.FindByPayload{ID: null.IntFrom(mockProviderID)}).
					Return(provider, nil).
					Once()
				vcsFactory.On("ForProvider", provider, mock.Anything).Return(callbackService, nil)
				callbackService.On("ExchangeCode", mockCtx, "code").Return(tokens, nil)
				providerRepository.On("UpdateOAuthTokens", mockCtx, mockProviderID, tokens).
					Return(nil)
				providerRepository.On("First", mockCtx, providerrpm.FindByPayload{ID: null.IntFrom(mockProviderID)}).
					Return(refreshed, nil).
					Once()
				vcsFactory.On("ForProvider", refreshed, mock.Anything).Return(syncService, nil)
				syncService.On("ListRepos", mockCtx).
					Return(nil, apperrors.New(fiber.StatusInternalServerError, stderrors.New("list failed")))
			},
			wantErr: apperrors.New(fiber.StatusInternalServerError, stderrors.New("list failed")),
		},
		{
			name: "bulk upsert fails",
			makeRequest: func(u *RepoUsecase) repoucm.CallbackRequest {
				state, errs := u.signState(mockCtx, mockProviderID)
				require.Nil(t, errs)
				return repoucm.CallbackRequest{Code: "code", State: state}
			},
			mock: func(vcsFactory *vcssmocks.MockIVCSFactory, providerRepository *providerrpmocks.MockIProviderRepository, connectedRepoRepository *connectedreporpmocks.MockIConnectedRepoRepository) {
				provider := providerWithMetadata(t, mockProviderID, constant.ProviderTypeGitHub)
				refreshed := providerWithMetadata(t, mockProviderID, constant.ProviderTypeGitHub)
				refreshed.Name = "refreshed github"
				callbackService := vcssmocks.NewMockIVCSService(t)
				syncService := vcssmocks.NewMockIVCSService(t)
				providerRepository.On("First", mockCtx, providerrpm.FindByPayload{ID: null.IntFrom(mockProviderID)}).
					Return(provider, nil).
					Once()
				vcsFactory.On("ForProvider", provider, mock.Anything).Return(callbackService, nil)
				callbackService.On("ExchangeCode", mockCtx, "code").Return(tokens, nil)
				providerRepository.On("UpdateOAuthTokens", mockCtx, mockProviderID, tokens).
					Return(nil)
				providerRepository.On("First", mockCtx, providerrpm.FindByPayload{ID: null.IntFrom(mockProviderID)}).
					Return(refreshed, nil).
					Once()
				vcsFactory.On("ForProvider", refreshed, mock.Anything).Return(syncService, nil)
				syncService.On("ListRepos", mockCtx).Return(repos, nil)
				connectedRepoRepository.On("BulkUpsert", mockCtx, mock.AnythingOfType("[]*models.ConnectedRepo")).
					Return(stderrors.New("upsert failed"))
			},
			wantErr: apperrors.New(fiber.StatusInternalServerError, stderrors.New("upsert failed")),
		},
		{
			name: "success exchanges code updates tokens and syncs repos",
			makeRequest: func(u *RepoUsecase) repoucm.CallbackRequest {
				state, errs := u.signState(mockCtx, mockProviderID)
				require.Nil(t, errs)
				return repoucm.CallbackRequest{Code: "code", State: state}
			},
			mock: func(vcsFactory *vcssmocks.MockIVCSFactory, providerRepository *providerrpmocks.MockIProviderRepository, connectedRepoRepository *connectedreporpmocks.MockIConnectedRepoRepository) {
				provider := providerWithMetadata(t, mockProviderID, constant.ProviderTypeGitHub)
				refreshed := providerWithMetadata(t, mockProviderID, constant.ProviderTypeGitHub)
				refreshed.Name = "refreshed github"
				callbackService := vcssmocks.NewMockIVCSService(t)
				syncService := vcssmocks.NewMockIVCSService(t)
				providerRepository.On("First", mockCtx, providerrpm.FindByPayload{ID: null.IntFrom(mockProviderID)}).
					Return(provider, nil).
					Once()
				vcsFactory.On("ForProvider", provider, mock.Anything).Return(callbackService, nil)
				callbackService.On("ExchangeCode", mockCtx, "code").Return(tokens, nil)
				providerRepository.On("UpdateOAuthTokens", mockCtx, mockProviderID, tokens).
					Return(nil)
				providerRepository.On("First", mockCtx, providerrpm.FindByPayload{ID: null.IntFrom(mockProviderID)}).
					Return(refreshed, nil).
					Once()
				vcsFactory.On("ForProvider", refreshed, mock.Anything).
					Run(func(args mock.Arguments) {
						persist := args.Get(1)
						require.NotNil(t, persist)
					}).
					Return(syncService, nil)
				syncService.On("ListRepos", mockCtx).Return(repos, nil)
				connectedRepoRepository.On("BulkUpsert", mockCtx, mock.AnythingOfType("[]*models.ConnectedRepo")).
					Run(func(args mock.Arguments) {
						rows := args.Get(1).([]*connectedreporpm.ConnectedRepo)
						require.Len(t, rows, 2)
						assert.Equal(t, mockProviderID, rows[0].ProviderID)
						assert.Equal(t, "git-1", rows[0].ExternalID)
						assert.Equal(t, "miqdadyyy/reviewly", rows[0].FullName)
						assert.True(t, rows[0].Private)
						assert.Equal(t, constant.RepoStatusInactive, rows[0].Status)
						require.NotNil(t, rows[0].LastSyncedAt)
					}).
					Return(nil)
			},
			wantResponse: &repoucm.CallbackResponse{
				ProviderID:  mockProviderID,
				RepoCount:   2,
				RedirectURL: mockDashboard,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			u, vcsFactory, providerRepository, connectedRepoRepository := newRepoUsecase(t)
			tt.mock(vcsFactory, providerRepository, connectedRepoRepository)

			resp, errs := u.HandleCallback(mockCtx, tt.makeRequest(u))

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

func TestRepoUsecase_List(t *testing.T) {
	now := time.Now()
	provider := providerWithMetadata(t, mockProviderID, constant.ProviderTypeGitHub)
	provider.Name = "Engineering GitHub"

	tests := []struct {
		name         string
		mock         func(*connectedreporpmocks.MockIConnectedRepoRepository)
		wantResponse []*repoucm.RepoResponse
		wantErr      apperrors.IError
	}{
		{
			name: "find failure is wrapped",
			mock: func(connectedRepoRepository *connectedreporpmocks.MockIConnectedRepoRepository) {
				connectedRepoRepository.On("FindByPayload", mockCtx, connectedreporpm.FindByPayload{}).
					Return(nil, stderrors.New("find failed"))
			},
			wantErr: apperrors.New(fiber.StatusInternalServerError, stderrors.New("find failed")),
		},
		{
			name: "success maps connected repos",
			mock: func(connectedRepoRepository *connectedreporpmocks.MockIConnectedRepoRepository) {
				connectedRepoRepository.On("FindByPayload", mockCtx, connectedreporpm.FindByPayload{}).
					Return([]*connectedreporpm.ConnectedRepo{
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
							Status:        constant.RepoStatusActive,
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
			},
			wantResponse: []*repoucm.RepoResponse{
				{
					ID:            7,
					ProviderID:    mockProviderID,
					ProviderType:  "github",
					ProviderName:  "Engineering GitHub",
					ExternalID:    "git-1",
					Name:          "reviewly",
					FullName:      "miqdadyyy/reviewly",
					Owner:         "miqdadyyy",
					DefaultBranch: "main",
					Language:      "Go",
					Private:       true,
					Status:        constant.RepoStatusActive,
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
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			u, _, _, connectedRepoRepository := newRepoUsecase(t)
			tt.mock(connectedRepoRepository)

			resp, errs := u.List(mockCtx)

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

func TestRepoUsecase_UpdateStatus(t *testing.T) {
	tests := []struct {
		name    string
		req     repoucm.UpdateRepoStatusRequest
		mock    func(*connectedreporpmocks.MockIConnectedRepoRepository)
		wantErr apperrors.IError
	}{
		{
			name:    "invalid status fails",
			req:     repoucm.UpdateRepoStatusRequest{Status: 1},
			mock:    func(*connectedreporpmocks.MockIConnectedRepoRepository) {},
			wantErr: apperrors.New(fiber.StatusBadRequest, stderrors.New("invalid git status")),
		},
		{
			name: "missing git fails",
			req:  repoucm.UpdateRepoStatusRequest{Status: constant.RepoStatusActive},
			mock: func(connectedRepoRepository *connectedreporpmocks.MockIConnectedRepoRepository) {
				connectedRepoRepository.On("First", mockCtx, connectedreporpm.FindByPayload{ID: null.IntFrom(7)}).
					Return(nil, stderrors.New("missing"))
			},
			wantErr: apperrors.New(fiber.StatusNotFound, apperrors.ErrConnectedRepoNotFound),
		},
		{
			name: "update failure is wrapped",
			req:  repoucm.UpdateRepoStatusRequest{Status: constant.RepoStatusInactive},
			mock: func(connectedRepoRepository *connectedreporpmocks.MockIConnectedRepoRepository) {
				connectedRepoRepository.On("First", mockCtx, connectedreporpm.FindByPayload{ID: null.IntFrom(7)}).
					Return(&connectedreporpm.ConnectedRepo{ID: 7}, nil)
				connectedRepoRepository.On("UpdateStatus", mockCtx, int64(7), constant.RepoStatusInactive).
					Return(stderrors.New("update failed"))
			},
			wantErr: apperrors.New(fiber.StatusInternalServerError, stderrors.New("update failed")),
		},
		{
			name: "success",
			req:  repoucm.UpdateRepoStatusRequest{Status: constant.RepoStatusActive},
			mock: func(connectedRepoRepository *connectedreporpmocks.MockIConnectedRepoRepository) {
				connectedRepoRepository.On("First", mockCtx, connectedreporpm.FindByPayload{ID: null.IntFrom(7)}).
					Return(&connectedreporpm.ConnectedRepo{ID: 7}, nil)
				connectedRepoRepository.On("UpdateStatus", mockCtx, int64(7), constant.RepoStatusActive).
					Return(nil)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			u, _, _, connectedRepoRepository := newRepoUsecase(t)
			tt.mock(connectedRepoRepository)

			errs := u.UpdateStatus(mockCtx, 7, tt.req)

			if tt.wantErr != nil {
				assertIError(t, errs, tt.wantErr)
				return
			}
			assert.Nil(t, errs)
		})
	}
}

func TestRepoUsecase_Disconnect(t *testing.T) {
	tests := []struct {
		name    string
		mock    func(*connectedreporpmocks.MockIConnectedRepoRepository)
		wantErr apperrors.IError
	}{
		{
			name: "delete failure is wrapped",
			mock: func(connectedRepoRepository *connectedreporpmocks.MockIConnectedRepoRepository) {
				connectedRepoRepository.On("Delete", mockCtx, int64(7)).
					Return(stderrors.New("delete failed"))
			},
			wantErr: apperrors.New(fiber.StatusInternalServerError, stderrors.New("delete failed")),
		},
		{
			name: "success",
			mock: func(connectedRepoRepository *connectedreporpmocks.MockIConnectedRepoRepository) {
				connectedRepoRepository.On("Delete", mockCtx, int64(7)).Return(nil)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			u, _, _, connectedRepoRepository := newRepoUsecase(t)
			tt.mock(connectedRepoRepository)

			errs := u.Disconnect(mockCtx, 7)

			if tt.wantErr != nil {
				assertIError(t, errs, tt.wantErr)
				return
			}
			assert.Nil(t, errs)
		})
	}
}

func TestRepoUsecase_BuildProvider(t *testing.T) {
	tests := []struct {
		name           string
		req            repoucm.RegisterProviderRequest
		wantName       string
		assertMetadata func(*testing.T, *providerrpm.Provider)
		wantErr        apperrors.IError
	}{
		{
			name: "github uses default name when not provided",
			req: repoucm.RegisterProviderRequest{
				ProviderType: constant.ProviderTypeGitHub,
				ClientID:     "id",
				ClientSecret: "secret",
				RedirectURL:  "redirect",
				Scopes:       []string{"git"},
			},
			wantName: "github",
			assertMetadata: func(t *testing.T, provider *providerrpm.Provider) {
				var meta providerrpm.ProviderGithubMetadata
				require.NoError(t, provider.GetMetadata(&meta))
				assert.Equal(t, constant.ProviderAuthModeOAuth, meta.AuthMode)
				require.NotNil(t, meta.OAuthApp)
				assert.Equal(t, "id", meta.OAuthApp.ClientID)
			},
		},
		{
			name: "gitlab includes base url",
			req: repoucm.RegisterProviderRequest{
				ProviderType: constant.ProviderTypeGitLab,
				Name:         null.StringFrom("GitLab Self Hosted"),
				ClientID:     "id",
				ClientSecret: "secret",
				RedirectURL:  "redirect",
				BaseURL:      null.StringFrom("https://gitlab.example.com"),
			},
			wantName: "GitLab Self Hosted",
			assertMetadata: func(t *testing.T, provider *providerrpm.Provider) {
				var meta providerrpm.ProviderGitlabMetadata
				require.NoError(t, provider.GetMetadata(&meta))
				assert.Equal(t, constant.ProviderAuthModeOAuth, meta.AuthMode)
				assert.Equal(t, "https://gitlab.example.com", meta.BaseURL)
			},
		},
		{
			name: "bitbucket metadata",
			req: repoucm.RegisterProviderRequest{
				ProviderType: constant.ProviderTypeBitbucket,
				ClientID:     "id",
				ClientSecret: "secret",
				RedirectURL:  "redirect",
			},
			wantName: "bitbucket",
			assertMetadata: func(t *testing.T, provider *providerrpm.Provider) {
				var meta providerrpm.ProviderBitbucketMetadata
				require.NoError(t, provider.GetMetadata(&meta))
				assert.Equal(t, constant.ProviderAuthModeOAuth, meta.AuthMode)
				require.NotNil(t, meta.OAuthApp)
			},
		},
		{
			name:    "unsupported provider",
			req:     repoucm.RegisterProviderRequest{ProviderType: constant.ProviderTypeLinear},
			wantErr: apperrors.New(fiber.StatusBadRequest, apperrors.ErrUnsupportedProvider),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			u, _, _, _ := newRepoUsecase(t)

			provider, errs := u.buildProvider(mockCtx, tt.req)

			if tt.wantErr != nil {
				assert.Nil(t, provider)
				assertIError(t, errs, tt.wantErr)
				return
			}
			require.Nil(t, errs)
			assert.Equal(t, constant.ProviderCategoryVCS, provider.Category)
			assert.Equal(t, tt.req.ProviderType, provider.Type)
			assert.Equal(t, tt.wantName, provider.Name)
			tt.assertMetadata(t, provider)
		})
	}
}

func TestRepoUsecase_SignAndVerifyState(t *testing.T) {
	t.Run("signed state verifies provider id", func(t *testing.T) {
		u, _, _, _ := newRepoUsecase(t)

		state, errs := u.signState(mockCtx, mockProviderID)
		require.Nil(t, errs)
		assert.NotEmpty(t, state)

		providerID, errs := u.verifyState(mockCtx, state)
		require.Nil(t, errs)
		assert.Equal(t, mockProviderID, providerID)
	})

	t.Run("invalid signature fails", func(t *testing.T) {
		u, _, _, _ := newRepoUsecase(t)
		other := &RepoUsecase{cfg: config.Config{JWT: config.JWTConfig{SecretKey: "other-secret"}}}
		state, errs := other.signState(mockCtx, mockProviderID)
		require.Nil(t, errs)

		providerID, errs := u.verifyState(mockCtx, state)

		assert.Zero(t, providerID)
		assertIError(t, errs, apperrors.New(fiber.StatusBadRequest, apperrors.ErrInvalidOAuthState))
	})

	t.Run("wrong signing method fails", func(t *testing.T) {
		u, _, _, _ := newRepoUsecase(t)
		state, err := jwt.NewWithClaims(jwt.SigningMethodNone, jwt.MapClaims{"provider_id": mockProviderID}).
			SignedString(jwt.UnsafeAllowNoneSignatureType)
		require.NoError(t, err)

		providerID, errs := u.verifyState(mockCtx, state)

		assert.Zero(t, providerID)
		assertIError(t, errs, apperrors.New(fiber.StatusBadRequest, apperrors.ErrInvalidOAuthState))
	})

	t.Run("missing provider id fails", func(t *testing.T) {
		u, _, _, _ := newRepoUsecase(t)
		state, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{"nonce": "abc"}).
			SignedString([]byte(mockSecretKey))
		require.NoError(t, err)

		providerID, errs := u.verifyState(mockCtx, state)

		assert.Zero(t, providerID)
		assertIError(t, errs, apperrors.New(fiber.StatusBadRequest, apperrors.ErrInvalidOAuthState))
	})
}

func TestClaimInt64(t *testing.T) {
	tests := []struct {
		name    string
		claims  jwt.MapClaims
		want    int64
		wantErr apperrors.IError
	}{
		{name: "float64 claim", claims: jwt.MapClaims{"provider_id": float64(42)}, want: 42},
		{name: "string claim", claims: jwt.MapClaims{"provider_id": "42"}, want: 42},
		{
			name:    "invalid string claim",
			claims:  jwt.MapClaims{"provider_id": "not-number"},
			wantErr: apperrors.New(fiber.StatusBadRequest, apperrors.ErrInvalidOAuthState),
		},
		{
			name:    "missing claim",
			claims:  jwt.MapClaims{},
			wantErr: apperrors.New(fiber.StatusBadRequest, apperrors.ErrInvalidOAuthState),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, errs := claimInt64(mockCtx, tt.claims, "provider_id")

			if tt.wantErr != nil {
				assert.Zero(t, got)
				assertIError(t, errs, tt.wantErr)
				return
			}
			require.Nil(t, errs)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestToRepoResponse(t *testing.T) {
	now := time.Now()
	provider := providerWithMetadata(t, mockProviderID, constant.ProviderTypeGitLab)
	provider.Name = "GitLab"

	resp := toRepoResponse(&connectedreporpm.ConnectedRepo{
		ID:            11,
		ProviderID:    mockProviderID,
		Provider:      provider,
		ExternalID:    "git-11",
		Name:          "reviewly",
		FullName:      "miqdadyyy/reviewly",
		Owner:         "miqdadyyy",
		DefaultBranch: "main",
		Language:      "Go",
		Private:       true,
		Status:        constant.RepoStatusActive,
		HTMLURL:       "https://gitlab.example.com/miqdadyyy/reviewly",
		LastSyncedAt:  &now,
	})

	assert.Equal(t, &repoucm.RepoResponse{
		ID:            11,
		ProviderID:    mockProviderID,
		ProviderType:  "gitlab",
		ProviderName:  "GitLab",
		ExternalID:    "git-11",
		Name:          "reviewly",
		FullName:      "miqdadyyy/reviewly",
		Owner:         "miqdadyyy",
		DefaultBranch: "main",
		Language:      "Go",
		Private:       true,
		Status:        constant.RepoStatusActive,
		HTMLURL:       "https://gitlab.example.com/miqdadyyy/reviewly",
		LastSyncedAt:  &now,
	}, resp)
}
