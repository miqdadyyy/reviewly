package models

import (
	"time"

	"gopkg.in/guregu/null.v4"
)

type PRReviewComment struct {
	ID                 int64       `gorm:"primaryKey;autoIncrement"                                                                                             json:"id"`
	PRReviewID         int64       `gorm:"index:idx_pr_review_comments_review_kind,priority:1;uniqueIndex:idx_pr_review_comments_provider,priority:1;not null"  json:"pr_review_id"`
	PRReview           *PRReview   `gorm:"foreignKey:PRReviewID;constraint:OnDelete:CASCADE"                                                                    json:"pr_review,omitempty"`
	Kind               string      `gorm:"type:varchar(16);index:idx_pr_review_comments_review_kind,priority:2;not null"                                        json:"kind"`
	ProviderCommentID  null.String `gorm:"type:varchar(255);uniqueIndex:idx_pr_review_comments_provider,priority:2"                                             json:"provider_comment_id"`
	ProviderThreadID   null.String `gorm:"type:varchar(255)"                                                                                                    json:"provider_thread_id"`
	ProviderCommentURL null.String `gorm:"type:varchar(1024)"                                                                                                   json:"provider_comment_url"`
	FilePath           null.String `gorm:"type:varchar(1024)"                                                                                                   json:"file_path"`
	Line               null.Int    `json:"line"`
	Severity           null.String `gorm:"type:varchar(16)"                                                                                                     json:"severity"`
	Title              null.String `gorm:"type:varchar(512)"                                                                                                    json:"title"`
	Body               string      `gorm:"type:text;not null"                                                                                                   json:"body"`
	Suggestion         null.String `gorm:"type:text"                                                                                                            json:"suggestion"`
	Status             string      `gorm:"type:varchar(16);index;not null"                                                                                      json:"status"`
	ResolvedAt         null.Time   `json:"resolved_at"`
	CreatedAt          *time.Time  `gorm:"autoCreateTime"                                                                                                       json:"created_at"`
	UpdatedAt          *time.Time  `gorm:"autoUpdateTime"                                                                                                       json:"updated_at"`
}
