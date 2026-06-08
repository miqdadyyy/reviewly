package implementation

import (
	"context"
	"fmt"

	pkgrepository "github.com/miqdadyyy/reviewly/internal/pkg/repository"
	settingrp "github.com/miqdadyyy/reviewly/internal/repository/setting"
	settingrpm "github.com/miqdadyyy/reviewly/internal/repository/setting/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type SettingRepository struct {
	*pkgrepository.BaseRepository
}

func NewSettingRepository(
	baseRepository *pkgrepository.BaseRepository,
) settingrp.ISettingRepository {
	return &SettingRepository{
		BaseRepository: baseRepository,
	}
}

func (r *SettingRepository) First(
	ctx context.Context,
	payload settingrpm.FindByPayload,
	opts ...pkgrepository.Options,
) (setting *settingrpm.Setting, err error) {
	db := r.GetDatabaseInstance(opts...)
	db = applyFindByPayload(db, payload)

	var result settingrpm.Setting
	if err = db.WithContext(ctx).
		Order("updated_at DESC").
		First(&result).Error; err != nil {
		return nil, err
	}

	return &result, nil
}

func (r *SettingRepository) FindByPayload(
	ctx context.Context,
	payload settingrpm.FindByPayload,
	opts ...pkgrepository.Options,
) (settings []*settingrpm.Setting, err error) {
	db := r.GetDatabaseInstance(opts...)
	db = applyFindByPayload(db, payload)

	if payload.Limit > 0 && payload.Page > 0 {
		db = db.Limit(payload.Limit).Offset((payload.Page - 1) * payload.Limit)
	}

	if err = db.WithContext(ctx).
		Order("updated_at DESC").
		Find(&settings).Error; err != nil {
		return nil, err
	}

	return settings, nil
}

func (r *SettingRepository) CountByPayload(
	ctx context.Context,
	payload settingrpm.FindByPayload,
	opts ...pkgrepository.Options,
) (count int64, err error) {
	db := r.GetDatabaseInstance(opts...)
	db = applyFindByPayload(db, payload)

	if err = db.WithContext(ctx).
		Model(&settingrpm.Setting{}).
		Count(&count).Error; err != nil {
		return count, err
	}

	return count, nil
}

func (r *SettingRepository) Create(
	ctx context.Context,
	setting *settingrpm.Setting,
	opts ...pkgrepository.Options,
) (err error) {
	db := r.GetDatabaseInstance(opts...)
	return db.WithContext(ctx).Create(setting).Error
}

func (r *SettingRepository) Update(
	ctx context.Context,
	setting *settingrpm.Setting,
	opts ...pkgrepository.Options,
) (err error) {
	db := r.GetDatabaseInstance(opts...)
	return db.WithContext(ctx).Save(setting).Error
}

func (r *SettingRepository) Upsert(
	ctx context.Context,
	setting *settingrpm.Setting,
	opts ...pkgrepository.Options,
) (err error) {
	db := r.GetDatabaseInstance(opts...)
	return db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "type"}, {Name: "key"}},
			DoUpdates: clause.AssignmentColumns([]string{"value", "metadata", "updated_at"}),
		}).
		Create(setting).Error
}

func (r *SettingRepository) Delete(
	ctx context.Context,
	id int64,
	opts ...pkgrepository.Options,
) (err error) {
	db := r.GetDatabaseInstance(opts...)
	return db.WithContext(ctx).Delete(&settingrpm.Setting{}, id).Error
}

func applyFindByPayload(db *gorm.DB, payload settingrpm.FindByPayload) *gorm.DB {
	if payload.ID.Valid {
		db = db.Where("id = ?", payload.ID.Int64)
	}

	if payload.Type.Valid {
		db = db.Where("type = ?", payload.Type.String)
	}

	if payload.Key.Valid {
		db = db.Where("key = ?", payload.Key.String)
	}

	if payload.Search.Valid {
		search := fmt.Sprintf("%%%s%%", payload.Search.String)
		db = db.Where("key LIKE ? OR value LIKE ?", search, search)
	}

	return db
}
