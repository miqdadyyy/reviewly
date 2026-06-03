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
	State       constant.PullRequestState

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

	ChangeType constant.FileChangeType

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
	Type     constant.WebhookEventType
	Provider constant.ProviderType

	// Ref identifies the pull/merge request the event refers to. Populated for
	// pull_request_opened / pull_request_updated events.
	Ref PullRequestRef
}
