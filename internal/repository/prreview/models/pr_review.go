package models

import (
	"time"

	"github.com/miqdadyyy/reviewly/internal/constant"
	providerrpm "github.com/miqdadyyy/reviewly/internal/repository/provider/models"
	repositoryrpm "github.com/miqdadyyy/reviewly/internal/repository/repository/models"
	"gopkg.in/guregu/null.v4"
)

type PRReview struct {
	ID               int64                     `gorm:"primaryKey;autoIncrement"                                                                                 json:"id"`
	RepositoryID     int64                     `gorm:"index:idx_pr_reviews_repository_pr_status,priority:1;index:idx_pr_reviews_active_key,priority:1;not null" json:"repository_id"`
	Repository       *repositoryrpm.Repository `gorm:"foreignKey:RepositoryID;constraint:OnDelete:CASCADE"                                                      json:"repository,omitempty"`
	PRNumber         int64                     `gorm:"index:idx_pr_reviews_repository_pr_status,priority:2;index:idx_pr_reviews_active_key,priority:2;not null" json:"pr_number"`
	HeadSHA          string                    `gorm:"type:varchar(128);index:idx_pr_reviews_active_key,priority:3;not null"                                    json:"head_sha"`
	ProviderType     constant.ProviderType     `gorm:"type:varchar(32);not null"                                                                                json:"provider_type"`
	ConnectorID      int64                     `gorm:"index;not null"                                                                                           json:"connector_id"`
	Connector        *providerrpm.Provider     `gorm:"foreignKey:ConnectorID;constraint:OnDelete:RESTRICT"                                                      json:"connector,omitempty"`
	Model            string                    `gorm:"type:varchar(128);not null"                                                                               json:"model"`
	PromptTemplate   null.String               `gorm:"type:varchar(255)"                                                                                        json:"prompt_template"`
	SystemPrompt     string                    `gorm:"type:text;not null"                                                                                       json:"system_prompt"`
	UserPrompt       string                    `gorm:"type:text;not null"                                                                                       json:"user_prompt"`
	RawResponse      null.String               `gorm:"type:text"                                                                                                json:"raw_response"`
	PromptTokens     int                       `gorm:"not null;default:0"                                                                                       json:"prompt_tokens"`
	CompletionTokens int                       `gorm:"not null;default:0"                                                                                       json:"completion_tokens"`
	TotalTokens      int                       `gorm:"not null;default:0"                                                                                       json:"total_tokens"`
	Status           string                    `gorm:"type:varchar(16);index:idx_pr_reviews_repository_pr_status,priority:3;index;not null"                     json:"status"`
	ErrorMessage     null.String               `gorm:"type:text"                                                                                                json:"error_message"`
	CheckExternalID  null.String               `gorm:"type:varchar(255)"                                                                                        json:"check_external_id"`
	CheckConclusion  null.String               `gorm:"type:varchar(16)"                                                                                         json:"check_conclusion"`
	SummaryCommentID null.Int                  `gorm:"index"                                                                                                    json:"summary_comment_id"`
	ParentReviewID   null.Int                  `gorm:"index"                                                                                                    json:"parent_review_id"`
	ParentReview     *PRReview                 `gorm:"foreignKey:ParentReviewID;constraint:OnDelete:SET NULL"                                                   json:"parent_review,omitempty"`
	RetryToken       null.String               `gorm:"type:varchar(128);uniqueIndex"                                                                            json:"retry_token"`
	RetryTokenUsedAt null.Time                 `                                                                                                                json:"retry_token_used_at"`
	CreatedAt        *time.Time                `gorm:"autoCreateTime"                                                                                           json:"created_at"`
	UpdatedAt        *time.Time                `gorm:"autoUpdateTime"                                                                                           json:"updated_at"`
	CompletedAt      null.Time                 `                                                                                                                json:"completed_at"`
}
