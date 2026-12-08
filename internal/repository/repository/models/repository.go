package models

import (
	"time"

	providerrpm "github.com/miqdadyyy/reviewly/internal/repository/provider/models"
	"gopkg.in/guregu/null.v4"
)

func (Repository) TableName() string {
	return "repositories"
}

type (
	Repository struct {
		ID            int64                 `gorm:"primaryKey;autoIncrement"                                                json:"id"`
		ProviderID    int64                 `gorm:"index;not null;uniqueIndex:idx_provider_external,priority:1"             json:"provider_id"`
		Provider      *providerrpm.Provider `gorm:"foreignKey:ProviderID;constraint:OnDelete:CASCADE"                       json:"provider,omitempty"`
		ExternalID    string                `gorm:"type:varchar(255);not null;uniqueIndex:idx_provider_external,priority:2" json:"external_id"`
		Name          string                `gorm:"type:varchar(255);not null"                                              json:"name"`
		FullName      string                `gorm:"type:varchar(512);not null"                                              json:"full_name"`
		Owner         string                `gorm:"type:varchar(255)"                                                       json:"owner"`
		DefaultBranch string                `gorm:"type:varchar(255)"                                                       json:"default_branch"`
		Language      string                `gorm:"type:varchar(128)"                                                       json:"language"`
		AIConnectorID null.Int              `gorm:"index"                                                                   json:"ai_connector_id"`
		AIConnector   *providerrpm.Provider `gorm:"foreignKey:AIConnectorID;constraint:OnDelete:SET NULL"                   json:"ai_connector,omitempty"`
		Private       bool                  `gorm:"not null;default:false"                                                  json:"private"`
		Status        int                   `gorm:"not null;default:0"                                                      json:"status"`
		HTMLURL       string                `gorm:"type:varchar(512)"                                                       json:"html_url"`
		LastSyncedAt  *time.Time            `                                                                               json:"last_synced_at"`
		CreatedAt     *time.Time            `gorm:"autoCreateTime"                                                          json:"created_at"`
		UpdatedAt     *time.Time            `gorm:"autoUpdateTime"                                                          json:"updated_at"`
	}

	FindByPayload struct {
		ID         null.Int
		ProviderID null.Int
		Search     null.String
		FullName   null.String
		ExternalID null.String
		Limit      int
		Page       int
	}
)
