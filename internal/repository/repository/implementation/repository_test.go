package implementation

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/miqdadyyy/reviewly/internal/constant"
	"github.com/miqdadyyy/reviewly/internal/pkg/config"
	"github.com/miqdadyyy/reviewly/internal/pkg/encryption"
	pkgrepository "github.com/miqdadyyy/reviewly/internal/pkg/repository"
	providerrpm "github.com/miqdadyyy/reviewly/internal/repository/provider/models"
	repositoryrpm "github.com/miqdadyyy/reviewly/internal/repository/repository/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/guregu/null.v4"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var mockCtx = context.Background()

func newRepository(t *testing.T) (*Repository, *gorm.DB) {
	t.Helper()

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.Exec("PRAGMA foreign_keys = ON").Error)
	require.NoError(t, db.AutoMigrate(&providerrpm.Provider{}, &repositoryrpm.Repository{}))

	encryptionProvider := encryption.NewAESEncryptionProvider(config.Config{
		Encryption: config.EncryptionConfig{DatabaseIVKey: "test-database-iv"},
	})
	return &Repository{
		BaseRepository: pkgrepository.NewBaseRepository(db, encryptionProvider),
	}, db
}

func seedProvider(
	t *testing.T,
	db *gorm.DB,
	name string,
	providerType constant.ProviderType,
) *providerrpm.Provider {
	t.Helper()

	provider := &providerrpm.Provider{
		Category:      constant.ProviderCategoryVCS,
		Type:          providerType,
		Name:          name,
		EncryptionKey: "plain-test-key",
	}
	switch providerType {
	case constant.ProviderTypeGitHub:
		require.NoError(
			t,
			provider.SetMetadata(
				providerrpm.ProviderGithubMetadata{AuthMode: constant.ProviderAuthModeOAuth},
			),
		)
	case constant.ProviderTypeGitLab:
		require.NoError(
			t,
			provider.SetMetadata(
				providerrpm.ProviderGitlabMetadata{AuthMode: constant.ProviderAuthModeOAuth},
			),
		)
	case constant.ProviderTypeBitbucket:
		require.NoError(
			t,
			provider.SetMetadata(
				providerrpm.ProviderBitbucketMetadata{AuthMode: constant.ProviderAuthModeOAuth},
			),
		)
	default:
		require.FailNowf(t, "unsupported provider type", "%s", providerType)
	}
	provider.Metadata.EncryptedValue = string(provider.Metadata.Data)
	require.NoError(t, db.Create(provider).Error)
	return provider
}

func seedAIProvider(t *testing.T, db *gorm.DB) *providerrpm.Provider {
	t.Helper()

	provider := &providerrpm.Provider{
		Category:      constant.ProviderCategoryAI,
		Type:          constant.ProviderTypeOpenAI,
		Name:          "OpenAI",
		EncryptionKey: "plain-test-key",
	}
	require.NoError(
		t,
		provider.SetMetadata(providerrpm.ProviderAIMetadata{APIKey: "test-key", Model: "gpt-test"}),
	)
	provider.Metadata.EncryptedValue = string(provider.Metadata.Data)
	require.NoError(t, db.Create(provider).Error)
	return provider
}

func newRepositoryModel(
	providerID int64,
	externalID, fullName string,
) *repositoryrpm.Repository {
	return &repositoryrpm.Repository{
		ProviderID:    providerID,
		ExternalID:    externalID,
		Name:          fullName[strings.LastIndex(fullName, "/")+1:],
		FullName:      fullName,
		Owner:         "miqdadyyy",
		DefaultBranch: "main",
		Language:      "Go",
		HTMLURL:       "https://example.com/" + fullName,
	}
}

func TestRepository_TableName(t *testing.T) {
	assert.Equal(t, "repositories", repositoryrpm.Repository{}.TableName())
}

func TestRepository_BulkUpsert(t *testing.T) {
	tests := []struct {
		name   string
		seed   func(*testing.T, *gorm.DB, *providerrpm.Provider)
		items  func(*providerrpm.Provider) []*repositoryrpm.Repository
		assert func(*testing.T, *gorm.DB, *providerrpm.Provider)
	}{
		{
			name: "empty items is no-op",
			items: func(*providerrpm.Provider) []*repositoryrpm.Repository {
				return nil
			},
			assert: func(t *testing.T, db *gorm.DB, _ *providerrpm.Provider) {
				var count int64
				require.NoError(t, db.Model(&repositoryrpm.Repository{}).Count(&count).Error)
				assert.Zero(t, count)
			},
		},
		{
			name: "inserts new repos",
			items: func(provider *providerrpm.Provider) []*repositoryrpm.Repository {
				return []*repositoryrpm.Repository{
					newRepositoryModel(provider.ID, "git-1", "miqdadyyy/reviewly"),
					newRepositoryModel(provider.ID, "git-2", "miqdadyyy/tools"),
				}
			},
			assert: func(t *testing.T, db *gorm.DB, _ *providerrpm.Provider) {
				var count int64
				require.NoError(t, db.Model(&repositoryrpm.Repository{}).Count(&count).Error)
				assert.Equal(t, int64(2), count)
			},
		},
		{
			name: "updates existing git on provider external conflict",
			seed: func(t *testing.T, db *gorm.DB, provider *providerrpm.Provider) {
				repo := newRepositoryModel(provider.ID, "git-1", "miqdadyyy/old-name")
				repo.Language = "TypeScript"
				repo.Status = constant.GitStatusActive
				require.NoError(t, db.Create(repo).Error)
			},
			items: func(provider *providerrpm.Provider) []*repositoryrpm.Repository {
				item := newRepositoryModel(provider.ID, "git-1", "miqdadyyy/reviewly")
				item.Private = true
				item.Language = "Go"
				return []*repositoryrpm.Repository{item}
			},
			assert: func(t *testing.T, db *gorm.DB, provider *providerrpm.Provider) {
				var count int64
				require.NoError(t, db.Model(&repositoryrpm.Repository{}).Count(&count).Error)
				assert.Equal(t, int64(1), count)

				var got repositoryrpm.Repository
				require.NoError(
					t,
					db.Where("provider_id = ? AND external_id = ?", provider.ID, "git-1").
						First(&got).
						Error,
				)
				assert.Equal(t, "miqdadyyy/reviewly", got.FullName)
				assert.Equal(t, "Go", got.Language)
				assert.True(t, got.Private)
				assert.Equal(t, constant.GitStatusActive, got.Status)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo, db := newRepository(t)
			provider := seedProvider(t, db, "GitHub", constant.ProviderTypeGitHub)
			if tt.seed != nil {
				tt.seed(t, db, provider)
			}

			err := repo.BulkUpsert(mockCtx, tt.items(provider))

			require.NoError(t, err)
			tt.assert(t, db, provider)
		})
	}
}

func TestRepository_FindByPayload(t *testing.T) {
	tests := []struct {
		name          string
		payload       repositoryrpm.FindByPayload
		wantFullNames []string
		wantProvider  bool
	}{
		{
			name: "filters by provider and search with provider preload",
			payload: repositoryrpm.FindByPayload{
				ProviderID: null.IntFrom(1),
				Search:     null.StringFrom("review"),
			},
			wantFullNames: []string{"miqdadyyy/reviewly"},
			wantProvider:  true,
		},
		{
			name:          "orders by full name and applies pagination",
			payload:       repositoryrpm.FindByPayload{Limit: 1, Page: 2},
			wantFullNames: []string{"miqdadyyy/tools"},
			wantProvider:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo, db := newRepository(t)
			provider := seedProvider(t, db, "GitHub", constant.ProviderTypeGitHub)
			otherProvider := seedProvider(t, db, "GitLab", constant.ProviderTypeGitLab)
			aiProvider := seedAIProvider(t, db)
			seedRepositorys(t, db, provider, otherProvider, aiProvider)
			payload := tt.payload
			if payload.ProviderID.Valid {
				payload.ProviderID = null.IntFrom(provider.ID)
			}

			got, err := repo.FindByPayload(mockCtx, payload)

			require.NoError(t, err)
			require.Len(t, got, len(tt.wantFullNames))
			for i, wantFullName := range tt.wantFullNames {
				assert.Equal(t, wantFullName, got[i].FullName)
				if tt.wantProvider {
					require.NotNil(t, got[i].Provider)
					assert.NotEmpty(t, got[i].Provider.Name)
					require.NotNil(t, got[i].AIConnector)
					assert.Equal(t, "OpenAI", got[i].AIConnector.Name)
				}
			}
		})
	}
}

func TestRepository_First(t *testing.T) {
	tests := []struct {
		name     string
		payload  func(*providerrpm.Provider, *repositoryrpm.Repository) repositoryrpm.FindByPayload
		wantErr  bool
		wantName string
	}{
		{
			name: "finds by id and preloads provider",
			payload: func(_ *providerrpm.Provider, repo *repositoryrpm.Repository) repositoryrpm.FindByPayload {
				return repositoryrpm.FindByPayload{ID: null.IntFrom(repo.ID)}
			},
			wantName: "reviewly",
		},
		{
			name: "missing git returns error",
			payload: func(*providerrpm.Provider, *repositoryrpm.Repository) repositoryrpm.FindByPayload {
				return repositoryrpm.FindByPayload{ID: null.IntFrom(404)}
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo, db := newRepository(t)
			provider := seedProvider(t, db, "GitHub", constant.ProviderTypeGitHub)
			aiProvider := seedAIProvider(t, db)
			item := newRepositoryModel(provider.ID, "git-1", "miqdadyyy/reviewly")
			item.AIConnectorID = null.IntFrom(aiProvider.ID)
			require.NoError(t, db.Create(item).Error)

			got, err := repo.First(mockCtx, tt.payload(provider, item))

			if tt.wantErr {
				require.Error(t, err)
				assert.Nil(t, got)
				return
			}
			require.NoError(t, err)
			require.NotNil(t, got)
			assert.Equal(t, tt.wantName, got.Name)
			require.NotNil(t, got.Provider)
			assert.Equal(t, "GitHub", got.Provider.Name)
			require.NotNil(t, got.AIConnector)
			assert.Equal(t, "OpenAI", got.AIConnector.Name)
		})
	}
}

func TestRepository_Delete(t *testing.T) {
	repo, db := newRepository(t)
	provider := seedProvider(t, db, "GitHub", constant.ProviderTypeGitHub)
	item := newRepositoryModel(provider.ID, "git-1", "miqdadyyy/reviewly")
	require.NoError(t, db.Create(item).Error)

	err := repo.Delete(mockCtx, item.ID)

	require.NoError(t, err)
	var count int64
	require.NoError(
		t,
		db.Model(&repositoryrpm.Repository{}).Where("id = ?", item.ID).Count(&count).Error,
	)
	assert.Zero(t, count)
}

func TestRepository_UpdateStatus(t *testing.T) {
	repo, db := newRepository(t)
	provider := seedProvider(t, db, "GitHub", constant.ProviderTypeGitHub)
	item := newRepositoryModel(provider.ID, "git-1", "miqdadyyy/reviewly")
	require.NoError(t, db.Create(item).Error)

	err := repo.UpdateStatus(mockCtx, item.ID, constant.GitStatusActive)

	require.NoError(t, err)
	var got repositoryrpm.Repository
	require.NoError(t, db.First(&got, item.ID).Error)
	assert.Equal(t, constant.GitStatusActive, got.Status)
}

func TestRepository_UpdateAIConnector(t *testing.T) {
	repo, db := newRepository(t)
	provider := seedProvider(t, db, "GitHub", constant.ProviderTypeGitHub)
	aiProvider := seedAIProvider(t, db)
	item := newRepositoryModel(provider.ID, "git-1", "miqdadyyy/reviewly")
	require.NoError(t, db.Create(item).Error)

	err := repo.UpdateAIConnector(mockCtx, item.ID, null.IntFrom(aiProvider.ID))

	require.NoError(t, err)
	var got repositoryrpm.Repository
	require.NoError(t, db.First(&got, item.ID).Error)
	require.True(t, got.AIConnectorID.Valid)
	assert.Equal(t, aiProvider.ID, got.AIConnectorID.Int64)

	err = repo.UpdateAIConnector(mockCtx, item.ID, null.Int{})

	require.NoError(t, err)
	var cleared repositoryrpm.Repository
	require.NoError(t, db.First(&cleared, item.ID).Error)
	assert.False(t, cleared.AIConnectorID.Valid)
}

func TestRepository_DeleteByProvider(t *testing.T) {
	repo, db := newRepository(t)
	provider := seedProvider(t, db, "GitHub", constant.ProviderTypeGitHub)
	otherProvider := seedProvider(t, db, "GitLab", constant.ProviderTypeGitLab)
	aiProvider := seedAIProvider(t, db)
	seedRepositorys(t, db, provider, otherProvider, aiProvider)

	err := repo.DeleteByProvider(mockCtx, provider.ID)

	require.NoError(t, err)
	var deletedCount int64
	require.NoError(
		t,
		db.Model(&repositoryrpm.Repository{}).
			Where("provider_id = ?", provider.ID).
			Count(&deletedCount).
			Error,
	)
	assert.Zero(t, deletedCount)

	var remainingCount int64
	require.NoError(
		t,
		db.Model(&repositoryrpm.Repository{}).
			Where("provider_id = ?", otherProvider.ID).
			Count(&remainingCount).
			Error,
	)
	assert.Equal(t, int64(1), remainingCount)
}

func TestRepositoryApplyFindByPayload(t *testing.T) {
	repo, db := newRepository(t)
	provider := seedProvider(t, db, "GitHub", constant.ProviderTypeGitHub)
	otherProvider := seedProvider(t, db, "GitLab", constant.ProviderTypeGitLab)
	seedRepositorys(t, db, provider, otherProvider, nil)

	query := applyFindByPayload(
		repo.BaseRepository.GetDatabaseInstance().Model(&repositoryrpm.Repository{}),
		repositoryrpm.FindByPayload{
			ProviderID: null.IntFrom(provider.ID),
			Search:     null.StringFrom("review"),
		},
	)

	var count int64
	require.NoError(t, query.Count(&count).Error)
	assert.Equal(t, int64(1), count)
}

func seedRepositorys(
	t *testing.T,
	db *gorm.DB,
	provider *providerrpm.Provider,
	otherProvider *providerrpm.Provider,
	aiProvider *providerrpm.Provider,
) {
	t.Helper()
	now := time.Now()
	items := []*repositoryrpm.Repository{
		newRepositoryModel(provider.ID, "git-1", "miqdadyyy/reviewly"),
		newRepositoryModel(provider.ID, "git-2", "miqdadyyy/tools"),
		newRepositoryModel(otherProvider.ID, "git-3", "other/archive"),
	}
	for _, item := range items {
		item.LastSyncedAt = &now
		if aiProvider != nil {
			item.AIConnectorID = null.IntFrom(aiProvider.ID)
		}
		require.NoError(t, db.Create(item).Error)
	}
}
