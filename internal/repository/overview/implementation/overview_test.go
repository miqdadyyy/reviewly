package implementation

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/guregu/null.v4"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/miqdadyyy/reviewly/internal/constant"
	pkgrepository "github.com/miqdadyyy/reviewly/internal/pkg/repository"
	providerrpm "github.com/miqdadyyy/reviewly/internal/repository/provider/models"
	repositoryrpm "github.com/miqdadyyy/reviewly/internal/repository/repository/models"
	reviewrpm "github.com/miqdadyyy/reviewly/internal/repository/review/models"
)

var overviewRepoCtx = context.Background()

func newOverviewRepository(t *testing.T) (*OverviewRepository, *gorm.DB) {
	t.Helper()

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.Exec("PRAGMA foreign_keys = ON").Error)
	require.NoError(t, db.AutoMigrate(
		&providerrpm.Provider{},
		&repositoryrpm.Repository{},
		&reviewrpm.Review{},
		&reviewrpm.ReviewResultItem{},
	))

	return &OverviewRepository{BaseRepository: pkgrepository.NewBaseRepository(db, nil)}, db
}

func seedOverviewProvider(t *testing.T, db *gorm.DB) *providerrpm.Provider {
	t.Helper()
	provider := &providerrpm.Provider{
		Category:      constant.ProviderCategoryVCS,
		Type:          constant.ProviderTypeGitHub,
		Name:          "GitHub",
		EncryptionKey: "plain-test-key",
	}
	require.NoError(
		t,
		provider.SetMetadata(
			providerrpm.ProviderGithubMetadata{AuthMode: constant.ProviderAuthModeOAuth},
		),
	)
	provider.Metadata.EncryptedValue = string(provider.Metadata.Data)
	require.NoError(t, db.Create(provider).Error)
	return provider
}

func seedOverviewLLMProvider(t *testing.T, db *gorm.DB) *providerrpm.Provider {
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

func seedOverviewRepositoryRow(
	t *testing.T,
	db *gorm.DB,
	providerID int64,
	external string,
) *repositoryrpm.Repository {
	t.Helper()
	repo := &repositoryrpm.Repository{
		ProviderID: providerID,
		ExternalID: external,
		Name:       "reviewly",
		FullName:   "miqdadyyy/reviewly",
		Owner:      "miqdadyyy",
	}
	require.NoError(t, db.Create(repo).Error)
	return repo
}

func seedOverviewReview(
	t *testing.T,
	db *gorm.DB,
	repositoryID int64,
	llmProviderID int64,
	status string,
	createdAt time.Time,
	mutate func(*reviewrpm.Review),
) *reviewrpm.Review {
	t.Helper()
	review := &reviewrpm.Review{
		RepositoryID:        repositoryID,
		ReviewMethod:        constant.ReviewMethodDiffOnly,
		LLMProviderID:       llmProviderID,
		PullRequestRef:      json.RawMessage(`{}`),
		PullRequestMetadata: json.RawMessage(`{}`),
		GitCheckRef:         json.RawMessage(`{}`),
		Status:              status,
		Metadata:            json.RawMessage(`{}`),
		CreatedAt:           &createdAt,
	}
	if mutate != nil {
		mutate(review)
	}
	require.NoError(t, db.Create(review).Error)
	return review
}

func seedOverviewResultItem(
	t *testing.T,
	db *gorm.DB,
	reviewID int64,
	level constant.ReviewIssueLevel,
	createdAt time.Time,
) *reviewrpm.ReviewResultItem {
	t.Helper()
	item := &reviewrpm.ReviewResultItem{
		ReviewID:  reviewID,
		FilePath:  "internal/foo.go",
		Content:   "finding",
		Level:     level,
		Status:    constant.ReviewResultItemStatusPending,
		Metadata:  json.RawMessage(`{}`),
		CreatedAt: &createdAt,
	}
	require.NoError(t, db.Create(item).Error)
	return item
}

func TestNewOverviewRepository(t *testing.T) {
	baseRepository := &pkgrepository.BaseRepository{}

	got := NewOverviewRepository(baseRepository)

	repo, ok := got.(*OverviewRepository)
	require.True(t, ok)
	assert.Same(t, baseRepository, repo.BaseRepository)
}

func TestOverviewRepository_CountReviewsByStatuses(t *testing.T) {
	repo, db := newOverviewRepository(t)
	provider := seedOverviewProvider(t, db)
	llm := seedOverviewLLMProvider(t, db)
	gitRepo := seedOverviewRepositoryRow(t, db, provider.ID, "repo-1")
	now := time.Now()

	seedOverviewReview(t, db, gitRepo.ID, llm.ID, constant.ReviewStatusQueued, now, nil)
	seedOverviewReview(t, db, gitRepo.ID, llm.ID, constant.ReviewStatusAnalyzing, now, nil)
	seedOverviewReview(t, db, gitRepo.ID, llm.ID, constant.ReviewStatusSucceeded, now, nil)

	count, err := repo.CountReviewsByStatuses(overviewRepoCtx, constant.OverviewOpenReviewStatuses)

	require.NoError(t, err)
	assert.Equal(t, int64(2), count)
}

func TestOverviewRepository_AverageCompletedReviewSeconds(t *testing.T) {
	t.Run("[success-1] averages only succeeded reviews with completed_at", func(t *testing.T) {
		repo, db := newOverviewRepository(t)
		provider := seedOverviewProvider(t, db)
		llm := seedOverviewLLMProvider(t, db)
		gitRepo := seedOverviewRepositoryRow(t, db, provider.ID, "repo-1")
		base := time.Now().Add(-time.Hour)

		seedOverviewReview(
			t,
			db,
			gitRepo.ID,
			llm.ID,
			constant.ReviewStatusSucceeded,
			base,
			func(r *reviewrpm.Review) {
				r.CompletedAt = null.TimeFrom(base.Add(10 * time.Second))
			},
		)
		seedOverviewReview(
			t,
			db,
			gitRepo.ID,
			llm.ID,
			constant.ReviewStatusSucceeded,
			base,
			func(r *reviewrpm.Review) {
				r.CompletedAt = null.TimeFrom(base.Add(30 * time.Second))
			},
		)
		seedOverviewReview(
			t,
			db,
			gitRepo.ID,
			llm.ID,
			constant.ReviewStatusFailed,
			base,
			func(r *reviewrpm.Review) {
				r.CompletedAt = null.TimeFrom(base.Add(100 * time.Second))
			},
		)
		seedOverviewReview(t, db, gitRepo.ID, llm.ID, constant.ReviewStatusSucceeded, base, nil)

		avg, err := repo.AverageCompletedReviewSeconds(overviewRepoCtx)

		require.NoError(t, err)
		assert.InDelta(t, 20.0, avg, 0.001)
	})

	t.Run("[success-2] zero when nothing completed", func(t *testing.T) {
		repo, db := newOverviewRepository(t)
		provider := seedOverviewProvider(t, db)
		llm := seedOverviewLLMProvider(t, db)
		gitRepo := seedOverviewRepositoryRow(t, db, provider.ID, "repo-1")
		seedOverviewReview(t, db, gitRepo.ID, llm.ID, constant.ReviewStatusQueued, time.Now(), nil)

		avg, err := repo.AverageCompletedReviewSeconds(overviewRepoCtx)

		require.NoError(t, err)
		assert.Zero(t, avg)
	})
}

func TestOverviewRepository_CountIssuesSince(t *testing.T) {
	repo, db := newOverviewRepository(t)
	provider := seedOverviewProvider(t, db)
	llm := seedOverviewLLMProvider(t, db)
	gitRepo := seedOverviewRepositoryRow(t, db, provider.ID, "repo-1")
	review := seedOverviewReview(
		t,
		db,
		gitRepo.ID,
		llm.ID,
		constant.ReviewStatusSucceeded,
		time.Now(),
		nil,
	)

	now := time.Now()
	seedOverviewResultItem(t, db, review.ID, constant.ReviewIssueLevelHigh, now.Add(-1*time.Hour))
	seedOverviewResultItem(t, db, review.ID, constant.ReviewIssueLevelLow, now.Add(-1*time.Hour))
	seedOverviewResultItem(
		t,
		db,
		review.ID,
		constant.ReviewIssueLevelCritical,
		now.Add(-72*time.Hour),
	)

	count, err := repo.CountIssuesSince(overviewRepoCtx, now.Add(-24*time.Hour))

	require.NoError(t, err)
	assert.Equal(t, int64(2), count)
}

func TestOverviewRepository_SumReviewTokensSince(t *testing.T) {
	t.Run("[success-1] sums tokens within window", func(t *testing.T) {
		repo, db := newOverviewRepository(t)
		provider := seedOverviewProvider(t, db)
		llm := seedOverviewLLMProvider(t, db)
		gitRepo := seedOverviewRepositoryRow(t, db, provider.ID, "repo-1")
		now := time.Now()

		seedOverviewReview(
			t,
			db,
			gitRepo.ID,
			llm.ID,
			constant.ReviewStatusSucceeded,
			now.Add(-1*time.Hour),
			func(r *reviewrpm.Review) {
				r.LLMTotalTokens = 100
			},
		)
		seedOverviewReview(
			t,
			db,
			gitRepo.ID,
			llm.ID,
			constant.ReviewStatusSucceeded,
			now.Add(-2*time.Hour),
			func(r *reviewrpm.Review) {
				r.LLMTotalTokens = 250
			},
		)
		seedOverviewReview(
			t,
			db,
			gitRepo.ID,
			llm.ID,
			constant.ReviewStatusSucceeded,
			now.Add(-72*time.Hour),
			func(r *reviewrpm.Review) {
				r.LLMTotalTokens = 9999
			},
		)

		total, err := repo.SumReviewTokensSince(overviewRepoCtx, now.Add(-24*time.Hour))

		require.NoError(t, err)
		assert.Equal(t, int64(350), total)
	})

	t.Run("[success-2] zero when no rows in window", func(t *testing.T) {
		repo, db := newOverviewRepository(t)
		provider := seedOverviewProvider(t, db)
		llm := seedOverviewLLMProvider(t, db)
		gitRepo := seedOverviewRepositoryRow(t, db, provider.ID, "repo-1")
		seedOverviewReview(
			t,
			db,
			gitRepo.ID,
			llm.ID,
			constant.ReviewStatusSucceeded,
			time.Now().Add(-72*time.Hour),
			func(r *reviewrpm.Review) {
				r.LLMTotalTokens = 500
			},
		)

		total, err := repo.SumReviewTokensSince(overviewRepoCtx, time.Now().Add(-1*time.Hour))

		require.NoError(t, err)
		assert.Zero(t, total)
	})
}

func TestOverviewRepository_CountIssuesByLevel(t *testing.T) {
	repo, db := newOverviewRepository(t)
	provider := seedOverviewProvider(t, db)
	llm := seedOverviewLLMProvider(t, db)
	gitRepo := seedOverviewRepositoryRow(t, db, provider.ID, "repo-1")
	review := seedOverviewReview(
		t,
		db,
		gitRepo.ID,
		llm.ID,
		constant.ReviewStatusSucceeded,
		time.Now(),
		nil,
	)
	now := time.Now()

	seedOverviewResultItem(t, db, review.ID, constant.ReviewIssueLevelHigh, now)
	seedOverviewResultItem(t, db, review.ID, constant.ReviewIssueLevelHigh, now)
	seedOverviewResultItem(t, db, review.ID, constant.ReviewIssueLevelLow, now)

	counts, err := repo.CountIssuesByLevel(overviewRepoCtx)

	require.NoError(t, err)
	byLevel := make(map[constant.ReviewIssueLevel]int64)
	for _, c := range counts {
		byLevel[c.Level] = c.Count
	}
	assert.Equal(t, int64(2), byLevel[constant.ReviewIssueLevelHigh])
	assert.Equal(t, int64(1), byLevel[constant.ReviewIssueLevelLow])
}

func TestOverviewRepository_CountReviewsPerDaySince(t *testing.T) {
	repo, db := newOverviewRepository(t)
	provider := seedOverviewProvider(t, db)
	llm := seedOverviewLLMProvider(t, db)
	gitRepo := seedOverviewRepositoryRow(t, db, provider.ID, "repo-1")
	now := time.Now()
	day1 := time.Date(2026, 1, 10, 9, 0, 0, 0, time.UTC)
	day2 := time.Date(2026, 1, 11, 9, 0, 0, 0, time.UTC)

	seedOverviewReview(t, db, gitRepo.ID, llm.ID, constant.ReviewStatusSucceeded, day1, nil)
	seedOverviewReview(
		t,
		db,
		gitRepo.ID,
		llm.ID,
		constant.ReviewStatusSucceeded,
		day1.Add(time.Hour),
		nil,
	)
	seedOverviewReview(t, db, gitRepo.ID, llm.ID, constant.ReviewStatusSucceeded, day2, nil)
	seedOverviewReview(
		t,
		db,
		gitRepo.ID,
		llm.ID,
		constant.ReviewStatusSucceeded,
		now.Add(-90*24*time.Hour),
		nil,
	)

	counts, err := repo.CountReviewsPerDaySince(
		overviewRepoCtx,
		time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC),
	)

	require.NoError(t, err)
	perDay := make(map[string]int64)
	for _, c := range counts {
		perDay[c.Day] = c.Count
	}
	assert.Equal(t, int64(2), perDay[day1.Format("2006-01-02")])
	assert.Equal(t, int64(1), perDay[day2.Format("2006-01-02")])
}

func TestOverviewRepository_ReviewStatsByRepository(t *testing.T) {
	repo, db := newOverviewRepository(t)
	provider := seedOverviewProvider(t, db)
	llm := seedOverviewLLMProvider(t, db)
	repoA := seedOverviewRepositoryRow(t, db, provider.ID, "repo-a")
	repoB := seedOverviewRepositoryRow(t, db, provider.ID, "repo-b")
	now := time.Now()

	reviewA1 := seedOverviewReview(
		t,
		db,
		repoA.ID,
		llm.ID,
		constant.ReviewStatusSucceeded,
		now,
		nil,
	)
	reviewA2 := seedOverviewReview(
		t,
		db,
		repoA.ID,
		llm.ID,
		constant.ReviewStatusSucceeded,
		now,
		nil,
	)
	reviewB1 := seedOverviewReview(
		t,
		db,
		repoB.ID,
		llm.ID,
		constant.ReviewStatusSucceeded,
		now,
		nil,
	)

	seedOverviewResultItem(t, db, reviewA1.ID, constant.ReviewIssueLevelHigh, now)
	seedOverviewResultItem(t, db, reviewA1.ID, constant.ReviewIssueLevelLow, now)
	seedOverviewResultItem(t, db, reviewA2.ID, constant.ReviewIssueLevelMedium, now)
	_ = reviewB1

	stats, err := repo.ReviewStatsByRepository(overviewRepoCtx)

	require.NoError(t, err)
	byRepo := make(map[int64]overviewStat)
	for _, s := range stats {
		byRepo[s.RepositoryID] = overviewStat{reviewCount: s.ReviewCount, issueCount: s.IssueCount}
	}
	assert.Equal(t, int64(2), byRepo[repoA.ID].reviewCount)
	assert.Equal(t, int64(3), byRepo[repoA.ID].issueCount)
	assert.Equal(t, int64(1), byRepo[repoB.ID].reviewCount)
	assert.Equal(t, int64(0), byRepo[repoB.ID].issueCount)
}

type overviewStat struct {
	reviewCount int64
	issueCount  int64
}
