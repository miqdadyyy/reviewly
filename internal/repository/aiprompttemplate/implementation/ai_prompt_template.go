package implementation

import (
	"context"
	"fmt"

	"gorm.io/gorm"

	pkgrepository "github.com/miqdadyyy/reviewly/internal/pkg/repository"
	aiprompttemplaterp "github.com/miqdadyyy/reviewly/internal/repository/aiprompttemplate"
	aiprompttemplaterpm "github.com/miqdadyyy/reviewly/internal/repository/aiprompttemplate/models"
)

type PromptTemplateRepository struct {
	*pkgrepository.BaseRepository
}

func NewPromptTemplateRepository(
	baseRepository *pkgrepository.BaseRepository,
) aiprompttemplaterp.IPromptTemplateRepository {
	return &PromptTemplateRepository{
		BaseRepository: baseRepository,
	}
}

func (r *PromptTemplateRepository) First(
	ctx context.Context,
	payload aiprompttemplaterpm.FindByPayload,
	opts ...pkgrepository.Options,
) (item *aiprompttemplaterpm.PromptTemplate, err error) {
	db := r.GetDatabaseInstance(opts...)
	db = applyFindByPayload(db, payload)

	var result aiprompttemplaterpm.PromptTemplate
	if err = db.WithContext(ctx).
		Order("updated_at DESC").
		First(&result).Error; err != nil {
		return nil, err
	}

	return &result, nil
}

func (r *PromptTemplateRepository) FindByPayload(
	ctx context.Context,
	payload aiprompttemplaterpm.FindByPayload,
	opts ...pkgrepository.Options,
) (items []*aiprompttemplaterpm.PromptTemplate, err error) {
	db := r.GetDatabaseInstance(opts...)
	db = applyFindByPayload(db, payload)

	if payload.Limit > 0 && payload.Page > 0 {
		db = db.Limit(payload.Limit).Offset((payload.Page - 1) * payload.Limit)
	}

	if err = db.WithContext(ctx).
		Order("updated_at DESC").
		Find(&items).Error; err != nil {
		return nil, err
	}

	return items, nil
}

func (r *PromptTemplateRepository) Create(
	ctx context.Context,
	data *aiprompttemplaterpm.PromptTemplate,
	opts ...pkgrepository.Options,
) (err error) {
	db := r.GetDatabaseInstance(opts...)
	return db.WithContext(ctx).Create(data).Error
}

func (r *PromptTemplateRepository) Update(
	ctx context.Context,
	data *aiprompttemplaterpm.PromptTemplate,
	opts ...pkgrepository.Options,
) (err error) {
	db := r.GetDatabaseInstance(opts...)
	return db.WithContext(ctx).Save(data).Error
}

func (r *PromptTemplateRepository) Delete(
	ctx context.Context,
	id int64,
	opts ...pkgrepository.Options,
) (err error) {
	db := r.GetDatabaseInstance(opts...)
	return db.WithContext(ctx).Delete(&aiprompttemplaterpm.PromptTemplate{}, id).Error
}

func applyFindByPayload(db *gorm.DB, payload aiprompttemplaterpm.FindByPayload) *gorm.DB {
	if payload.ID.Valid {
		db = db.Where("id = ?", payload.ID.Int64)
	}

	if payload.RepoID.Valid {
		db = db.Where("repo_id = ?", payload.RepoID.Int64)
	}

	if payload.Name.Valid {
		db = db.Where("name = ?", payload.Name.String)
	}

	if payload.IsDefault.Valid {
		db = db.Where("is_default = ?", payload.IsDefault.Bool)
	}

	if payload.Search.Valid {
		search := fmt.Sprintf("%%%s%%", payload.Search.String)
		db = db.Where("name LIKE ?", search)
	}

	return db
}
