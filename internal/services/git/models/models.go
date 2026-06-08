package models

import (
	"time"

	"github.com/miqdadyyy/reviewly/internal/constant"
	"gopkg.in/guregu/null.v4"
)

// PullRequestRef uniquely identifies a pull/merge request across any VCS provider.
//
// Different providers identify the target repository and the PR differently:
//   - GitHub:    Owner + Repo + Number (pull_number)
//   - GitLab:    ProjectID + Number (merge request iid)
//   - Bitbucket: Workspace + Repo + Number (id)
//
// The concrete implementation reads the missing pieces (e.g. project_id,
// workspace, default owner/repo) from its configured provider metadata, so
// callers only need to supply what they actually know from the webhook payload.
type PullRequestRef struct {
	Owner     string // GitHub, Bitbucket
	Repo      string // GitHub, Bitbucket
	ProjectID string // GitLab
	Workspace string // Bitbucket
	// Number is the provider-native PR id: pull_number (GitHub), iid (GitLab), id (Bitbucket).
	Number int64
}

// AccessToken is a short-lived credential used to authenticate API requests.
//
// For GitHub it is the installation access token (expires ~1h). For GitLab and
// Bitbucket it is the long-lived configured token, in which case ExpiresAt is
// zero (never expires within the request lifecycle).
type AccessToken struct {
	Token     string
	ExpiresAt null.Time
}

// IsExpired reports whether the token has passed its expiry time. Tokens with a
// zero ExpiresAt are treated as non-expiring.
func (t AccessToken) IsExpired() bool {
	if !t.ExpiresAt.Valid {
		return false
	}
	return time.Now().After(t.ExpiresAt.Time)
}

// PullRequest is the provider-agnostic representation of a pull/merge request.
type PullRequest struct {
	Number      int64
	Title       string
	Description string
	State       constant.GitPullRequestState

	Author string
	URL    string

	SourceBranch string
	TargetBranch string

	// HeadSHA is the latest commit SHA of the source branch. Used as the {ref}
	// / {commit} when reading file content for the PR head.
	HeadSHA string
	BaseSHA string

	CreatedAt null.Time
	UpdatedAt null.Time
}

// ChangedFile describes a single file changed within a pull request.
type ChangedFile struct {
	// Path is the current path of the file.
	Path string
	// PreviousPath is set when the file was renamed.
	PreviousPath null.String

	ChangeType constant.GitFileChangeType

	Additions int
	Deletions int

	// Patch is the unified diff hunk for this file when available. Some
	// providers (Bitbucket) return one combined diff; in that case the patch
	// for each file is extracted from the combined diff.
	Patch null.String
}

// FileContent is the decoded content of a file at a specific ref/commit.
type FileContent struct {
	Path string
	Ref  string
	// Content is the raw, decoded file bytes.
	Content []byte
	// SHA is the blob SHA of the content when provided by the API.
	SHA null.String
}

// FileContentRef points to a file at a specific revision of a repository.
type FileContentRef struct {
	Owner     string
	Repo      string
	ProjectID string
	Workspace string

	// Path is the repository-relative file path.
	Path string
	// Ref is the branch, tag, or commit SHA to read the file at.
	Ref string
}

// WebhookRequest is the transport-agnostic inbound webhook used for both
// signature verification and event parsing. Headers are lower-cased keys.
type WebhookRequest struct {
	Headers map[string]string
	Body    []byte
}

// WebhookEvent is the normalized result of parsing an inbound VCS webhook.
type WebhookEvent struct {
	Type     constant.GitWebhookEventType
	Provider constant.ProviderType

	// Ref identifies the pull/merge request the event refers to. Populated for
	// pull_request_opened / pull_request_updated events.
	Ref PullRequestRef
}

// InlineCommentRequest is the input for posting a review comment on a specific
// file line within a pull request.
type InlineCommentRequest struct {
	Ref      PullRequestRef
	HeadSHA  string
	FilePath string
	Line     int
	Body     string
}

// SummaryCommentRequest is the input for posting a top-level (non-inline)
// summary comment on a pull request.
type SummaryCommentRequest struct {
	Ref  PullRequestRef
	Body string
}

// PostedComment is the provider-agnostic result of creating a comment.
type PostedComment struct {
	ProviderCommentID string
	ProviderThreadID  null.String
	URL               null.String
}

// CommentRef identifies an existing comment (and optionally its thread) on a
// pull request, used for update and resolve operations.
type CommentRef struct {
	Ref               PullRequestRef
	ProviderCommentID string
	ProviderThreadID  null.String
}

// CreateCheckRequest is the input for creating a new CI/review check run.
type CreateCheckRequest struct {
	Ref     PullRequestRef
	HeadSHA string
	Name    string
	Status  constant.GitCheckStatus
}

// UpdateCheckRequest carries the fields that can be patched on an existing
// check run. Only non-zero / valid null fields should be applied by the
// provider implementation.
type UpdateCheckRequest struct {
	Status     constant.GitCheckStatus
	Conclusion null.String
	Title      null.String
	Summary    null.String
}

// CheckRef identifies a check run that was previously created via
// CreateCheck, using the provider-assigned external ID.
type CheckRef struct {
	Ref        PullRequestRef
	ExternalID string
}
