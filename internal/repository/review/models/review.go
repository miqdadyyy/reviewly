package models

import (
	"encoding/json"
	"time"

	"github.com/miqdadyyy/reviewly/internal/constant"
	providerrpm "github.com/miqdadyyy/reviewly/internal/repository/provider/models"
	repositoryrpm "github.com/miqdadyyy/reviewly/internal/repository/repository/models"
	"gopkg.in/guregu/null.v4"
)

func (Review) TableName() string {
	return "reviews"
}

func (ReviewResultItem) TableName() string {
	return "review_result_items"
}

type Review struct {
	ID                  int64                     `gorm:"primaryKey;autoIncrement"                                                       json:"id"`
	RepositoryID        int64                     `gorm:"index:idx_reviews_repository_status,priority:1;not null"                        json:"repository_id"`
	Repository          *repositoryrpm.Repository `gorm:"foreignKey:RepositoryID;constraint:OnDelete:CASCADE"                            json:"repository,omitempty"`
	ReviewMethod        constant.ReviewMethod     `gorm:"type:varchar(32);index;not null"                                                json:"review_method"`
	LLMProviderID       int64                     `gorm:"index;not null"                                                                 json:"llm_provider_id"`
	LLMProvider         *providerrpm.Provider     `gorm:"foreignKey:LLMProviderID;constraint:OnDelete:RESTRICT"                          json:"llm_provider,omitempty"`
	PullRequestRef      json.RawMessage           `gorm:"type:text;not null"                                                             json:"pull_request_ref"`
	PullRequestMetadata json.RawMessage           `gorm:"type:text;not null"                                                             json:"pull_request_metadata"`
	GitCheckRef         json.RawMessage           `gorm:"type:text;not null"                                                             json:"git_check_ref"`
	Status              string                    `gorm:"type:varchar(32);index:idx_reviews_repository_status,priority:2;index;not null" json:"status"`
	ReviewSummary       null.String               `gorm:"type:text"                                                                      json:"review_summary"`
	LLMTotalTokens      int                       `gorm:"not null;default:0"                                                             json:"llm_total_tokens"`
	Metadata            json.RawMessage           `gorm:"type:text;not null"                                                             json:"metadata"`
	ErrorMessage        null.String               `gorm:"type:text"                                                                      json:"error_message"`
	CompletedAt         null.Time                 `                                                                                      json:"completed_at"`
	CreatedAt           *time.Time                `gorm:"autoCreateTime"                                                                 json:"created_at"`
	UpdatedAt           *time.Time                `gorm:"autoUpdateTime"                                                                 json:"updated_at"`
	ResultItems         []*ReviewResultItem       `gorm:"foreignKey:ReviewID;constraint:OnDelete:CASCADE"                                json:"result_items,omitempty"`
}

type ReviewResultItem struct {
	ID                 int64                           `gorm:"primaryKey;autoIncrement"                                                               json:"id"`
	ReviewID           int64                           `gorm:"index:idx_review_result_items_review_status,priority:1;not null"                        json:"review_id"`
	Review             *Review                         `gorm:"foreignKey:ReviewID;constraint:OnDelete:CASCADE"                                        json:"review,omitempty"`
	FilePath           string                          `gorm:"type:varchar(1024);not null"                                                            json:"file_path"`
	Content            string                          `gorm:"type:text;not null"                                                                     json:"content"`
	LineStart          int                             `gorm:"not null;default:0"                                                                     json:"line_start"`
	LineEnd            int                             `gorm:"not null;default:0"                                                                     json:"line_end"`
	Level              constant.ReviewIssueLevel       `gorm:"type:varchar(32);index;not null"                                                        json:"level"`
	ProviderCommentID  null.String                     `gorm:"type:varchar(255);index"                                                                json:"provider_comment_id"`
	ProviderThreadID   null.String                     `gorm:"type:varchar(255)"                                                                      json:"provider_thread_id"`
	ProviderCommentURL null.String                     `gorm:"type:varchar(1024)"                                                                     json:"provider_comment_url"`
	Status             constant.ReviewResultItemStatus `gorm:"type:integer;index:idx_review_result_items_review_status,priority:2;not null;default:1" json:"status"`
	Metadata           json.RawMessage                 `gorm:"type:text;not null"                                                                     json:"metadata"`
	CreatedAt          *time.Time                      `gorm:"autoCreateTime"                                                                         json:"created_at"`
	UpdatedAt          *time.Time                      `gorm:"autoUpdateTime"                                                                         json:"updated_at"`
}

type FindByPayload struct {
	ID           null.Int
	RepositoryID null.Int
	Status       null.String
	Limit        int
	Page         int
}
