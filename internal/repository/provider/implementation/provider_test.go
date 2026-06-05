package implementation

import (
	"context"
	stderrors "errors"
	"testing"
	"time"

	"github.com/miqdadyyy/reviewly/internal/constant"
	"github.com/miqdadyyy/reviewly/internal/pkg/config"
	"github.com/miqdadyyy/reviewly/internal/pkg/encryption"
	encryptionmocks "github.com/miqdadyyy/reviewly/internal/pkg/encryption/mocks"
	pkgrepository "github.com/miqdadyyy/reviewly/internal/pkg/repository"
	providerrpm "github.com/miqdadyyy/reviewly/internal/repository/provider/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"gopkg.in/guregu/null.v4"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var mockCtx = context.Background()

func newProviderRepository(t *testing.T) (*ProviderRepository, *gorm.DB) {
	t.Helper()

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&providerrpm.Provider{}))

	encryptionProvider := encryption.NewAESEncryptionProvider(config.Config{
		Encryption: config.EncryptionConfig{DatabaseIVKey: "test-database-iv"},
	})
	return &ProviderRepository{
		BaseRepository: pkgrepository.NewBaseRepository(db, encryptionProvider),
	}, db
}

func newProvider(
	t *testing.T,
	providerType constant.ProviderType,
	name string,
) *providerrpm.Provider {
	t.Helper()

	provider := &providerrpm.Provider{
		Category: constant.ProviderCategoryVCS,
		Type:     providerType,
		Name:     name,
	}

	var metadata any
	switch providerType {
	case constant.ProviderTypeGitHub:
		metadata = providerrpm.ProviderGithubMetadata{
			AuthMode: constant.ProviderAuthModeOAuth,
			OAuthApp: &providerrpm.OAuthApp{
				ClientID:     "github-client",
				ClientSecret: "github-secret",
				RedirectURL:  "https://reviewly.test/github/callback",
				Scopes:       []string{"git"},
			},
		}
	case constant.ProviderTypeGitLab:
		metadata = providerrpm.ProviderGitlabMetadata{
			AuthMode: constant.ProviderAuthModeOAuth,
			BaseURL:  "https://gitlab.example.com",
			OAuthApp: &providerrpm.OAuthApp{
				ClientID:     "gitlab-client",
				ClientSecret: "gitlab-secret",
				RedirectURL:  "https://reviewly.test/gitlab/callback",
			},
		}
	case constant.ProviderTypeBitbucket:
		metadata = providerrpm.ProviderBitbucketMetadata{
			AuthMode: constant.ProviderAuthModeOAuth,
			OAuthApp: &providerrpm.OAuthApp{
				ClientID:     "bitbucket-client",
				ClientSecret: "bitbucket-secret",
				RedirectURL:  "https://reviewly.test/bitbucket/callback",
			},
		}
	default:
		require.FailNowf(t, "unsupported provider type", "%s", providerType)
	}

	require.NoError(t, provider.SetMetadata(metadata))
	return provider
}

func createProvider(
	t *testing.T,
	repo *ProviderRepository,
	provider *providerrpm.Provider,
) *providerrpm.Provider {
	t.Helper()
	require.NoError(t, repo.Create(mockCtx, provider))
	return provider
}

func TestProviderRepository_Create(t *testing.T) {
	tests := []struct {
		name    string
		data    *providerrpm.Provider
		wantErr bool
		assert  func(*testing.T, *gorm.DB, *providerrpm.Provider)
	}{
		{
			name: "success generates encryption key and stores encrypted metadata",
			data: newProvider(t, constant.ProviderTypeGitHub, "Engineering GitHub"),
			assert: func(t *testing.T, db *gorm.DB, provider *providerrpm.Provider) {
				t.Helper()
				assert.NotZero(t, provider.ID)
				assert.NotEmpty(t, provider.EncryptionKey)
				assert.NotEmpty(t, provider.Metadata.EncryptedValue)

				var raw providerrpm.Provider
				require.NoError(t, db.First(&raw, provider.ID).Error)
				assert.NotEmpty(t, raw.Metadata.EncryptedValue)
				assert.Empty(t, raw.Metadata.Data)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo, db := newProviderRepository(t)

			err := repo.Create(mockCtx, tt.data)

			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			tt.assert(t, db, tt.data)
		})
	}
}

func TestProviderRepository_CreateEncryptFailure(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&providerrpm.Provider{}))

	encryptionProvider := encryptionmocks.NewMockIEncryptionProvider(t)
	encryptionProvider.On("GenerateSecretKey").Return("test-secret-key")
	encryptionProvider.On("Encrypt", mock.Anything, "test-secret-key").
		Return(nil, stderrors.New("encrypt failed"))
	repo := &ProviderRepository{
		BaseRepository: pkgrepository.NewBaseRepository(db, encryptionProvider),
	}
	provider := newProvider(t, constant.ProviderTypeGitHub, "Engineering GitHub")

	err = repo.Create(mockCtx, provider)

	require.Error(t, err)
	assert.EqualError(t, err, "encrypt failed")
}

func TestProviderRepository_First(t *testing.T) {
	tests := []struct {
		name      string
		payload   providerrpm.FindByPayload
		seed      func(*testing.T, *ProviderRepository) *providerrpm.Provider
		wantErr   bool
		wantName  string
		assertMet func(*testing.T, *providerrpm.Provider)
	}{
		{
			name: "finds by id and decrypts metadata",
			seed: func(t *testing.T, repo *ProviderRepository) *providerrpm.Provider {
				return createProvider(
					t,
					repo,
					newProvider(t, constant.ProviderTypeGitHub, "Engineering GitHub"),
				)
			},
			wantName: "Engineering GitHub",
			assertMet: func(t *testing.T, provider *providerrpm.Provider) {
				var meta providerrpm.ProviderGithubMetadata
				require.NoError(t, provider.GetMetadata(&meta))
				assert.Equal(t, constant.ProviderAuthModeOAuth, meta.AuthMode)
				require.NotNil(t, meta.OAuthApp)
				assert.Equal(t, "github-client", meta.OAuthApp.ClientID)
			},
		},
		{
			name:    "missing provider returns error",
			payload: providerrpm.FindByPayload{ID: null.IntFrom(404)},
			seed: func(*testing.T, *ProviderRepository) *providerrpm.Provider {
				return nil
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo, _ := newProviderRepository(t)
			seeded := tt.seed(t, repo)
			payload := tt.payload
			if seeded != nil && !payload.ID.Valid {
				payload.ID = null.IntFrom(seeded.ID)
			}

			got, err := repo.First(mockCtx, payload)

			if tt.wantErr {
				require.Error(t, err)
				assert.Nil(t, got)
				return
			}
			require.NoError(t, err)
			require.NotNil(t, got)
			assert.Equal(t, tt.wantName, got.Name)
			tt.assertMet(t, got)
		})
	}
}

func TestProviderRepository_FindByPayload(t *testing.T) {
	tests := []struct {
		name      string
		payload   providerrpm.FindByPayload
		wantNames []string
	}{
		{
			name: "filters by category type and search",
			payload: providerrpm.FindByPayload{
				Category: null.StringFrom(string(constant.ProviderCategoryVCS)),
				Type:     null.StringFrom(string(constant.ProviderTypeGitHub)),
				Search:   null.StringFrom("Hub"),
			},
			wantNames: []string{"Engineering GitHub"},
		},
		{
			name:      "applies limit and page",
			payload:   providerrpm.FindByPayload{Limit: 1, Page: 2},
			wantNames: []string{"Engineering GitHub"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo, _ := newProviderRepository(t)
			gitHub := createProvider(
				t,
				repo,
				newProvider(t, constant.ProviderTypeGitHub, "Engineering GitHub"),
			)
			gitLab := createProvider(
				t,
				repo,
				newProvider(t, constant.ProviderTypeGitLab, "Platform GitLab"),
			)
			require.NoError(
				t,
				repo.BaseRepository.GetDatabaseInstance().
					Model(&providerrpm.Provider{}).
					Where("id = ?", gitHub.ID).
					Update("updated_at", time.Now().Add(-time.Hour)).
					Error,
			)
			require.NoError(
				t,
				repo.BaseRepository.GetDatabaseInstance().
					Model(&providerrpm.Provider{}).
					Where("id = ?", gitLab.ID).
					Update("updated_at", time.Now()).
					Error,
			)

			got, err := repo.FindByPayload(mockCtx, tt.payload)

			require.NoError(t, err)
			require.Len(t, got, len(tt.wantNames))
			for i, wantName := range tt.wantNames {
				assert.Equal(t, wantName, got[i].Name)
				assert.NotEmpty(t, got[i].Metadata.Data)
			}
		})
	}
}

func TestProviderRepository_CountByPayload(t *testing.T) {
	repo, _ := newProviderRepository(t)
	createProvider(t, repo, newProvider(t, constant.ProviderTypeGitHub, "Engineering GitHub"))
	createProvider(t, repo, newProvider(t, constant.ProviderTypeGitLab, "Platform GitLab"))

	tests := []struct {
		name    string
		payload providerrpm.FindByPayload
		want    int64
	}{
		{name: "counts all", payload: providerrpm.FindByPayload{}, want: 2},
		{
			name: "counts by type",
			payload: providerrpm.FindByPayload{
				Type: null.StringFrom(string(constant.ProviderTypeGitHub)),
			},
			want: 1,
		},
		{
			name:    "counts by search",
			payload: providerrpm.FindByPayload{Search: null.StringFrom("Git")},
			want:    2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := repo.CountByPayload(mockCtx, tt.payload)

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestProviderRepository_Update(t *testing.T) {
	repo, _ := newProviderRepository(t)
	provider := createProvider(t, repo, newProvider(t, constant.ProviderTypeGitLab, "Old GitLab"))
	provider.Name = "New GitLab"
	require.NoError(t, provider.SetMetadata(providerrpm.ProviderGitlabMetadata{
		AuthMode: constant.ProviderAuthModeOAuth,
		BaseURL:  "https://gitlab.new.example.com",
		OAuthApp: &providerrpm.OAuthApp{
			ClientID:     "new-client",
			ClientSecret: "new-secret",
			RedirectURL:  "https://reviewly.test/new/callback",
		},
	}))

	err := repo.Update(mockCtx, provider)

	require.NoError(t, err)
	got, err := repo.First(mockCtx, providerrpm.FindByPayload{ID: null.IntFrom(provider.ID)})
	require.NoError(t, err)
	assert.Equal(t, "New GitLab", got.Name)
	var meta providerrpm.ProviderGitlabMetadata
	require.NoError(t, got.GetMetadata(&meta))
	assert.Equal(t, "https://gitlab.new.example.com", meta.BaseURL)
	assert.Equal(t, "new-client", meta.OAuthApp.ClientID)
}

func TestProviderRepository_UpdateOAuthTokens(t *testing.T) {
	tests := []struct {
		name       string
		provider   *providerrpm.Provider
		providerID func(*providerrpm.Provider) int64
		tokens     providerrpm.OAuthTokens
		wantErr    bool
		assert     func(*testing.T, *ProviderRepository, *providerrpm.Provider, providerrpm.OAuthTokens)
	}{
		{
			name:     "updates oauth tokens and preserves app metadata",
			provider: newProvider(t, constant.ProviderTypeGitHub, "Engineering GitHub"),
			providerID: func(provider *providerrpm.Provider) int64 {
				return provider.ID
			},
			tokens: providerrpm.OAuthTokens{
				AccessToken:  "new-access",
				RefreshToken: "new-refresh",
				TokenType:    "bearer",
			},
			assert: func(t *testing.T, repo *ProviderRepository, provider *providerrpm.Provider, tokens providerrpm.OAuthTokens) {
				got, err := repo.First(
					mockCtx,
					providerrpm.FindByPayload{ID: null.IntFrom(provider.ID)},
				)
				require.NoError(t, err)
				var meta providerrpm.ProviderGithubMetadata
				require.NoError(t, got.GetMetadata(&meta))
				require.NotNil(t, meta.OAuthApp)
				assert.Equal(t, "github-client", meta.OAuthApp.ClientID)
				require.NotNil(t, meta.OAuth)
				assert.Equal(t, tokens.AccessToken, meta.OAuth.AccessToken)
				assert.Equal(t, tokens.RefreshToken, meta.OAuth.RefreshToken)
			},
		},
		{
			name:     "missing provider returns error",
			provider: newProvider(t, constant.ProviderTypeGitHub, "Engineering GitHub"),
			providerID: func(*providerrpm.Provider) int64 {
				return 404
			},
			tokens:  providerrpm.OAuthTokens{AccessToken: "new-access"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo, _ := newProviderRepository(t)
			createProvider(t, repo, tt.provider)

			err := repo.UpdateOAuthTokens(mockCtx, tt.providerID(tt.provider), tt.tokens)

			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			tt.assert(t, repo, tt.provider, tt.tokens)
		})
	}
}

func TestProviderRepository_Delete(t *testing.T) {
	repo, _ := newProviderRepository(t)
	provider := createProvider(t, repo, newProvider(t, constant.ProviderTypeBitbucket, "Bitbucket"))

	err := repo.Delete(mockCtx, provider.ID)

	require.NoError(t, err)
	got, err := repo.First(mockCtx, providerrpm.FindByPayload{ID: null.IntFrom(provider.ID)})
	require.Error(t, err)
	assert.Nil(t, got)
}

func TestApplyFindByPayload(t *testing.T) {
	repo, _ := newProviderRepository(t)
	createProvider(t, repo, newProvider(t, constant.ProviderTypeGitHub, "Engineering GitHub"))
	createProvider(t, repo, newProvider(t, constant.ProviderTypeGitLab, "Platform GitLab"))

	db := applyFindByPayload(
		repo.BaseRepository.GetDatabaseInstance().Model(&providerrpm.Provider{}),
		providerrpm.FindByPayload{
			Category: null.StringFrom(string(constant.ProviderCategoryVCS)),
			Type:     null.StringFrom(string(constant.ProviderTypeGitHub)),
			Search:   null.StringFrom("Engineering"),
		},
	)

	var count int64
	require.NoError(t, db.Count(&count).Error)
	assert.Equal(t, int64(1), count)
}
