package overview

import (
	"context"
	"time"

	pkgrepository "github.com/miqdadyyy/reviewly/internal/pkg/repository"
	overviewrpm "github.com/miqdadyyy/reviewly/internal/repository/overview/models"
)

type IOverviewRepository interface {
	CountReviewsByStatuses(
		ctx context.Context,
		statuses []string,
		opts ...pkgrepository.Options,
	) (int64, error)
	AverageCompletedReviewSeconds(
		ctx context.Context,
		opts ...pkgrepository.Options,
	) (float64, error)
	CountIssuesSince(
		ctx context.Context,
		since time.Time,
		opts ...pkgrepository.Options,
	) (int64, error)
	SumReviewTokensSince(
		ctx context.Context,
		since time.Time,
		opts ...pkgrepository.Options,
	) (int64, error)
	CountIssuesByLevel(
		ctx context.Context,
		opts ...pkgrepository.Options,
	) ([]overviewrpm.SeverityCount, error)
	CountReviewsPerDaySince(
		ctx context.Context,
		since time.Time,
		opts ...pkgrepository.Options,
	) ([]overviewrpm.DailyReviewCount, error)
	ReviewStatsByRepository(
		ctx context.Context,
		opts ...pkgrepository.Options,
	) ([]overviewrpm.RepositoryReviewStat, error)
}
