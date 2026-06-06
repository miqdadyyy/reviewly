package implementation

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/guregu/null.v4"
	"gorm.io/gorm"

	"github.com/miqdadyyy/reviewly/internal/constant"
	pkgrepository "github.com/miqdadyyy/reviewly/internal/pkg/repository"
	prreviewrpm "github.com/miqdadyyy/reviewly/internal/repository/prreview/models"
)

func seedPRReviewWithNumber(
	t *testing.T,
	db *gorm.DB,
	repositoryID, connectorID, prNumber int64,
	status, headSHA string,
) *prreviewrpm.PRReview {
	t.Helper()
	review := &prreviewrpm.PRReview{
		RepositoryID: repositoryID,
		PRNumber:     prNumber,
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

func seedComment(
	t *testing.T,
	db *gorm.DB,
	reviewID int64,
	providerCommentID, status string,
) *prreviewrpm.PRReviewComment {
	t.Helper()
	comment := &prreviewrpm.PRReviewComment{
		PRReviewID:        reviewID,
		Kind:              constant.PRReviewCommentKindInline,
		ProviderCommentID: null.StringFrom(providerCommentID),
		Body:              "comment " + providerCommentID,
		Status:            status,
	}
	require.NoError(t, db.Create(comment).Error)
	return comment
}

func TestNewPRReviewRepository(t *testing.T) {
	base := &pkgrepository.BaseRepository{}

	got := NewPRReviewRepository(base)

	repo, ok := got.(*PRReviewRepository)
	require.True(t, ok)
	assert.Same(t, base, repo.BaseRepository)
}

func TestPRReviewRepository_CreateReview(t *testing.T) {
	tests := []struct {
		name    string
		seed    func(*PRReviewRepository, *gorm.DB) *prreviewrpm.PRReview
		wantErr bool
	}{
		{
			name: "[success-1] creates review",
			seed: func(repo *PRReviewRepository, db *gorm.DB) *prreviewrpm.PRReview {
				provider := seedProvider(t, db)
				connRepo := seedRepository(t, db, provider.ID)
				return &prreviewrpm.PRReview{
					RepositoryID: connRepo.ID,
					PRNumber:     1,
					HeadSHA:      "sha",
					ProviderType: constant.ProviderTypeGitHub,
					ConnectorID:  provider.ID,
					Model:        "gpt-4",
					SystemPrompt: "sys",
					UserPrompt:   "usr",
					Status:       constant.PRReviewStatusRunning,
				}
			},
		},
		{
			name: "[failed-1] missing foreign keys violates constraint",
			seed: func(repo *PRReviewRepository, db *gorm.DB) *prreviewrpm.PRReview {
				return &prreviewrpm.PRReview{
					RepositoryID: 999,
					PRNumber:     1,
					HeadSHA:      "sha",
					ProviderType: constant.ProviderTypeGitHub,
					ConnectorID:  999,
					Model:        "gpt-4",
					SystemPrompt: "sys",
					UserPrompt:   "usr",
					Status:       constant.PRReviewStatusRunning,
				}
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo, db := newPRReviewRepository(t)
			review := tt.seed(repo, db)

			err := repo.CreateReview(mockCtx, review)

			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.NotZero(t, review.ID)
		})
	}
}

func TestPRReviewRepository_UpdateReview(t *testing.T) {
	repo, db := newPRReviewRepository(t)
	provider := seedProvider(t, db)
	connRepo := seedRepository(t, db, provider.ID)
	review := seedPRReview(t, db, connRepo.ID, provider.ID, constant.PRReviewStatusRunning, "sha")

	review.Status = constant.PRReviewStatusSucceeded
	review.TotalTokens = 1234

	err := repo.UpdateReview(mockCtx, review)
	require.NoError(t, err)

	got, err := repo.GetReview(mockCtx, review.ID)
	require.NoError(t, err)
	assert.Equal(t, constant.PRReviewStatusSucceeded, got.Status)
	assert.Equal(t, 1234, got.TotalTokens)
}

func TestPRReviewRepository_GetReview(t *testing.T) {
	tests := []struct {
		name    string
		find    func(*PRReviewRepository, *gorm.DB) int64
		wantErr bool
	}{
		{
			name: "[success-1] loads review with associations",
			find: func(repo *PRReviewRepository, db *gorm.DB) int64 {
				provider := seedProvider(t, db)
				connRepo := seedRepository(t, db, provider.ID)
				review := seedPRReview(
					t, db, connRepo.ID, provider.ID, constant.PRReviewStatusRunning, "sha",
				)
				return review.ID
			},
		},
		{
			name:    "[failed-1] not found",
			find:    func(*PRReviewRepository, *gorm.DB) int64 { return 9999 },
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo, db := newPRReviewRepository(t)
			id := tt.find(repo, db)

			got, err := repo.GetReview(mockCtx, id)

			if tt.wantErr {
				require.Error(t, err)
				assert.Nil(t, got)
				return
			}
			require.NoError(t, err)
			require.NotNil(t, got)
			assert.Equal(t, id, got.ID)
			require.NotNil(t, got.Repository)
			require.NotNil(t, got.Connector)
		})
	}
}

func TestPRReviewRepository_FindLatestForPR(t *testing.T) {
	repo, db := newPRReviewRepository(t)
	provider := seedProvider(t, db)
	connRepo := seedRepository(t, db, provider.ID)

	_ = seedPRReviewWithNumber(
		t, db, connRepo.ID, provider.ID, 7, constant.PRReviewStatusFailed, "old-sha",
	)
	latest := seedPRReviewWithNumber(
		t, db, connRepo.ID, provider.ID, 7, constant.PRReviewStatusSucceeded, "new-sha",
	)
	_ = seedPRReviewWithNumber(
		t, db, connRepo.ID, provider.ID, 8, constant.PRReviewStatusRunning, "other-pr",
	)

	t.Run("[success-1] returns most recent review for pr", func(t *testing.T) {
		got, err := repo.FindLatestForPR(mockCtx, connRepo.ID, 7)
		require.NoError(t, err)
		require.NotNil(t, got)
		assert.Equal(t, latest.ID, got.ID)
		assert.Equal(t, "new-sha", got.HeadSHA)
	})

	t.Run("[failed-1] no review for pr", func(t *testing.T) {
		got, err := repo.FindLatestForPR(mockCtx, connRepo.ID, 999)
		require.ErrorIs(t, err, gorm.ErrRecordNotFound)
		assert.Nil(t, got)
	})
}

func TestPRReviewRepository_FindByRetryToken(t *testing.T) {
	repo, db := newPRReviewRepository(t)
	provider := seedProvider(t, db)
	connRepo := seedRepository(t, db, provider.ID)
	review := seedPRReview(t, db, connRepo.ID, provider.ID, constant.PRReviewStatusFailed, "sha")
	require.NoError(t, db.Model(review).Update("retry_token", "tok-123").Error)

	t.Run("[success-1] finds unused token", func(t *testing.T) {
		got, err := repo.FindByRetryToken(mockCtx, "tok-123")
		require.NoError(t, err)
		require.NotNil(t, got)
		assert.Equal(t, review.ID, got.ID)
	})

	t.Run("[failed-1] missing token", func(t *testing.T) {
		got, err := repo.FindByRetryToken(mockCtx, "missing")
		require.ErrorIs(t, err, gorm.ErrRecordNotFound)
		assert.Nil(t, got)
	})

	t.Run("[failed-2] consumed token not returned", func(t *testing.T) {
		require.NoError(t, repo.MarkRetryConsumed(mockCtx, review.ID))
		got, err := repo.FindByRetryToken(mockCtx, "tok-123")
		require.ErrorIs(t, err, gorm.ErrRecordNotFound)
		assert.Nil(t, got)
	})
}

func TestPRReviewRepository_CreateComment(t *testing.T) {
	repo, db := newPRReviewRepository(t)
	provider := seedProvider(t, db)
	connRepo := seedRepository(t, db, provider.ID)
	review := seedPRReview(t, db, connRepo.ID, provider.ID, constant.PRReviewStatusRunning, "sha")

	comment := &prreviewrpm.PRReviewComment{
		PRReviewID:        review.ID,
		Kind:              constant.PRReviewCommentKindInline,
		ProviderCommentID: null.StringFrom("prov-x"),
		Body:              "needs fix",
		Status:            constant.PRReviewCommentStatusActive,
	}

	err := repo.CreateComment(mockCtx, comment)
	require.NoError(t, err)
	assert.NotZero(t, comment.ID)
}

func TestPRReviewRepository_UpdateCommentStatus(t *testing.T) {
	tests := []struct {
		name       string
		status     string
		wantErr    error
		wantResolv bool
	}{
		{
			name:       "[success-1] resolve sets resolved_at",
			status:     constant.PRReviewCommentStatusResolved,
			wantResolv: true,
		},
		{
			name:   "[success-2] set to active leaves resolved_at unset",
			status: constant.PRReviewCommentStatusActive,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo, db := newPRReviewRepository(t)
			provider := seedProvider(t, db)
			connRepo := seedRepository(t, db, provider.ID)
			review := seedPRReview(
				t, db, connRepo.ID, provider.ID, constant.PRReviewStatusRunning, "sha",
			)
			comment := seedComment(t, db, review.ID, "prov-1", constant.PRReviewCommentStatusActive)

			err := repo.UpdateCommentStatus(mockCtx, comment.ID, tt.status)
			require.NoError(t, err)

			var got prreviewrpm.PRReviewComment
			require.NoError(t, db.First(&got, comment.ID).Error)
			assert.Equal(t, tt.status, got.Status)
			assert.Equal(t, tt.wantResolv, got.ResolvedAt.Valid)
		})
	}

	t.Run("[failed-1] missing comment returns not found", func(t *testing.T) {
		repo, _ := newPRReviewRepository(t)
		err := repo.UpdateCommentStatus(mockCtx, 9999, constant.PRReviewCommentStatusResolved)
		require.ErrorIs(t, err, gorm.ErrRecordNotFound)
	})
}

func TestPRReviewRepository_ListActiveCommentsByReview(t *testing.T) {
	repo, db := newPRReviewRepository(t)
	provider := seedProvider(t, db)
	connRepo := seedRepository(t, db, provider.ID)
	review := seedPRReview(t, db, connRepo.ID, provider.ID, constant.PRReviewStatusRunning, "sha")
	other := seedPRReviewWithNumber(
		t, db, connRepo.ID, provider.ID, 99, constant.PRReviewStatusRunning, "sha-other",
	)

	seedComment(t, db, review.ID, "active-1", constant.PRReviewCommentStatusActive)
	seedComment(t, db, review.ID, "resolved-1", constant.PRReviewCommentStatusResolved)
	seedComment(t, db, other.ID, "active-other", constant.PRReviewCommentStatusActive)

	results, err := repo.ListActiveCommentsByReview(mockCtx, review.ID)
	require.NoError(t, err)
	require.Len(t, results, 1)
	assert.Equal(t, constant.PRReviewCommentStatusActive, results[0].Status)
	assert.Equal(t, "active-1", results[0].ProviderCommentID.String)
}

func TestPRReviewRepository_FindStaleRunning(t *testing.T) {
	repo, db := newPRReviewRepository(t)
	provider := seedProvider(t, db)
	connRepo := seedRepository(t, db, provider.ID)

	stale := seedPRReview(t, db, connRepo.ID, provider.ID, constant.PRReviewStatusRunning, "stale")
	fresh := seedPRReviewWithNumber(
		t, db, connRepo.ID, provider.ID, 2, constant.PRReviewStatusRunning, "fresh",
	)
	done := seedPRReviewWithNumber(
		t, db, connRepo.ID, provider.ID, 3, constant.PRReviewStatusSucceeded, "done",
	)

	oldTime := time.Now().Add(-2 * time.Hour)
	require.NoError(t, db.Model(stale).Update("created_at", oldTime).Error)
	require.NoError(t, db.Model(done).Update("created_at", oldTime).Error)
	_ = fresh

	results, err := repo.FindStaleRunning(mockCtx, time.Now().Add(-1*time.Hour))
	require.NoError(t, err)
	require.Len(t, results, 1)
	assert.Equal(t, stale.ID, results[0].ID)
	assert.Equal(t, constant.PRReviewStatusRunning, results[0].Status)
}
