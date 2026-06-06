package provider

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	"github.com/miqdadyyy/reviewly/internal/constant"
)

func TestAutoMigrateConvertsLegacyReviewResultItemStatus(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(
		t,
		db.Exec(
			`CREATE TABLE review_result_items (
				id INTEGER PRIMARY KEY AUTOINCREMENT,
				review_id INTEGER NOT NULL,
				file_path TEXT NOT NULL,
				content TEXT NOT NULL,
				line_start INTEGER NOT NULL DEFAULT 0,
				line_end INTEGER NOT NULL DEFAULT 0,
				level TEXT NOT NULL,
				status TEXT NOT NULL,
				metadata TEXT NOT NULL
			)`,
		).Error,
	)
	require.NoError(
		t,
		db.Exec(
			`INSERT INTO review_result_items (review_id, file_path, content, level, status, metadata) VALUES
				(1, 'a.go', 'pending body', 'low', 'pending', '{}'),
				(1, 'b.go', 'posted body', 'medium', 'posted', '{}'),
				(1, 'c.go', 'failed body', 'high', 'failed_to_post', '{}')`,
		).Error,
	)

	autoMigrate(db)

	var statuses []int
	require.NoError(
		t,
		db.Raw(`SELECT status FROM review_result_items ORDER BY id ASC`).Scan(&statuses).Error,
	)
	assert.Equal(t, []int{
		int(constant.ReviewResultItemStatusPending),
		int(constant.ReviewResultItemStatusPosted),
		int(constant.ReviewResultItemStatusFailedToPost),
	}, statuses)
}
