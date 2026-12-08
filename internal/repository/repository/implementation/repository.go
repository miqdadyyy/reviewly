package implementation

import (
	"context"
	"fmt"

	pkgrepository "github.com/miqdadyyy/reviewly/internal/pkg/repository"
	repositoryrp "github.com/miqdadyyy/reviewly/internal/repository/repository"
	repositoryrpm "github.com/miqdadyyy/reviewly/internal/repository/repository/models"
	"gopkg.in/guregu/null.v4"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Repository struct {
	*pkgrepository.BaseRepository
}

func NewRepository(
	baseRepository *pkgrepository.BaseRepository,
) repositoryrp.IRepository {
	return &Repository{
		BaseRepository: baseRepository,
	}
}

func (r *Repository) FindByPayload(
	ctx context.Context,
	payload repositoryrpm.FindByPayload,
	opts ...pkgrepository.Options,
) (items []*repositoryrpm.Repository, err error) {
	db := r.GetDatabaseInstance(opts...)
	db = applyFindByPayload(db, payload)

	if payload.Limit > 0 && payload.Page > 0 {
		db = db.Limit(payload.Limit).Offset((payload.Page - 1) * payload.Limit)
	}

	if err = db.WithContext(ctx).
		Preload("Provider").
		Preload("AIConnector").
		Order("status DESC").
		Find(&items).Error; err != nil {
		return nil, err
	}

	for _, item := range items {
		if item.Provider != nil {
			_ = item.Provider.Metadata.Decrypt(
				r.GetEncryptionProvider(),
				item.Provider.EncryptionKey,
			)
		}
	}

	return items, nil
}

func (r *Repository) First(
	ctx context.Context,
	payload repositoryrpm.FindByPayload,
	opts ...pkgrepository.Options,
) (item *repositoryrpm.Repository, err error) {
	db := r.GetDatabaseInstance(opts...)
	db = applyFindByPayload(db, payload)

	var result repositoryrpm.Repository
	if err = db.WithContext(ctx).
		Preload("Provider").
		Preload("AIConnector").
		First(&result).Error; err != nil {
		return nil, err
	}

	return &result, nil
}

func (r *Repository) BulkUpsert(
	ctx context.Context,
	items []*repositoryrpm.Repository,
	opts ...pkgrepository.Options,
) (err error) {
	if len(items) == 0 {
		return nil
	}

	db := r.GetDatabaseInstance(opts...)
	return db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "provider_id"}, {Name: "external_id"}},
			// status is intentionally excluded so user-controlled active state is not reset on provider re-sync.
			DoUpdates: clause.AssignmentColumns([]string{
				"name", "full_name", "owner", "default_branch",
				"language", "private", "html_url", "last_synced_at", "updated_at",
			}),
		}).
		Create(&items).Error
}

func (r *Repository) Delete(
	ctx context.Context,
	id int64,
	opts ...pkgrepository.Options,
) (err error) {
	db := r.GetDatabaseInstance(opts...)
	return db.WithContext(ctx).Delete(&repositoryrpm.Repository{}, id).Error
}

func (r *Repository) UpdateStatus(
	ctx context.Context,
	id int64,
	status int,
	opts ...pkgrepository.Options,
) (err error) {
	db := r.GetDatabaseInstance(opts...)
	return db.WithContext(ctx).
		Model(&repositoryrpm.Repository{}).
		Where("id = ?", id).
		Update("status", status).Error
}

func (r *Repository) UpdateAIConnector(
	ctx context.Context,
	id int64,
	aiConnectorID null.Int,
	opts ...pkgrepository.Options,
) (err error) {
	db := r.GetDatabaseInstance(opts...)
	var value any
	if aiConnectorID.Valid {
		value = aiConnectorID.Int64
	}
	return db.WithContext(ctx).
		Model(&repositoryrpm.Repository{}).
		Where("id = ?", id).
		Update("ai_connector_id", value).Error
}

func (r *Repository) DeleteByProvider(
	ctx context.Context,
	providerID int64,
	opts ...pkgrepository.Options,
) (err error) {
	db := r.GetDatabaseInstance(opts...)
	return db.WithContext(ctx).
		Where("provider_id = ?", providerID).
		Delete(&repositoryrpm.Repository{}).Error
}

func applyFindByPayload(db *gorm.DB, payload repositoryrpm.FindByPayload) *gorm.DB {
	if payload.ID.Valid {
		db = db.Where("id = ?", payload.ID.Int64)
	}

	if payload.ProviderID.Valid {
		db = db.Where("provider_id = ?", payload.ProviderID.Int64)
	}

	if payload.Search.Valid {
		search := fmt.Sprintf("%%%s%%", payload.Search.String)
		db = db.Where("full_name LIKE ?", search)
	}

	if payload.FullName.Valid {
		db = db.Where("full_name = ?", payload.FullName.String)
	}

	if payload.ExternalID.Valid {
		db = db.Where("external_id = ?", payload.ExternalID.String)
	}

	return db
}
