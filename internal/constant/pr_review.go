package constant

const (
	PRReviewStatusQueued    = "queued"
	PRReviewStatusRunning   = "running"
	PRReviewStatusSucceeded = "succeeded"
	PRReviewStatusFailed    = "failed"
	PRReviewStatusCancelled = "cancelled"

	PRReviewCommentKindInline  = "inline"
	PRReviewCommentKindSummary = "summary"

	PRReviewCommentStatusActive       = "active"
	PRReviewCommentStatusResolved     = "resolved"
	PRReviewCommentStatusFailedToPost = "failed_to_post"

	PRReviewCheckName = "reviewly"

	PRReviewAuditFieldMaxBytes = 1024 * 1024
	PRReviewInlineBodyMaxBytes = 8 * 1024
	PRReviewRetryTokenBytes    = 32
)
