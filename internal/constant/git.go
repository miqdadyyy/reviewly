package constant

import "time"

type GitPullRequestState string
type GitFileChangeType string
type GitWebhookEventType string
type GitCheckStatus string
type GitCheckConclusion string

const (
	GitOAuthStateTTL = 10 * time.Minute

	GitStatusInactive = 0
	GitStatusActive   = 200

	GitStatePurposeOAuth                = "oauth"
	GithubStatePurposeGithubAppManifest = "github_app_manifest"
	GithubStatePurposeGithubAppInstall  = "github_app_install"

	GitRequestTimeout    = 30 * time.Second
	GitOAuthExpirySkew   = 30 * time.Second
	GitListReposPageSize = 100
	GitListReposPageCap  = 10

	GitHubAPIBaseURL      = "https://api.github.com"
	GitHubAcceptHeader    = "application/vnd.github+json"
	GitHubAPIVersion      = "2022-11-28"
	GitHubJWTExpiry       = 9 * time.Minute
	GitHubSignaturePrefix = "sha256="

	GitLabDefaultBaseURL = "https://gitlab.com"
	GitLabAPIPrefix      = "/api/v4"

	BitbucketAPIBaseURL = "https://api.bitbucket.org/2.0"

	GitPullRequestStateOpen   GitPullRequestState = "open"
	GitPullRequestStateClosed GitPullRequestState = "closed"
	GitPullRequestStateMerged GitPullRequestState = "merged"

	GitFileChangeAdded    GitFileChangeType = "added"
	GitFileChangeModified GitFileChangeType = "modified"
	GitFileChangeRemoved  GitFileChangeType = "removed"
	GitFileChangeRenamed  GitFileChangeType = "renamed"

	// GitWebhookEventPullRequestOpened maps to:
	//   GitHub    pull_request (opened, reopened)
	//   GitLab    merge_request (open)
	//   Bitbucket pullrequest:created
	GitWebhookEventPullRequestOpened GitWebhookEventType = "pull_request_opened"
	// GitWebhookEventPullRequestUpdated maps to:
	//   GitHub    pull_request (synchronize)
	//   GitLab    merge_request (update)
	//   Bitbucket pullrequest:updated
	GitWebhookEventPullRequestUpdated GitWebhookEventType = "pull_request_updated"
	// GitWebhookEventUnsupported is returned for events the service does not handle.
	GitWebhookEventUnsupported GitWebhookEventType = "unsupported"

	GitCheckStatusQueued     GitCheckStatus = "queued"
	GitCheckStatusInProgress GitCheckStatus = "in_progress"
	GitCheckStatusCompleted  GitCheckStatus = "completed"

	GitCheckConclusionSuccess   GitCheckConclusion = "success"
	GitCheckConclusionFailure   GitCheckConclusion = "failure"
	GitCheckConclusionCancelled GitCheckConclusion = "cancelled"
)

var GitCheckTitleMap = map[GitCheckStatus]string{
	GitCheckStatusQueued:     "Review in queue",
	GitCheckStatusInProgress: "Review in progress",
	GitCheckStatusCompleted:  "Review completed",
}

var GitCheckDescriptionMap = map[GitCheckStatus]string{
	GitCheckStatusQueued:     "Review in queue, waiting for service ready",
	GitCheckStatusInProgress: "Reviewly is analyzing this pull request.",
	GitCheckStatusCompleted:  "Review completed",
}
