package implementation

import (
	"context"
	"encoding/json"

	"github.com/miqdadyyy/reviewly/internal/constant"
	pkgrepository "github.com/miqdadyyy/reviewly/internal/pkg/repository"
	reviewrp "github.com/miqdadyyy/reviewly/internal/repository/review"
	reviewrpm "github.com/miqdadyyy/reviewly/internal/repository/review/models"
	gitsm "github.com/miqdadyyy/reviewly/internal/services/git/models"
	"gorm.io/gorm"
)

type ReviewRepository struct {
	*pkgrepository.BaseRepository
}

type ReviewResultItemRepository struct {
	*pkgrepository.BaseRepository
}

func NewReviewRepository(baseRepository *pkgrepository.BaseRepository) reviewrp.IReviewRepository {
	return &ReviewRepository{BaseRepository: baseRepository}
}

func NewReviewResultItemRepository(
	baseRepository *pkgrepository.BaseRepository,
) reviewrp.IReviewResultItemRepository {
	return &ReviewResultItemRepository{BaseRepository: baseRepository}
}

func (r *ReviewRepository) Create(
	ctx context.Context,
	review *reviewrpm.Review,
	opts ...pkgrepository.Options,
) error {
	if len(review.PullRequestMetadata) == 0 {
		review.PullRequestMetadata = []byte("{}")
	}
	if len(review.GitCheckRef) == 0 {
		review.GitCheckRef = []byte("{}")
	}
	if len(review.Metadata) == 0 {
		review.Metadata = []byte("{}")
	}
	db := r.GetDatabaseInstance(opts...)
	return db.WithContext(ctx).Create(review).Error
}

func (r *ReviewRepository) Update(
	ctx context.Context,
	review *reviewrpm.Review,
	opts ...pkgrepository.Options,
) error {
	db := r.GetDatabaseInstance(opts...)
	return db.WithContext(ctx).Save(review).Error
}

func (r *ReviewRepository) GetByID(
	ctx context.Context,
	id int64,
	opts ...pkgrepository.Options,
) (*reviewrpm.Review, error) {
	db := r.GetDatabaseInstance(opts...)
	var result reviewrpm.Review
	if err := db.WithContext(ctx).
		Preload("Repository").
		Preload("Repository.Provider").
		Preload("LLMProvider").
		Preload("ResultItems").
		First(&result, id).Error; err != nil {
		return nil, err
	}
	return &result, nil
}

func (r *ReviewRepository) FindByPayload(
	ctx context.Context,
	payload reviewrpm.FindByPayload,
	opts ...pkgrepository.Options,
) ([]*reviewrpm.Review, error) {
	db := r.GetDatabaseInstance(opts...)
	db = applyFindByPayload(db, payload)
	if payload.Limit > 0 && payload.Page > 0 {
		db = db.Limit(payload.Limit).Offset((payload.Page - 1) * payload.Limit)
	}
	var results []*reviewrpm.Review
	if err := db.WithContext(ctx).
		Preload("Repository").
		Preload("Repository.Provider").
		Preload("LLMProvider").
		Preload("ResultItems").
		Order("created_at DESC").
		Find(&results).Error; err != nil {
		return nil, err
	}
	return results, nil
}

func (r *ReviewRepository) CountByPayload(
	ctx context.Context,
	payload reviewrpm.FindByPayload,
	opts ...pkgrepository.Options,
) (int64, error) {
	db := r.GetDatabaseInstance(opts...).Model(&reviewrpm.Review{})
	db = applyFindByPayload(db, payload)
	var count int64
	if err := db.WithContext(ctx).Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

func (r *ReviewRepository) FindRunningByPullRequest(
	ctx context.Context,
	repositoryID int64,
	ref gitsm.PullRequestRef,
	headSHA string,
	opts ...pkgrepository.Options,
) (*reviewrpm.Review, error) {
	db := r.GetDatabaseInstance(opts...)
	var reviews []*reviewrpm.Review
	if err := db.WithContext(ctx).
		Where("repository_id = ? AND status IN ?", repositoryID, []string{constant.ReviewStatusQueued, constant.ReviewStatusAnalyzing, constant.ReviewStatusPosting}).
		Order("created_at DESC").
		Find(&reviews).Error; err != nil {
		return nil, err
	}

	for _, review := range reviews {
		var storedRef gitsm.PullRequestRef
		if err := json.Unmarshal(review.PullRequestRef, &storedRef); err != nil {
			continue
		}
		var metadata struct {
			HeadSHA string `json:"head_sha"`
		}
		_ = json.Unmarshal(review.PullRequestMetadata, &metadata)
		if storedRef == ref && metadata.HeadSHA == headSHA {
			return review, nil
		}
	}

	return nil, gorm.ErrRecordNotFound
}

func (r *ReviewResultItemRepository) Create(
	ctx context.Context,
	item *reviewrpm.ReviewResultItem,
	opts ...pkgrepository.Options,
) error {
	if len(item.Metadata) == 0 {
		item.Metadata = []byte("{}")
	}
	db := r.GetDatabaseInstance(opts...)
	return db.WithContext(ctx).Create(item).Error
}

func (r *ReviewResultItemRepository) CreateBulk(
	ctx context.Context,
	items []*reviewrpm.ReviewResultItem,
	opts ...pkgrepository.Options,
) error {
	if len(items) == 0 {
		return nil
	}
	for _, item := range items {
		if len(item.Metadata) == 0 {
			item.Metadata = []byte("{}")
		}
	}
	db := r.GetDatabaseInstance(opts...)
	return db.WithContext(ctx).Create(&items).Error
}

func (r *ReviewResultItemRepository) Update(
	ctx context.Context,
	item *reviewrpm.ReviewResultItem,
	opts ...pkgrepository.Options,
) error {
	db := r.GetDatabaseInstance(opts...)
	return db.WithContext(ctx).Save(item).Error
}

func (r *ReviewResultItemRepository) FindByReviewID(
	ctx context.Context,
	reviewID int64,
	opts ...pkgrepository.Options,
) ([]*reviewrpm.ReviewResultItem, error) {
	db := r.GetDatabaseInstance(opts...)
	var results []*reviewrpm.ReviewResultItem
	if err := db.WithContext(ctx).
		Where("review_id = ?", reviewID).
		Order("id ASC").
		Find(&results).Error; err != nil {
		return nil, err
	}
	return results, nil
}

func applyFindByPayload(db *gorm.DB, payload reviewrpm.FindByPayload) *gorm.DB {
	if payload.ID.Valid {
		db = db.Where("id = ?", payload.ID.Int64)
	}
	if payload.RepositoryID.Valid {
		db = db.Where("repository_id = ?", payload.RepositoryID.Int64)
	}
	if payload.Status.Valid {
		db = db.Where("status = ?", payload.Status.String)
	}
	return db
}
