package implementation

import (
	"context"
	"time"

	"github.com/miqdadyyy/reviewly/internal/constant"
	pkgrepository "github.com/miqdadyyy/reviewly/internal/pkg/repository"
	overviewrp "github.com/miqdadyyy/reviewly/internal/repository/overview"
	overviewrpm "github.com/miqdadyyy/reviewly/internal/repository/overview/models"
	reviewrpm "github.com/miqdadyyy/reviewly/internal/repository/review/models"
)

type OverviewRepository struct {
	*pkgrepository.BaseRepository
}

func NewOverviewRepository(
	baseRepository *pkgrepository.BaseRepository,
) overviewrp.IOverviewRepository {
	return &OverviewRepository{
		BaseRepository: baseRepository,
	}
}

func (r *OverviewRepository) CountReviewsByStatuses(
	ctx context.Context,
	statuses []string,
	opts ...pkgrepository.Options,
) (int64, error) {
	db := r.GetDatabaseInstance(opts...)
	var count int64
	if err := db.WithContext(ctx).
		Model(&reviewrpm.Review{}).
		Where("status IN ?", statuses).
		Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

func (r *OverviewRepository) AverageCompletedReviewSeconds(
	ctx context.Context,
	opts ...pkgrepository.Options,
) (float64, error) {
	db := r.GetDatabaseInstance(opts...)
	var reviews []reviewrpm.Review
	if err := db.WithContext(ctx).
		Model(&reviewrpm.Review{}).
		Select("created_at", "completed_at").
		Where("status = ? AND completed_at IS NOT NULL", constant.ReviewStatusSucceeded).
		Find(&reviews).Error; err != nil {
		return 0, err
	}

	var total float64
	var counted int
	for _, review := range reviews {
		if review.CreatedAt == nil || !review.CompletedAt.Valid {
			continue
		}
		seconds := review.CompletedAt.Time.Sub(*review.CreatedAt).Seconds()
		if seconds < 0 {
			continue
		}
		total += seconds
		counted++
	}
	if counted == 0 {
		return 0, nil
	}
	return total / float64(counted), nil
}

func (r *OverviewRepository) CountIssuesSince(
	ctx context.Context,
	since time.Time,
	opts ...pkgrepository.Options,
) (int64, error) {
	db := r.GetDatabaseInstance(opts...)
	var count int64
	if err := db.WithContext(ctx).
		Model(&reviewrpm.ReviewResultItem{}).
		Where("created_at >= ?", since).
		Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

func (r *OverviewRepository) SumReviewTokensSince(
	ctx context.Context,
	since time.Time,
	opts ...pkgrepository.Options,
) (int64, error) {
	db := r.GetDatabaseInstance(opts...)
	var total *int64
	if err := db.WithContext(ctx).
		Model(&reviewrpm.Review{}).
		Where("created_at >= ?", since).
		Select("SUM(llm_total_tokens)").
		Scan(&total).Error; err != nil {
		return 0, err
	}
	if total == nil {
		return 0, nil
	}
	return *total, nil
}

func (r *OverviewRepository) CountIssuesByLevel(
	ctx context.Context,
	opts ...pkgrepository.Options,
) ([]overviewrpm.SeverityCount, error) {
	db := r.GetDatabaseInstance(opts...)
	var counts []overviewrpm.SeverityCount
	if err := db.WithContext(ctx).
		Model(&reviewrpm.ReviewResultItem{}).
		Select("level", "COUNT(*) AS count").
		Group("level").
		Scan(&counts).Error; err != nil {
		return nil, err
	}
	return counts, nil
}

func (r *OverviewRepository) CountReviewsPerDaySince(
	ctx context.Context,
	since time.Time,
	opts ...pkgrepository.Options,
) ([]overviewrpm.DailyReviewCount, error) {
	db := r.GetDatabaseInstance(opts...)
	var createdAts []time.Time
	if err := db.WithContext(ctx).
		Model(&reviewrpm.Review{}).
		Where("created_at >= ?", since).
		Order("created_at ASC").
		Pluck("created_at", &createdAts).Error; err != nil {
		return nil, err
	}

	perDay := make(map[string]int64)
	for _, createdAt := range createdAts {
		perDay[createdAt.Format("2006-01-02")]++
	}

	counts := make([]overviewrpm.DailyReviewCount, 0, len(perDay))
	for day, count := range perDay {
		counts = append(counts, overviewrpm.DailyReviewCount{Day: day, Count: count})
	}
	return counts, nil
}

func (r *OverviewRepository) ReviewStatsByRepository(
	ctx context.Context,
	opts ...pkgrepository.Options,
) ([]overviewrpm.RepositoryReviewStat, error) {
	db := r.GetDatabaseInstance(opts...)
	var stats []overviewrpm.RepositoryReviewStat
	if err := db.WithContext(ctx).
		Model(&reviewrpm.Review{}).
		Select(
			"reviews.repository_id AS repository_id",
			"COUNT(DISTINCT reviews.id) AS review_count",
			"COUNT(review_result_items.id) AS issue_count",
			"MAX(reviews.created_at) AS last_reviewed",
		).
		Joins("LEFT JOIN review_result_items ON review_result_items.review_id = reviews.id").
		Group("reviews.repository_id").
		Scan(&stats).Error; err != nil {
		return nil, err
	}
	return stats, nil
}
