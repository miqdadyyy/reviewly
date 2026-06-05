package implementation

import (
	"context"
	"fmt"

	pkgrepository "github.com/miqdadyyy/reviewly/internal/pkg/repository"
	providerrp "github.com/miqdadyyy/reviewly/internal/repository/provider"
	providerrpm "github.com/miqdadyyy/reviewly/internal/repository/provider/models"
	"gopkg.in/guregu/null.v4"
	"gorm.io/gorm"
)

type ProviderRepository struct {
	*pkgrepository.BaseRepository
}

func (r *ProviderRepository) First(
	ctx context.Context,
	payload providerrpm.FindByPayload,
	opts ...pkgrepository.Options,
) (provider *providerrpm.Provider, err error) {
	db := r.GetDatabaseInstance(opts...)
	db = applyFindByPayload(db, payload)

	var result providerrpm.Provider
	if err = db.WithContext(ctx).
		Order("updated_at DESC").
		First(&provider).Error; err != nil {
		return nil, err
	}

	if err = provider.Metadata.Decrypt(
		r.GetEncryptionProvider(),
		provider.EncryptionKey,
	); err != nil {
		return nil, err
	}

	return &result, nil
}

func (r *ProviderRepository) FindByPayload(
	ctx context.Context,
	payload providerrpm.FindByPayload,
	opts ...pkgrepository.Options,
) (providers []*providerrpm.Provider, err error) {
	db := r.GetDatabaseInstance(opts...)
	db = applyFindByPayload(db, payload)

	if payload.Limit > 0 && payload.Page > 0 {
		db = db.Limit(payload.Limit).Offset((payload.Page - 1) * payload.Limit)
	}

	if err = db.WithContext(ctx).
		Order("updated_at DESC").
		Find(&providers).Error; err != nil {
		return nil, err
	}

	for _, item := range providers {
		if err = item.Metadata.Decrypt(r.GetEncryptionProvider(), item.EncryptionKey); err != nil {
			return nil, err
		}
	}

	return providers, nil
}

func (r *ProviderRepository) CountByPayload(
	ctx context.Context,
	payload providerrpm.FindByPayload,
	opts ...pkgrepository.Options,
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
	provider *providerrpm.Provider,
	opts ...pkgrepository.Options,
) (err error) {
	db := r.GetDatabaseInstance(opts...)

	if provider.EncryptionKey == "" {
		provider.EncryptionKey = r.GetEncryptionProvider().GenerateSecretKey()
	}

	if err = provider.Metadata.Encrypt(
		r.GetEncryptionProvider(),
		provider.EncryptionKey,
	); err != nil {
		return err
	}

	if err = db.WithContext(ctx).Create(provider).Error; err != nil {
		return err
	}

	return nil
}

func (r *ProviderRepository) Update(
	ctx context.Context,
	provider *providerrpm.Provider,
	opts ...pkgrepository.Options,
) (err error) {
	db := r.GetDatabaseInstance(opts...)

	if err = provider.Metadata.Encrypt(
		r.GetEncryptionProvider(),
		provider.EncryptionKey,
	); err != nil {
		return err
	}

	if err = db.WithContext(ctx).Save(provider).Error; err != nil {
		return err
	}
	return nil
}

func (r *ProviderRepository) UpdateOAuthTokens(
	ctx context.Context,
	id int64,
	tokens providerrpm.OAuthTokens,
	opts ...pkgrepository.Options,
) (err error) {
	provider, err := r.First(ctx, providerrpm.FindByPayload{ID: null.IntFrom(id)}, opts...)
	if err != nil {
		return err
	}

	if err = provider.SetOAuthTokens(tokens); err != nil {
		return err
	}

	if err = provider.Metadata.Encrypt(
		r.GetEncryptionProvider(),
		provider.EncryptionKey,
	); err != nil {
		return err
	}

	db := r.GetDatabaseInstance(opts...)
	if err = db.WithContext(ctx).
		Model(&providerrpm.Provider{}).
		Where("id = ?", id).
		Update("metadata", provider.Metadata).Error; err != nil {
		return err
	}
	return nil
}

func (r *ProviderRepository) Delete(
	ctx context.Context,
	id int64,
	opts ...pkgrepository.Options,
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

func NewProviderRepository(
	baseRepository *pkgrepository.BaseRepository,
) providerrp.IProviderRepository {
	return &ProviderRepository{
		BaseRepository: baseRepository,
	}
}
