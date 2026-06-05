package prreview

import (
	"context"
	"time"

	pkgrepository "github.com/miqdadyyy/reviewly/internal/pkg/repository"
	prreviewrpm "github.com/miqdadyyy/reviewly/internal/repository/prreview/models"
)

type IPRReviewRepository interface {
	CreateReview(
		ctx context.Context,
		review *prreviewrpm.PRReview,
		opts ...pkgrepository.Options,
	) error
	UpdateReview(
		ctx context.Context,
		review *prreviewrpm.PRReview,
		opts ...pkgrepository.Options,
	) error
	GetReview(
		ctx context.Context,
		id int64,
		opts ...pkgrepository.Options,
	) (*prreviewrpm.PRReview, error)
	FindLatestForPR(
		ctx context.Context,
		repositoryID, prNumber int64,
		opts ...pkgrepository.Options,
	) (*prreviewrpm.PRReview, error)
	FindRunningByKey(
		ctx context.Context,
		repositoryID, prNumber int64,
		headSHA string,
		opts ...pkgrepository.Options,
	) (*prreviewrpm.PRReview, error)
	FindByRetryToken(
		ctx context.Context,
		token string,
		opts ...pkgrepository.Options,
	) (*prreviewrpm.PRReview, error)
	MarkRetryConsumed(ctx context.Context, id int64, opts ...pkgrepository.Options) error
	CreateComment(
		ctx context.Context,
		comment *prreviewrpm.PRReviewComment,
		opts ...pkgrepository.Options,
	) error
	UpdateCommentStatus(
		ctx context.Context,
		id int64,
		status string,
		opts ...pkgrepository.Options,
	) error
	ListActiveCommentsByReview(
		ctx context.Context,
		reviewID int64,
		opts ...pkgrepository.Options,
	) ([]*prreviewrpm.PRReviewComment, error)
	ListActiveCommentsByPR(
		ctx context.Context,
		repositoryID, prNumber int64,
		opts ...pkgrepository.Options,
	) ([]*prreviewrpm.PRReviewComment, error)
	FindStaleRunning(
		ctx context.Context,
		olderThan time.Time,
		opts ...pkgrepository.Options,
	) ([]*prreviewrpm.PRReview, error)
}
