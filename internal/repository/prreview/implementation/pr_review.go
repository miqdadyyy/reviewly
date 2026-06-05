package implementation

import (
	"context"
	"time"

	"github.com/miqdadyyy/reviewly/internal/constant"
	pkgrepository "github.com/miqdadyyy/reviewly/internal/pkg/repository"
	prreviewrp "github.com/miqdadyyy/reviewly/internal/repository/prreview"
	prreviewrpm "github.com/miqdadyyy/reviewly/internal/repository/prreview/models"
	"gorm.io/gorm"
)

type PRReviewRepository struct {
	*pkgrepository.BaseRepository
}

func NewPRReviewRepository(
	baseRepository *pkgrepository.BaseRepository,
) prreviewrp.IPRReviewRepository {
	return &PRReviewRepository{
		BaseRepository: baseRepository,
	}
}

func (r *PRReviewRepository) CreateReview(
	ctx context.Context,
	review *prreviewrpm.PRReview,
	opts ...pkgrepository.Options,
) error {
	db := r.GetDatabaseInstance(opts...)
	return db.WithContext(ctx).Create(review).Error
}

func (r *PRReviewRepository) UpdateReview(
	ctx context.Context,
	review *prreviewrpm.PRReview,
	opts ...pkgrepository.Options,
) error {
	db := r.GetDatabaseInstance(opts...)
	return db.WithContext(ctx).Save(review).Error
}

func (r *PRReviewRepository) GetReview(
	ctx context.Context,
	id int64,
	opts ...pkgrepository.Options,
) (*prreviewrpm.PRReview, error) {
	db := r.GetDatabaseInstance(opts...)
	var result prreviewrpm.PRReview
	if err := db.WithContext(ctx).
		Preload("Repository").
		Preload("Connector").
		Preload("ParentReview").
		First(&result, id).Error; err != nil {
		return nil, err
	}
	return &result, nil
}

func (r *PRReviewRepository) FindLatestForPR(
	ctx context.Context,
	repositoryID, prNumber int64,
	opts ...pkgrepository.Options,
) (*prreviewrpm.PRReview, error) {
	db := r.GetDatabaseInstance(opts...)
	var result prreviewrpm.PRReview
	if err := db.WithContext(ctx).
		Preload("Repository").
		Preload("Connector").
		Where("repository_id = ? AND pr_number = ?", repositoryID, prNumber).
		Order("created_at DESC").
		First(&result).Error; err != nil {
		return nil, err
	}
	return &result, nil
}

func (r *PRReviewRepository) FindRunningByKey(
	ctx context.Context,
	repositoryID, prNumber int64,
	headSHA string,
	opts ...pkgrepository.Options,
) (*prreviewrpm.PRReview, error) {
	db := r.GetDatabaseInstance(opts...)
	var result prreviewrpm.PRReview
	if err := db.WithContext(ctx).
		Preload("Repository").
		Preload("Connector").
		Where("repository_id = ? AND pr_number = ? AND head_sha = ? AND status = ?",
			repositoryID, prNumber, headSHA, constant.PRReviewStatusRunning).
		First(&result).Error; err != nil {
		return nil, err
	}
	return &result, nil
}

func (r *PRReviewRepository) FindByRetryToken(
	ctx context.Context,
	token string,
	opts ...pkgrepository.Options,
) (*prreviewrpm.PRReview, error) {
	db := r.GetDatabaseInstance(opts...)
	var result prreviewrpm.PRReview
	if err := db.WithContext(ctx).
		Where("retry_token = ? AND retry_token_used_at IS NULL", token).
		First(&result).Error; err != nil {
		return nil, err
	}
	return &result, nil
}

func (r *PRReviewRepository) MarkRetryConsumed(
	ctx context.Context,
	id int64,
	opts ...pkgrepository.Options,
) error {
	db := r.GetDatabaseInstance(opts...)
	result := db.WithContext(ctx).
		Model(&prreviewrpm.PRReview{}).
		Where("id = ? AND retry_token_used_at IS NULL", id).
		Updates(map[string]any{"retry_token_used_at": time.Now(), "retry_token": gorm.Expr("NULL")})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *PRReviewRepository) CreateComment(
	ctx context.Context,
	comment *prreviewrpm.PRReviewComment,
	opts ...pkgrepository.Options,
) error {
	db := r.GetDatabaseInstance(opts...)
	return db.WithContext(ctx).Create(comment).Error
}

func (r *PRReviewRepository) UpdateCommentStatus(
	ctx context.Context,
	id int64,
	status string,
	opts ...pkgrepository.Options,
) error {
	db := r.GetDatabaseInstance(opts...)
	updates := map[string]any{"status": status}
	if status == constant.PRReviewCommentStatusResolved {
		now := time.Now()
		updates["resolved_at"] = now
	}
	result := db.WithContext(ctx).
		Model(&prreviewrpm.PRReviewComment{}).
		Where("id = ?", id).
		Updates(updates)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

func (r *PRReviewRepository) ListActiveCommentsByReview(
	ctx context.Context,
	reviewID int64,
	opts ...pkgrepository.Options,
) ([]*prreviewrpm.PRReviewComment, error) {
	db := r.GetDatabaseInstance(opts...)
	var results []*prreviewrpm.PRReviewComment
	if err := db.WithContext(ctx).
		Where("pr_review_id = ? AND status = ?", reviewID, constant.PRReviewCommentStatusActive).
		Find(&results).Error; err != nil {
		return nil, err
	}
	return results, nil
}

func (r *PRReviewRepository) ListActiveCommentsByPR(
	ctx context.Context,
	repositoryID, prNumber int64,
	opts ...pkgrepository.Options,
) ([]*prreviewrpm.PRReviewComment, error) {
	db := r.GetDatabaseInstance(opts...)
	var results []*prreviewrpm.PRReviewComment
	if err := db.WithContext(ctx).
		Joins("JOIN pr_reviews ON pr_reviews.id = pr_review_comments.pr_review_id").
		Where("pr_reviews.repository_id = ? AND pr_reviews.pr_number = ? AND pr_review_comments.status = ?",
			repositoryID, prNumber, constant.PRReviewCommentStatusActive).
		Find(&results).Error; err != nil {
		return nil, err
	}
	return results, nil
}

func (r *PRReviewRepository) FindStaleRunning(
	ctx context.Context,
	olderThan time.Time,
	opts ...pkgrepository.Options,
) ([]*prreviewrpm.PRReview, error) {
	db := r.GetDatabaseInstance(opts...)
	var results []*prreviewrpm.PRReview
	if err := db.WithContext(ctx).
		Where("status = ? AND created_at < ?", constant.PRReviewStatusRunning, olderThan).
		Order("id ASC").
		Find(&results).Error; err != nil {
		return nil, err
	}
	return results, nil
}
