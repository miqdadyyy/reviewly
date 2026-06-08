package review

import (
	"context"

	pkgrepository "github.com/miqdadyyy/reviewly/internal/pkg/repository"
	reviewrpm "github.com/miqdadyyy/reviewly/internal/repository/review/models"
	gitsm "github.com/miqdadyyy/reviewly/internal/services/git/models"
)

type IReviewRepository interface {
	Create(ctx context.Context, review *reviewrpm.Review, opts ...pkgrepository.Options) error
	Update(ctx context.Context, review *reviewrpm.Review, opts ...pkgrepository.Options) error
	GetByID(ctx context.Context, id int64, opts ...pkgrepository.Options) (*reviewrpm.Review, error)
	FindByPayload(
		ctx context.Context,
		payload reviewrpm.FindByPayload,
		opts ...pkgrepository.Options,
	) ([]*reviewrpm.Review, error)
	CountByPayload(
		ctx context.Context,
		payload reviewrpm.FindByPayload,
		opts ...pkgrepository.Options,
	) (int64, error)
	FindRunningByPullRequest(
		ctx context.Context,
		repositoryID int64,
		ref gitsm.PullRequestRef,
		headSHA string,
		opts ...pkgrepository.Options,
	) (*reviewrpm.Review, error)
}

type IReviewResultItemRepository interface {
	Create(
		ctx context.Context,
		item *reviewrpm.ReviewResultItem,
		opts ...pkgrepository.Options,
	) error
	CreateBulk(
		ctx context.Context,
		items []*reviewrpm.ReviewResultItem,
		opts ...pkgrepository.Options,
	) error
	Update(
		ctx context.Context,
		item *reviewrpm.ReviewResultItem,
		opts ...pkgrepository.Options,
	) error
	FindByReviewID(
		ctx context.Context,
		reviewID int64,
		opts ...pkgrepository.Options,
	) ([]*reviewrpm.ReviewResultItem, error)
}
