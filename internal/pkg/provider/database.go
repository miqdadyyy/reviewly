package provider

import (
	"fmt"

	"github.com/miqdadyyy/reviewly/internal/constant"
	settingrpm "github.com/miqdadyyy/reviewly/internal/repository/setting/models"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/plugin/dbresolver"

	"github.com/miqdadyyy/reviewly/internal/pkg/config"
	providerrpm "github.com/miqdadyyy/reviewly/internal/repository/provider/models"
	repositoryrpm "github.com/miqdadyyy/reviewly/internal/repository/repository/models"
	reviewrpm "github.com/miqdadyyy/reviewly/internal/repository/review/models"
)

func autoMigrate(db *gorm.DB) {
	migrateReviewResultItemStatus(db)

	if err := db.AutoMigrate(
		&providerrpm.Provider{},
		&repositoryrpm.Repository{},
		&reviewrpm.Review{},
		&reviewrpm.ReviewResultItem{},
		&settingrpm.Setting{},
	); err != nil {
		panic(fmt.Sprintf("failed to auto migrate database: %v", err))
	}
}

func migrateReviewResultItemStatus(db *gorm.DB) {
	if !db.Migrator().HasTable(&reviewrpm.ReviewResultItem{}) ||
		!db.Migrator().HasColumn(&reviewrpm.ReviewResultItem{}, "status") {
		return
	}

	var err error
	switch db.Dialector.Name() {
	case "postgres":
		var dataType string
		if typeErr := db.Raw(
			`SELECT data_type
			FROM information_schema.columns
			WHERE table_name = 'review_result_items' AND column_name = 'status'
			LIMIT 1`,
		).Scan(&dataType).Error; typeErr != nil {
			panic(fmt.Sprintf("failed to inspect review result item status type: %v", typeErr))
		}
		if dataType == "integer" {
			return
		}
		err = db.Exec(
			`ALTER TABLE review_result_items ALTER COLUMN status DROP DEFAULT;
			ALTER TABLE review_result_items ALTER COLUMN status TYPE integer USING CASE
				WHEN status = 'pending' THEN ?
				WHEN status = 'posted' THEN ?
				WHEN status = 'failed_to_post' THEN ?
				WHEN status ~ '^[0-9]+$' THEN status::integer
				ELSE ?
			END;
			ALTER TABLE review_result_items ALTER COLUMN status SET DEFAULT ?;
			ALTER TABLE review_result_items ALTER COLUMN status SET NOT NULL;`,
			constant.ReviewResultItemStatusPending,
			constant.ReviewResultItemStatusPosted,
			constant.ReviewResultItemStatusFailedToPost,
			constant.ReviewResultItemStatusPending,
			constant.ReviewResultItemStatusPending,
		).Error
	default:
		err = db.Exec(
			`UPDATE review_result_items
			SET status = CASE
				WHEN status = 'pending' THEN ?
				WHEN status = 'posted' THEN ?
				WHEN status = 'failed_to_post' THEN ?
				WHEN status IN ('1', '2', '3') THEN status
				ELSE ?
			END`,
			constant.ReviewResultItemStatusPending,
			constant.ReviewResultItemStatusPosted,
			constant.ReviewResultItemStatusFailedToPost,
			constant.ReviewResultItemStatusPending,
		).Error
	}
	if err != nil {
		panic(fmt.Sprintf("failed to migrate review result item status: %v", err))
	}
}

func ProvideDatabase(cfg config.Config) *gorm.DB {
	if cfg.Database.Driver == "sqlite" {
		return ProvideSqliteDatabase()
	}

	// Build new DSN from environment variables if not provided
	dsn := cfg.Database.DSN
	if dsn == "" {
		dsn = fmt.Sprintf(
			"host=%s user=%s password=%s dbname=%s port=%d",
			cfg.Database.Host,
			cfg.Database.Username,
			cfg.Database.Password,
			cfg.Database.DatabaseName,
			cfg.Database.Port,
		)
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		panic("failed to connect to database")
	}

	if len(cfg.Database.Replicas) > 0 {
		var replicaDialectors []gorm.Dialector

		for _, replicaDsn := range cfg.Database.Replicas {
			replicaDialectors = append(replicaDialectors, postgres.Open(replicaDsn))
		}

		if err := db.Use(dbresolver.Register(dbresolver.Config{
			Replicas: replicaDialectors,
			Policy:   dbresolver.RandomPolicy{},
		})); err != nil {
			panic("failed to connect to replicas")
		}
	}

	sqlDB, err := db.DB()
	if err != nil {
		panic("failed to connect to database: SQLDB")
	}

	sqlDB.SetMaxIdleConns(cfg.Database.MaxIdleConnections)
	sqlDB.SetMaxOpenConns(cfg.Database.MaxOpenConnections)

	autoMigrate(db)

	return db
}

func ProvideSqliteDatabase() *gorm.DB {
	db, err := gorm.Open(sqlite.Open("storage/project.db"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Error),
	})
	if err != nil {
		panic("failed to connect to SQLite database")
	}

	autoMigrate(db)

	return db
}
