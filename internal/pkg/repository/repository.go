package repository

import (
	"database/sql/driver"

	"gorm.io/gorm"

	"github.com/Aincrads/go-project-template/internal/pkg/cache"
	"github.com/Aincrads/go-project-template/internal/pkg/encryption"
)

type BaseRepository struct {
	db                 *gorm.DB
	cacheClient        cache.ICache
	encryptionProvider encryption.IEncryptionProvider
}

func NewBaseRepository(
	db *gorm.DB,
	//cacheClient cache.ICache,
	encryptionProvider encryption.IEncryptionProvider,
) *BaseRepository {
	return &BaseRepository{
		db: db,
		//cacheClient:        cacheClient,
		encryptionProvider: encryptionProvider,
	}
}

func (r *BaseRepository) GetDatabaseInstance(opts ...Options) *gorm.DB {
	cfg := NewRepositoryConfig(opts...)

	dbInstance := r.db

	if cfg.Transaction != nil {
		dbInstance = cfg.Transaction
	}

	if cfg.Preload != "" {
		dbInstance = dbInstance.Preload(cfg.Preload, cfg.PreloadArgs...)
	}

	return dbInstance
}

func (r *BaseRepository) GetCacheInstance() cache.ICache {
	return r.cacheClient
}

func (r *BaseRepository) GetEncryptionProvider() encryption.IEncryptionProvider {
	return r.encryptionProvider
}

// TODO: Make decryption and encryption methods more generic
type EncryptedField[T any] struct {
	EncryptedValue string
	Data           T
}

func (f *EncryptedField[T]) Scan(encryptedValue any) error {
	f.EncryptedValue = encryptedValue.(string)

	return nil
}

func (f EncryptedField[T]) Value() (driver.Value, error) {
	if f.EncryptedValue == "" {
		return nil, nil
	}

	return f.EncryptedValue, nil
}

func (f *EncryptedField[T]) Encrypt(
	encryptionProvider encryption.IEncryptionProvider,
	secretKey string,
) error {
	cipherText, err := encryptionProvider.Encrypt(f.Data, secretKey)
	if err != nil {
		return err
	}
	f.EncryptedValue = string(cipherText)

	return nil
}

func (f *EncryptedField[T]) Decrypt(
	encryptionProvider encryption.IEncryptionProvider,
	secretKey string,
) error {
	var dest T
	if err := encryptionProvider.Decrypt([]byte(f.EncryptedValue), secretKey, &dest); err != nil {
		return err
	}

	f.Data = dest

	return nil
}
