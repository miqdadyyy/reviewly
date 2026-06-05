package constant

import "time"

type PullRequestState string
type FileChangeType string
type WebhookEventType string
type CheckStatus string
type CheckConclusion string

const (
	VCSRequestTimeout    = 30 * time.Second
	VCSOAuthExpirySkew   = 30 * time.Second
	VCSListReposPageSize = 100
	VCSListReposPageCap  = 10

	VCSGitHubAPIBaseURL    = "https://api.github.com"
	VCSGitHubAcceptHeader  = "application/vnd.github+json"
	VCSGitHubAPIVersion    = "2022-11-28"
	VCSGitHubJWTExpiry     = 9 * time.Minute
	VCSGitHubSignaturePfix = "sha256="

	VCSGitLabDefaultBaseURL = "https://gitlab.com"
	VCSGitLabAPIPrefix      = "/api/v4"

	VCSBitbucketAPIBaseURL = "https://api.bitbucket.org/2.0"

	PullRequestStateOpen   PullRequestState = "open"
	PullRequestStateClosed PullRequestState = "closed"
	PullRequestStateMerged PullRequestState = "merged"

	FileChangeAdded    FileChangeType = "added"
	FileChangeModified FileChangeType = "modified"
	FileChangeRemoved  FileChangeType = "removed"
	FileChangeRenamed  FileChangeType = "renamed"

	// WebhookEventPullRequestOpened maps to:
	//   GitHub    pull_request (opened, reopened)
	//   GitLab    merge_request (open)
	//   Bitbucket pullrequest:created
	WebhookEventPullRequestOpened WebhookEventType = "pull_request_opened"
	// WebhookEventPullRequestUpdated maps to:
	//   GitHub    pull_request (synchronize)
	//   GitLab    merge_request (update)
	//   Bitbucket pullrequest:updated
	WebhookEventPullRequestUpdated WebhookEventType = "pull_request_updated"
	// WebhookEventUnsupported is returned for events the service does not handle.
	WebhookEventUnsupported WebhookEventType = "unsupported"

	CheckStatusQueued     CheckStatus = "queued"
	CheckStatusInProgress CheckStatus = "in_progress"
	CheckStatusCompleted  CheckStatus = "completed"

	CheckConclusionSuccess   CheckConclusion = "success"
	CheckConclusionFailure   CheckConclusion = "failure"
	CheckConclusionCancelled CheckConclusion = "cancelled"
)
