package provider

import (
	"fmt"

	settingrpm "github.com/miqdadyyy/reviewly/internal/repository/setting/models"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/plugin/dbresolver"

	"github.com/miqdadyyy/reviewly/internal/pkg/config"
	aiprompttemplaterpm "github.com/miqdadyyy/reviewly/internal/repository/aiprompttemplate/models"
	providerrpm "github.com/miqdadyyy/reviewly/internal/repository/provider/models"
	prreviewrpm "github.com/miqdadyyy/reviewly/internal/repository/prreview/models"
	repositoryrpm "github.com/miqdadyyy/reviewly/internal/repository/repository/models"
)

func autoMigrate(db *gorm.DB) {
	if err := db.AutoMigrate(
		&providerrpm.Provider{},
		&repositoryrpm.Repository{},
		&prreviewrpm.PRReview{},
		&prreviewrpm.PRReviewComment{},
		&aiprompttemplaterpm.PromptTemplate{},
		&settingrpm.Setting{},
	); err != nil {
		panic(fmt.Sprintf("failed to auto migrate database: %v", err))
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
