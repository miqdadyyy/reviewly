package models

import "github.com/miqdadyyy/reviewly/internal/constant"

type (
	SeverityCount struct {
		Level constant.ReviewIssueLevel `gorm:"column:level"`
		Count int64                     `gorm:"column:count"`
	}

	DailyReviewCount struct {
		Day   string `gorm:"column:day"`
		Count int64  `gorm:"column:count"`
	}

	RepositoryReviewStat struct {
		RepositoryID int64  `gorm:"column:repository_id"`
		ReviewCount  int64  `gorm:"column:review_count"`
		IssueCount   int64  `gorm:"column:issue_count"`
		LastReviewed string `gorm:"column:last_reviewed"`
	}
)
