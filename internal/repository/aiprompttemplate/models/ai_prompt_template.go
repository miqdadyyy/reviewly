package models

import (
	"time"

	"gopkg.in/guregu/null.v4"
)

type (
	PromptTemplate struct {
		ID           int64      `gorm:"primaryKey;autoIncrement"                              json:"id"`
		Name         string     `gorm:"type:varchar(255);not null;uniqueIndex"               json:"name"`
		RepoID       null.Int   `gorm:"index"                                                json:"repo_id"`
		SystemPrompt string     `gorm:"type:text;not null"                                   json:"system_prompt"`
		UserPrompt   string     `gorm:"type:text;not null"                                   json:"user_prompt"`
		IsDefault    bool       `gorm:"not null;default:false"                               json:"is_default"`
		CreatedAt    *time.Time `gorm:"autoCreateTime"                                       json:"created_at"`
		UpdatedAt    *time.Time `gorm:"autoUpdateTime"                                       json:"updated_at"`
	}

	FindByPayload struct {
		ID        null.Int
		RepoID    null.Int
		Name      null.String
		IsDefault null.Bool
		Search    null.String
		Limit     int
		Page      int
	}
)
