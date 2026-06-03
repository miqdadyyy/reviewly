package implementation

import (
	"context"
	"fmt"

	"github.com/miqdadyyy/reviewly/internal/pkg/repository"
	providerrp "github.com/miqdadyyy/reviewly/internal/repository/provider"
	providerrpm "github.com/miqdadyyy/reviewly/internal/repository/provider/models"
	"gopkg.in/guregu/null.v4"
	"gorm.io/gorm"
)

type ProviderRepository struct {
	*repository.BaseRepository
}

func NewProviderRepository(
	baseRepository *repository.BaseRepository,
) providerrp.IProviderRepository {
	return &ProviderRepository{
		BaseRepository: baseRepository,
	}
}

func (r *ProviderRepository) First(
	ctx context.Context,
	payload providerrpm.FindByPayload,
	opts ...repository.Options,
) (item *providerrpm.Provider, err error) {
	db := r.GetDatabaseInstance(opts...)
	db = applyFindByPayload(db, payload)

	var result providerrpm.Provider
	if err = db.WithContext(ctx).
		Order("updated_at DESC").
		First(&result).Error; err != nil {
		return nil, err
	}

	if err = r.decrypt(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

func (r *ProviderRepository) FindByPayload(
	ctx context.Context,
	payload providerrpm.FindByPayload,
	opts ...repository.Options,
) (items []*providerrpm.Provider, err error) {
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

	for _, item := range items {
		if err = r.decrypt(item); err != nil {
			return nil, err
		}
	}

	return items, nil
}

func (r *ProviderRepository) CountByPayload(
	ctx context.Context,
	payload providerrpm.FindByPayload,
	opts ...repository.Options,
) (count int64, err error) {
	db := r.GetDatabaseInstance(opts...)
	db = applyFindByPayload(db, payload)

	if err = db.WithContext(ctx).
		Model(&providerrpm.Provider{}).
		Count(&count).Error; err != nil {
		return count, err
	}

	return count, nil
}

func (r *ProviderRepository) Create(
	ctx context.Context,
	data *providerrpm.Provider,
	opts ...repository.Options,
) (err error) {
	db := r.GetDatabaseInstance(opts...)

	if data.EncryptionKey == "" {
		data.EncryptionKey = r.GetEncryptionProvider().GenerateSecretKey()
	}

	if err = r.encrypt(data); err != nil {
		return err
	}

	if err = db.WithContext(ctx).Create(data).Error; err != nil {
		return err
	}
	return nil
}

func (r *ProviderRepository) Update(
	ctx context.Context,
	data *providerrpm.Provider,
	opts ...repository.Options,
) (err error) {
	db := r.GetDatabaseInstance(opts...)

	if err = r.encrypt(data); err != nil {
		return err
	}

	if err = db.WithContext(ctx).Save(data).Error; err != nil {
		return err
	}
	return nil
}

func (r *ProviderRepository) UpdateOAuthTokens(
	ctx context.Context,
	id int64,
	tokens providerrpm.OAuthTokens,
	opts ...repository.Options,
) (err error) {
	current, err := r.First(ctx, providerrpm.FindByPayload{ID: null.IntFrom(id)}, opts...)
	if err != nil {
		return err
	}

	if err = current.SetOAuthTokens(tokens); err != nil {
		return err
	}

	if err = r.encrypt(current); err != nil {
		return err
	}

	db := r.GetDatabaseInstance(opts...)
	if err = db.WithContext(ctx).
		Model(&providerrpm.Provider{}).
		Where("id = ?", id).
		Update("metadata", current.Metadata).Error; err != nil {
		return err
	}
	return nil
}

func (r *ProviderRepository) Delete(
	ctx context.Context,
	id int64,
	opts ...repository.Options,
) (err error) {
	db := r.GetDatabaseInstance(opts...)
	if err = db.WithContext(ctx).Delete(&providerrpm.Provider{}, id).Error; err != nil {
		return err
	}
	return nil
}

func applyFindByPayload(db *gorm.DB, payload providerrpm.FindByPayload) *gorm.DB {
	if payload.ID.Valid {
		db = db.Where("id = ?", payload.ID.Int64)
	}

	if payload.Category.Valid {
		db = db.Where("category = ?", payload.Category.String)
	}

	if payload.Type.Valid {
		db = db.Where("type = ?", payload.Type.String)
	}

	if payload.Search.Valid {
		search := fmt.Sprintf("%%%s%%", payload.Search.String)
		db = db.Where("name LIKE ?", search)
	}

	return db
}

func (r *ProviderRepository) encrypt(data *providerrpm.Provider) error {
	if data == nil {
		return nil
	}

	return data.Metadata.Encrypt(r.GetEncryptionProvider(), data.EncryptionKey)
}

func (r *ProviderRepository) decrypt(data *providerrpm.Provider) error {
	if data == nil || data.EncryptionKey == "" || data.Metadata.EncryptedValue == "" {
		return nil
	}

	return data.Metadata.Decrypt(r.GetEncryptionProvider(), data.EncryptionKey)
}
