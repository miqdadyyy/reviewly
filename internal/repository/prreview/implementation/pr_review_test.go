package implementation

import (
	"context"
	"testing"

	"github.com/miqdadyyy/reviewly/internal/constant"
	"github.com/miqdadyyy/reviewly/internal/pkg/config"
	"github.com/miqdadyyy/reviewly/internal/pkg/encryption"
	pkgrepository "github.com/miqdadyyy/reviewly/internal/pkg/repository"
	providerrpm "github.com/miqdadyyy/reviewly/internal/repository/provider/models"
	prreviewrpm "github.com/miqdadyyy/reviewly/internal/repository/prreview/models"
	repositoryrpm "github.com/miqdadyyy/reviewly/internal/repository/repository/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/guregu/null.v4"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var mockCtx = context.Background()

func newPRReviewRepository(t *testing.T) (*PRReviewRepository, *gorm.DB) {
	t.Helper()

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.Exec("PRAGMA foreign_keys = ON").Error)
	require.NoError(t, db.AutoMigrate(
		&providerrpm.Provider{},
		&repositoryrpm.Repository{},
		&prreviewrpm.PRReview{},
		&prreviewrpm.PRReviewComment{},
	))

	encryptionProvider := encryption.NewAESEncryptionProvider(config.Config{
		Encryption: config.EncryptionConfig{DatabaseIVKey: "test-database-iv"},
	})
	return &PRReviewRepository{
		BaseRepository: pkgrepository.NewBaseRepository(db, encryptionProvider),
	}, db
}

func seedProvider(t *testing.T, db *gorm.DB) *providerrpm.Provider {
	t.Helper()
	provider := &providerrpm.Provider{
		Category:      constant.ProviderCategoryVCS,
		Type:          constant.ProviderTypeGitHub,
		Name:          "GitHub",
		EncryptionKey: "plain-test-key",
	}
	meta := providerrpm.ProviderGithubMetadata{AuthMode: constant.ProviderAuthModeOAuth}
	require.NoError(t, provider.SetMetadata(meta))
	provider.Metadata.EncryptedValue = string(provider.Metadata.Data)
	require.NoError(t, db.Create(provider).Error)
	return provider
}

func seedRepository(
	t *testing.T,
	db *gorm.DB,
	providerID int64,
) *repositoryrpm.Repository {
	t.Helper()
	repo := &repositoryrpm.Repository{
		ProviderID:    providerID,
		ExternalID:    "git-1",
		Name:          "reviewly",
		FullName:      "miqdadyyy/reviewly",
		Owner:         "miqdadyyy",
		DefaultBranch: "main",
	}
	require.NoError(t, db.Create(repo).Error)
	return repo
}

func seedPRReview(
	t *testing.T,
	db *gorm.DB,
	repositoryID, connectorID int64,
	status, headSHA string,
) *prreviewrpm.PRReview {
	t.Helper()
	review := &prreviewrpm.PRReview{
		RepositoryID: repositoryID,
		PRNumber:     42,
		HeadSHA:      headSHA,
		ProviderType: constant.ProviderTypeGitHub,
		ConnectorID:  connectorID,
		Model:        "gpt-4",
		SystemPrompt: "sys",
		UserPrompt:   "usr",
		Status:       status,
	}
	require.NoError(t, db.Create(review).Error)
	return review
}

func TestPRReviewRepository_MarkRetryConsumed(t *testing.T) {
	repo, db := newPRReviewRepository(t)
	provider := seedProvider(t, db)
	connRepo := seedRepository(t, db, provider.ID)
	review := seedPRReview(t, db, connRepo.ID, provider.ID, constant.PRReviewStatusFailed, "abc123")

	token := "my-retry-token"
	require.NoError(t, db.Model(review).Update("retry_token", token).Error)

	err := repo.MarkRetryConsumed(mockCtx, review.ID)
	require.NoError(t, err)

	var got prreviewrpm.PRReview
	require.NoError(t, db.First(&got, review.ID).Error)
	assert.True(t, got.RetryTokenUsedAt.Valid, "retry_token_used_at should be set")
	assert.False(t, got.RetryToken.Valid, "retry_token should be cleared")

	err = repo.MarkRetryConsumed(mockCtx, review.ID)
	require.ErrorIs(t, err, gorm.ErrRecordNotFound)
}

func TestPRReviewRepository_ListActiveCommentsByPR(t *testing.T) {
	repo, db := newPRReviewRepository(t)
	provider := seedProvider(t, db)
	connRepo := seedRepository(t, db, provider.ID)

	review1 := seedPRReview(
		t,
		db,
		connRepo.ID,
		provider.ID,
		constant.PRReviewStatusSucceeded,
		"sha-1",
	)
	review2 := seedPRReview(
		t,
		db,
		connRepo.ID,
		provider.ID,
		constant.PRReviewStatusSucceeded,
		"sha-2",
	)

	activeComment := &prreviewrpm.PRReviewComment{
		PRReviewID:        review1.ID,
		Kind:              constant.PRReviewCommentKindInline,
		ProviderCommentID: null.StringFrom("prov-1"),
		Body:              "active issue",
		Status:            constant.PRReviewCommentStatusActive,
	}
	require.NoError(t, db.Create(activeComment).Error)

	resolvedComment := &prreviewrpm.PRReviewComment{
		PRReviewID:        review2.ID,
		Kind:              constant.PRReviewCommentKindInline,
		ProviderCommentID: null.StringFrom("prov-2"),
		Body:              "resolved issue",
		Status:            constant.PRReviewCommentStatusResolved,
	}
	require.NoError(t, db.Create(resolvedComment).Error)

	results, err := repo.ListActiveCommentsByPR(mockCtx, connRepo.ID, 42)
	require.NoError(t, err)
	require.Len(t, results, 1)
	assert.Equal(t, activeComment.ID, results[0].ID)
	assert.Equal(t, constant.PRReviewCommentStatusActive, results[0].Status)
}

func TestPRReviewRepository_FindRunningByKey(t *testing.T) {
	repo, db := newPRReviewRepository(t)
	provider := seedProvider(t, db)
	connRepo := seedRepository(t, db, provider.ID)

	runningReview := seedPRReview(
		t,
		db,
		connRepo.ID,
		provider.ID,
		constant.PRReviewStatusRunning,
		"target-sha",
	)
	_ = seedPRReview(t, db, connRepo.ID, provider.ID, constant.PRReviewStatusFailed, "target-sha")
	_ = seedPRReview(t, db, connRepo.ID, provider.ID, constant.PRReviewStatusRunning, "other-sha")

	got, err := repo.FindRunningByKey(mockCtx, connRepo.ID, 42, "target-sha")
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, runningReview.ID, got.ID)
	assert.Equal(t, constant.PRReviewStatusRunning, got.Status)
	assert.Equal(t, "target-sha", got.HeadSHA)

	_, err = repo.FindRunningByKey(mockCtx, connRepo.ID, 42, "nonexistent-sha")
	require.ErrorIs(t, err, gorm.ErrRecordNotFound)
}
