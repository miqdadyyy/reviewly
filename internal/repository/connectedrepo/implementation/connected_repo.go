package implementation

import (
	"context"
	"fmt"

	"github.com/miqdadyyy/reviewly/internal/pkg/repository"
	connectedreporp "github.com/miqdadyyy/reviewly/internal/repository/connectedrepo"
	connectedreporpm "github.com/miqdadyyy/reviewly/internal/repository/connectedrepo/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type ConnectedRepoRepository struct {
	*repository.BaseRepository
}

func NewConnectedRepoRepository(
	baseRepository *repository.BaseRepository,
) connectedreporp.IConnectedRepoRepository {
	return &ConnectedRepoRepository{
		BaseRepository: baseRepository,
	}
}

func (r *ConnectedRepoRepository) FindByPayload(
	ctx context.Context,
	payload connectedreporpm.FindByPayload,
	opts ...repository.Options,
) (items []*connectedreporpm.ConnectedRepo, err error) {
	db := r.GetDatabaseInstance(opts...)
	db = applyFindByPayload(db, payload)

	if payload.Limit > 0 && payload.Page > 0 {
		db = db.Limit(payload.Limit).Offset((payload.Page - 1) * payload.Limit)
	}

	if err = db.WithContext(ctx).
		Preload("Provider").
		Order("full_name ASC").
		Find(&items).Error; err != nil {
		return nil, err
	}

	return items, nil
}

func (r *ConnectedRepoRepository) First(
	ctx context.Context,
	payload connectedreporpm.FindByPayload,
	opts ...repository.Options,
) (item *connectedreporpm.ConnectedRepo, err error) {
	db := r.GetDatabaseInstance(opts...)
	db = applyFindByPayload(db, payload)

	var result connectedreporpm.ConnectedRepo
	if err = db.WithContext(ctx).
		Preload("Provider").
		First(&result).Error; err != nil {
		return nil, err
	}

	return &result, nil
}

func (r *ConnectedRepoRepository) BulkUpsert(
	ctx context.Context,
	items []*connectedreporpm.ConnectedRepo,
	opts ...repository.Options,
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

func (r *ConnectedRepoRepository) Delete(
	ctx context.Context,
	id int64,
	opts ...repository.Options,
) (err error) {
	db := r.GetDatabaseInstance(opts...)
	return db.WithContext(ctx).Delete(&connectedreporpm.ConnectedRepo{}, id).Error
}

func (r *ConnectedRepoRepository) UpdateStatus(
	ctx context.Context,
	id int64,
	status int,
	opts ...repository.Options,
) (err error) {
	db := r.GetDatabaseInstance(opts...)
	return db.WithContext(ctx).
		Model(&connectedreporpm.ConnectedRepo{}).
		Where("id = ?", id).
		Update("status", status).Error
}

func (r *ConnectedRepoRepository) DeleteByProvider(
	ctx context.Context,
	providerID int64,
	opts ...repository.Options,
) (err error) {
	db := r.GetDatabaseInstance(opts...)
	return db.WithContext(ctx).
		Where("provider_id = ?", providerID).
		Delete(&connectedreporpm.ConnectedRepo{}).Error
}

func applyFindByPayload(db *gorm.DB, payload connectedreporpm.FindByPayload) *gorm.DB {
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

	return db
}
