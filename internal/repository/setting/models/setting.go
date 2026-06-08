package models

import (
	"encoding/json"
	"time"

	"github.com/miqdadyyy/reviewly/internal/constant"
	"gopkg.in/guregu/null.v4"
)

type (
	Setting struct {
		ID        int64                `gorm:"primaryKey;autoIncrement"                                     json:"id"`
		Type      constant.SettingType `gorm:"type:varchar(32);uniqueIndex:idx_settings_type_key;not null"  json:"type"`
		Key       string               `gorm:"type:varchar(255);uniqueIndex:idx_settings_type_key;not null" json:"key"`
		Value     string               `gorm:"type:text;not null"                                           json:"value"`
		Metadata  json.RawMessage      `gorm:"type:text;not null;default:'{}'"                              json:"metadata"`
		CreatedAt *time.Time           `gorm:"autoCreateTime"                                               json:"created_at"`
		UpdatedAt *time.Time           `gorm:"autoUpdateTime"                                               json:"updated_at"`
	}

	FindByPayload struct {
		ID     null.Int
		Type   null.String
		Key    null.String
		Search null.String
		Limit  int
		Page   int
	}
)

func (Setting) TableName() string {
	return "settings"
}
