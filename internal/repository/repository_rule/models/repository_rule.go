package models

import (
	"time"

	repositoryrpm "github.com/miqdadyyy/reviewly/internal/repository/repository/models"
	"gopkg.in/guregu/null.v4"
)

func (RepositoryRule) TableName() string {
	return "repository_rules"
}

type (
	RepositoryRule struct {
		ID           int64                     `gorm:"primaryKey;autoIncrement"                            json:"id"`
		RepositoryID int64                     `gorm:"uniqueIndex:idx_repository_rules_repo;not null"      json:"repository_id"`
		Repository   *repositoryrpm.Repository `gorm:"foreignKey:RepositoryID;constraint:OnDelete:CASCADE" json:"repository,omitempty"`
		Content      string                    `gorm:"type:text;not null"                                  json:"content"`
		IsEnabled    bool                      `gorm:"not null;default:true"                               json:"is_enabled"`
		CreatedAt    *time.Time                `gorm:"autoCreateTime"                                      json:"created_at"`
		UpdatedAt    *time.Time                `gorm:"autoUpdateTime"                                      json:"updated_at"`
	}

	FindByPayload struct {
		ID           null.Int
		RepositoryID null.Int
	}
)
