# End-to-End PR Review Workflow Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build the PR webhook review pipeline that reviews active connected repositories with their configured AI connector, posts inline and summary comments, persists review history, and updates provider merge-gate checks/statuses.

**Architecture:** Extend the existing `review` usecase into the PR-level orchestrator while keeping handlers thin and reusing `IPRFetcherUsecase` plus chunk-level `ReviewDiff`. Add `pr_reviews` and `pr_review_comments` persistence, extend `IVCSService` for comments/checks, wire webhook/retry HTTP routes and a PR-review worker subscription.

**Tech Stack:** Go 1.26, Fiber v3, GORM AutoMigrate, Google Wire, PubSub abstraction, provider-specific REST APIs for GitHub/GitLab/Bitbucket, testify/mockery for tests.

**Commit policy:** This session forbids commits without an explicit user request. Each task has a verification checkpoint instead of a commit step. If the user explicitly asks for commits during execution, commit only the files listed in that task.

---

## File Structure

### Create

- `internal/repository/prreview/interface.go` — repository contract for PR review runs and posted comments.
- `internal/repository/prreview/models/pr_review.go` — GORM model for one review run.
- `internal/repository/prreview/models/pr_review_comment.go` — GORM model for posted/attempted inline and summary comments.
- `internal/repository/prreview/implementation/pr_review.go` — repository implementation using `BaseRepository`.
- `internal/usecase/review/implementation/pr_review.go` — PR-level orchestration methods.
- `internal/usecase/review/implementation/pr_review_templates.go` — markdown rendering, dedupe, retry token helpers, check conclusion helpers.
- `internal/handler/cron/pr_review.go` — stale review/check reaper handler.

### Modify

- `internal/repository/connectedrepo/models/connected_repo.go` — add `AIConnectorID` and preload relation.
- `internal/repository/connectedrepo/implementation/connected_repo.go` — preload `AIConnector`, preserve `ai_connector_id` during sync.
- `internal/pkg/provider/database.go` — AutoMigrate new PR review models.
- `internal/constant/pubsub.go` — add PR review topic/channel.
- `internal/constant/vcs.go` — add check status/conclusion constants.
- `internal/constant/review.go` — add PR review statuses/comments/constants if this file exists; otherwise create `internal/constant/pr_review.go`.
- `internal/pkg/errors/constant.go` — add review orchestration error constants.
- `internal/services/vcs/interface.go` — add comment and check methods.
- `internal/services/vcs/models/models.go` — add comment/check request/response models.
- `internal/services/vcs/implementation/github.go` — implement GitHub comments and Checks API.
- `internal/services/vcs/implementation/gitlab.go` — implement GitLab discussions, notes, and commit statuses.
- `internal/services/vcs/implementation/bitbucket.go` — implement Bitbucket comments and build statuses.
- `internal/usecase/review/interface.go` — add PR-level methods.
- `internal/usecase/review/models/review.go` — add PR review job/result models.
- `internal/usecase/review/implementation/review.go` — extend constructor dependencies, keep chunk review behavior.
- `internal/handler/http/repo.go` — add webhook and retry handlers.
- `cmd/http/routes/repo.go` — add webhook and retry routes.
- `internal/handler/worker/review.go` — add PR review job handler.
- `cmd/cli/runner/worker.go` — subscribe to PR review topic.
- `internal/handler/cron/handler.go` — inject review usecase.
- `cmd/cli/runner/cron.go` — schedule reaper with `cronManager.ScheduleFunc("*/5 * * * *", constant.CronPRReviewReaper, app.CronHandler.HandlePRReviewReaper)`.
- `cmd/cli/wire.go` and generated `cmd/cli/wire_gen.go` — add repository provider and constructor changes.

---

## Task 1: Constants and Models

**Files:**
- Modify: `internal/constant/pubsub.go`
- Modify/Create: `internal/constant/pr_review.go`
- Modify: `internal/constant/vcs.go`
- Modify: `internal/repository/connectedrepo/models/connected_repo.go`
- Create: `internal/repository/prreview/models/pr_review.go`
- Create: `internal/repository/prreview/models/pr_review_comment.go`
- Modify: `internal/pkg/provider/database.go`

- [ ] **Step 1: Add constants**

Create `internal/constant/pr_review.go` if it does not exist:

```go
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
```

Append to `internal/constant/pubsub.go`:

```go
const (
	PubSubTopicPRReview   = "pr_review_topic"
	PubSubChannelPRReview = "pr_review_channel"
)
```

Append to `internal/constant/vcs.go`:

```go
type CheckStatus string
type CheckConclusion string

const (
	CheckStatusQueued     CheckStatus = "queued"
	CheckStatusInProgress CheckStatus = "in_progress"
	CheckStatusCompleted  CheckStatus = "completed"

	CheckConclusionSuccess   CheckConclusion = "success"
	CheckConclusionFailure   CheckConclusion = "failure"
	CheckConclusionCancelled CheckConclusion = "cancelled"
)
```

- [ ] **Step 2: Add per-repo AI connector fields**

Modify `internal/repository/connectedrepo/models/connected_repo.go` inside `ConnectedRepo`:

```go
AIConnectorID null.Int              `gorm:"index" json:"ai_connector_id"`
AIConnector   *providerrpm.Provider `gorm:"foreignKey:AIConnectorID;constraint:OnDelete:SET NULL" json:"ai_connector,omitempty"`
```

Keep the existing `Provider` field unchanged.

- [ ] **Step 3: Create PR review models**

Create `internal/repository/prreview/models/pr_review.go`:

```go
package models

import (
	"time"

	"github.com/miqdadyyy/reviewly/internal/constant"
	connectedreporpm "github.com/miqdadyyy/reviewly/internal/repository/connectedrepo/models"
	providerrpm "github.com/miqdadyyy/reviewly/internal/repository/provider/models"
	"gopkg.in/guregu/null.v4"
)

type PRReview struct {
	ID                int64                               `gorm:"primaryKey;autoIncrement" json:"id"`
	ConnectedRepoID   int64                               `gorm:"index:idx_pr_reviews_repo_pr_status,priority:1;index:idx_pr_reviews_active_key,priority:1;not null" json:"connected_repo_id"`
	ConnectedRepo     *connectedreporpm.ConnectedRepo     `gorm:"foreignKey:ConnectedRepoID;constraint:OnDelete:CASCADE" json:"connected_repo,omitempty"`
	PRNumber          int64                               `gorm:"index:idx_pr_reviews_repo_pr_status,priority:2;index:idx_pr_reviews_active_key,priority:2;not null" json:"pr_number"`
	HeadSHA           string                              `gorm:"type:varchar(128);index:idx_pr_reviews_active_key,priority:3;not null" json:"head_sha"`
	ProviderType      constant.ProviderType               `gorm:"type:varchar(32);not null" json:"provider_type"`
	ConnectorID       int64                               `gorm:"index;not null" json:"connector_id"`
	Connector         *providerrpm.Provider               `gorm:"foreignKey:ConnectorID;constraint:OnDelete:RESTRICT" json:"connector,omitempty"`
	Model             string                              `gorm:"type:varchar(128);not null" json:"model"`
	PromptTemplate    null.String                         `gorm:"type:varchar(255)" json:"prompt_template"`
	SystemPrompt      string                              `gorm:"type:text;not null" json:"system_prompt"`
	UserPrompt        string                              `gorm:"type:text;not null" json:"user_prompt"`
	RawResponse       null.String                         `gorm:"type:text" json:"raw_response"`
	PromptTokens      int                                 `gorm:"not null;default:0" json:"prompt_tokens"`
	CompletionTokens  int                                 `gorm:"not null;default:0" json:"completion_tokens"`
	TotalTokens       int                                 `gorm:"not null;default:0" json:"total_tokens"`
	Status            string                              `gorm:"type:varchar(16);index:idx_pr_reviews_repo_pr_status,priority:3;index;not null" json:"status"`
	ErrorMessage      null.String                         `gorm:"type:text" json:"error_message"`
	CheckExternalID   null.String                         `gorm:"type:varchar(255)" json:"check_external_id"`
	CheckConclusion   null.String                         `gorm:"type:varchar(16)" json:"check_conclusion"`
	SummaryCommentID  null.Int                            `json:"summary_comment_id"`
	ParentReviewID    null.Int                            `gorm:"index" json:"parent_review_id"`
	ParentReview      *PRReview                           `gorm:"foreignKey:ParentReviewID" json:"parent_review,omitempty"`
	RetryToken        null.String                         `gorm:"type:varchar(128);uniqueIndex" json:"retry_token"`
	RetryTokenUsedAt  null.Time                           `json:"retry_token_used_at"`
	CreatedAt         *time.Time                          `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt         *time.Time                          `gorm:"autoUpdateTime" json:"updated_at"`
	CompletedAt       null.Time                           `json:"completed_at"`
}
```

Create `internal/repository/prreview/models/pr_review_comment.go`:

```go
package models

import (
	"time"

	"gopkg.in/guregu/null.v4"
)

type PRReviewComment struct {
	ID                int64        `gorm:"primaryKey;autoIncrement" json:"id"`
	PRReviewID        int64        `gorm:"index:idx_pr_review_comments_review_kind,priority:1;uniqueIndex:idx_pr_review_comments_provider,priority:1;not null" json:"pr_review_id"`
	PRReview          *PRReview    `gorm:"foreignKey:PRReviewID;constraint:OnDelete:CASCADE" json:"pr_review,omitempty"`
	Kind              string       `gorm:"type:varchar(16);index:idx_pr_review_comments_review_kind,priority:2;not null" json:"kind"`
	ProviderCommentID string       `gorm:"type:varchar(255);uniqueIndex:idx_pr_review_comments_provider,priority:2" json:"provider_comment_id"`
	ProviderThreadID  null.String  `gorm:"type:varchar(255)" json:"provider_thread_id"`
	ProviderCommentURL null.String `gorm:"type:varchar(1024)" json:"provider_comment_url"`
	FilePath          null.String  `gorm:"type:varchar(1024)" json:"file_path"`
	Line              null.Int     `json:"line"`
	Severity          null.String  `gorm:"type:varchar(16)" json:"severity"`
	Title             null.String  `gorm:"type:varchar(512)" json:"title"`
	Body              string       `gorm:"type:text;not null" json:"body"`
	Suggestion        null.String  `gorm:"type:text" json:"suggestion"`
	Status            string       `gorm:"type:varchar(16);index;not null" json:"status"`
	ResolvedAt        null.Time    `json:"resolved_at"`
	CreatedAt         *time.Time   `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt         *time.Time   `gorm:"autoUpdateTime" json:"updated_at"`
}
```

- [ ] **Step 4: Register models in AutoMigrate**

Modify imports in `internal/pkg/provider/database.go`:

```go
prreviewrpm "github.com/miqdadyyy/reviewly/internal/repository/prreview/models"
```

Add to `autoMigrate` after `ConnectedRepo`:

```go
&prreviewrpm.PRReview{},
&prreviewrpm.PRReviewComment{},
```

- [ ] **Step 5: Verify Task 1**

Run:

```bash
go test ./internal/repository/connectedrepo/... ./internal/pkg/provider/...
```

Expected: compile succeeds or fails only because repository interfaces for `prreview` do not exist yet. If it fails because of duplicate imports or struct tag syntax, fix those before Task 2.

---

## Task 2: PR Review Repository

**Files:**
- Create: `internal/repository/prreview/interface.go`
- Create: `internal/repository/prreview/implementation/pr_review.go`
- Create: `internal/repository/prreview/implementation/pr_review_test.go`

- [ ] **Step 1: Write repository interface**

Create `internal/repository/prreview/interface.go`:

```go
package prreview

import (
	"context"

	"github.com/miqdadyyy/reviewly/internal/pkg/repository"
	prreviewrpm "github.com/miqdadyyy/reviewly/internal/repository/prreview/models"
)

type IPRReviewRepository interface {
	CreateReview(ctx context.Context, review *prreviewrpm.PRReview, opts ...repository.Options) error
	UpdateReview(ctx context.Context, review *prreviewrpm.PRReview, opts ...repository.Options) error
	GetReview(ctx context.Context, id int64, opts ...repository.Options) (*prreviewrpm.PRReview, error)
	FindLatestForPR(ctx context.Context, connectedRepoID, prNumber int64, opts ...repository.Options) (*prreviewrpm.PRReview, error)
	FindRunningByKey(ctx context.Context, connectedRepoID, prNumber int64, headSHA string, opts ...repository.Options) (*prreviewrpm.PRReview, error)
	FindByRetryToken(ctx context.Context, token string, opts ...repository.Options) (*prreviewrpm.PRReview, error)
	MarkRetryConsumed(ctx context.Context, id int64, opts ...repository.Options) error
	CreateComment(ctx context.Context, comment *prreviewrpm.PRReviewComment, opts ...repository.Options) error
	UpdateCommentStatus(ctx context.Context, id int64, status string, opts ...repository.Options) error
	ListActiveCommentsByReview(ctx context.Context, reviewID int64, opts ...repository.Options) ([]*prreviewrpm.PRReviewComment, error)
	ListActiveCommentsByPR(ctx context.Context, connectedRepoID, prNumber int64, opts ...repository.Options) ([]*prreviewrpm.PRReviewComment, error)
}
```

- [ ] **Step 2: Implement repository**

Create `internal/repository/prreview/implementation/pr_review.go` with methods that use `r.GetDatabaseInstance(opts...)`, `WithContext(ctx)`, `Preload`, and `Order("created_at DESC")`. The active comment query must join `pr_reviews`:

```go
db.Joins("JOIN pr_reviews ON pr_reviews.id = pr_review_comments.pr_review_id").
	Where("pr_reviews.connected_repo_id = ? AND pr_reviews.pr_number = ? AND pr_review_comments.status = ?", connectedRepoID, prNumber, constant.PRReviewCommentStatusActive)
```

`MarkRetryConsumed` must use a conditional update:

```go
result := db.WithContext(ctx).
	Model(&prreviewrpm.PRReview{}).
	Where("id = ? AND retry_token_used_at IS NULL", id).
	Updates(map[string]any{"retry_token_used_at": time.Now(), "retry_token": nil})
if result.Error != nil { return result.Error }
if result.RowsAffected == 0 { return gorm.ErrRecordNotFound }
return nil
```

- [ ] **Step 3: Write repository tests**

Create `internal/repository/prreview/implementation/pr_review_test.go` with an in-memory sqlite database, AutoMigrate for `Provider`, `ConnectedRepo`, `PRReview`, and `PRReviewComment`, then test:

```go
func TestPRReviewRepository_MarkRetryConsumed(t *testing.T) {
	// create review with RetryToken="abc"
	// call MarkRetryConsumed once and assert RetryToken invalid + RetryTokenUsedAt valid
	// call MarkRetryConsumed again and assert gorm.ErrRecordNotFound
}

func TestPRReviewRepository_ListActiveCommentsByPR(t *testing.T) {
	// create two reviews for same git/pr, one active inline comment and one resolved comment
	// assert only the active comment is returned
}
```

- [ ] **Step 4: Verify Task 2**

Run:

```bash
go test ./internal/repository/prreview/...
```

Expected: PASS.

---

## Task 3: VCS Models, Interface, and Compilation Stubs

**Files:**
- Modify: `internal/services/vcs/interface.go`
- Modify: `internal/services/vcs/models/models.go`
- Modify: `internal/services/vcs/implementation/github.go`
- Modify: `internal/services/vcs/implementation/gitlab.go`
- Modify: `internal/services/vcs/implementation/bitbucket.go`

- [ ] **Step 1: Add VCS models**

Append the request/response structs from the design to `internal/services/vcs/models/models.go`, including `URL null.String` on `PostedComment`.

- [ ] **Step 2: Extend IVCSService**

Add these methods to `internal/services/vcs/interface.go`:

```go
PostInlineComment(ctx context.Context, req vcssm.InlineCommentRequest) (out vcssm.PostedComment, err errors.IError)
PostSummaryComment(ctx context.Context, req vcssm.SummaryCommentRequest) (out vcssm.PostedComment, err errors.IError)
UpdateComment(ctx context.Context, ref vcssm.CommentRef, body string) (err errors.IError)
ResolveComment(ctx context.Context, ref vcssm.CommentRef) (err errors.IError)
CreateCheck(ctx context.Context, req vcssm.CreateCheckRequest) (out vcssm.CheckRef, err errors.IError)
UpdateCheck(ctx context.Context, ref vcssm.CheckRef, req vcssm.UpdateCheckRequest) (err errors.IError)
```

- [ ] **Step 3: Add temporary provider methods that return not-implemented errors**

In each provider implementation, add methods with the exact signatures above that log provider type and return `errors.New(fiber.StatusNotImplemented, errors.ErrUnsupportedProviderOperation)`. Add `ErrUnsupportedProviderOperation` in Task 5 if the constant does not exist.

- [ ] **Step 4: Verify Task 3**

Run:

```bash
go test ./internal/services/vcs/...
```

Expected: PASS after stubs compile. Provider behavior tests arrive in Task 4.

---

## Task 4: Provider Comment and Check Implementations

**Files:**
- Modify: `internal/services/vcs/implementation/github.go`
- Modify: `internal/services/vcs/implementation/gitlab.go`
- Modify: `internal/services/vcs/implementation/bitbucket.go`
- Modify tests in matching `*_test.go` files.

- [ ] **Step 1: Write failing tests for GitHub**

Add httptest cases that assert:

- `CreateCheck` sends `POST /repos/{owner}/{repo}/check-runs` with name `reviewly`, `head_sha`, and status.
- `UpdateCheck` sends `PATCH /repos/{owner}/{repo}/check-runs/{id}` with completed/failure output.
- `PostInlineComment` sends `POST /repos/{owner}/{repo}/pulls/{number}/comments` with `commit_id`, `path`, `line`, `side=RIGHT`, `body`.
- `PostSummaryComment` sends `POST /repos/{owner}/{repo}/issues/{number}/comments`.

- [ ] **Step 2: Implement GitHub**

Use existing request helper patterns in `github.go`. Map:

```go
CreateCheckRequest.Status queued|in_progress -> GitHub status queued|in_progress
UpdateCheckRequest.Status completed + Conclusion success|failure -> GitHub status completed + conclusion success|failure
```

Return `PostedComment.URL` from `html_url` if available.

- [ ] **Step 3: Write failing tests for GitLab**

Assert:

- `CreateCheck`/`UpdateCheck` POST commit statuses to `/projects/{projectID}/statuses/{sha}` with `name=reviewly` and state `pending|running|success|failed`.
- `PostInlineComment` posts an MR discussion body and position.
- `PostSummaryComment` posts an MR note.
- `ResolveComment` resolves the discussion id.

- [ ] **Step 4: Implement GitLab**

Map check statuses:

```go
queued -> pending
in_progress -> running
completed + success -> success
completed + failure -> failed
```

Use `PullRequestRef.ProjectID` and `PullRequestRef.Number`.

- [ ] **Step 5: Write failing tests for Bitbucket**

Assert:

- Build status calls hit `/repositories/{workspace}/{repo}/commit/{sha}/statuses/build`.
- `queued|in_progress` maps to `INPROGRESS`, success to `SUCCESSFUL`, failure to `FAILED`.
- Inline and summary comments post to `/repositories/{workspace}/{repo}/pullrequests/{id}/comments`.
- `ResolveComment` deletes the comment id.

- [ ] **Step 6: Implement Bitbucket**

Use `PullRequestRef.Workspace`, `PullRequestRef.Repo`, and `PullRequestRef.Number`. Return provider comment URL when response contains links.

- [ ] **Step 7: Verify Task 4**

Run:

```bash
go test ./internal/services/vcs/...
```

Expected: PASS.

---

## Task 5: Review Usecase Contract and Helpers

**Files:**
- Modify: `internal/usecase/review/interface.go`
- Modify: `internal/usecase/review/models/review.go`
- Modify: `internal/usecase/review/implementation/review.go`
- Create: `internal/usecase/review/implementation/pr_review_templates.go`
- Modify: `internal/pkg/errors/constant.go`

- [ ] **Step 1: Extend errors**

Add error constants:

```go
ErrAIConnectorNotConfigured = errors.New("connected git has no ai connector configured")
ErrPRReviewNotFound         = errors.New("pr review not found")
ErrRetryTokenInvalid        = errors.New("retry token is invalid or already used")
ErrUnsupportedWebhookEvent  = errors.New("webhook event type is not supported")
ErrUnsupportedProviderOperation = errors.New("provider operation is not supported")
```

- [ ] **Step 2: Add review models and interface methods**

Add `PRReviewJob` and `PRReviewResult` exactly as in the design. Add the four PR-level methods to `IReviewUsecase`.

- [ ] **Step 3: Extend ReviewUsecase dependencies**

Modify `ReviewUsecase` struct and `NewReviewUsecase` to include:

```go
connectedRepoRepo connectedreporp.IConnectedRepoRepository
prReviewRepo      prreviewrp.IPRReviewRepository
prFetcherUsecase  prfetcheruc.IPRFetcherUsecase
vcsFactory        vcs.IVCSFactory
```

Keep existing fields unchanged.

- [ ] **Step 4: Add helper functions**

Create `internal/usecase/review/implementation/pr_review_templates.go` with focused helpers:

- `truncateText(text string, max int) string`
- `generateRetryToken() (string, error)` using `crypto/rand` and `base64.RawURLEncoding`
- `normalizeSeverity(severity string) string`
- `hasHighSeverity(comments []reviewucm.ReviewComment) bool`
- `dedupeReviewComments(comments []reviewucm.ReviewComment) []reviewucm.ReviewComment`
- `renderInlineComment(comment reviewucm.ReviewComment, provider constant.ProviderType, reviewID int64) string`
- `renderSuccessSummary(...) string`
- `renderFailureSummary(...) string`

Write tests for `dedupeReviewComments`, `hasHighSeverity`, and `generateRetryToken` before implementing them.

- [ ] **Step 5: Verify Task 5**

Run:

```bash
go test ./internal/usecase/review/...
```

Expected: compile may fail until Task 6 adds method bodies; helper tests must pass once helpers are implemented.

---

## Task 6: Review Orchestration

**Files:**
- Create: `internal/usecase/review/implementation/pr_review.go`
- Create/Modify: `internal/usecase/review/implementation/pr_review_test.go`

- [ ] **Step 1: Write orchestration tests first**

Create table-driven tests for:

- inactive repo returns no job.
- repo without `AIConnectorID` returns no job and logs warning.
- valid webhook enqueues `PRReviewJob`.
- successful review with no high findings finalizes check success.
- high finding finalizes check failure.
- all chunks failing creates retry token and failure summary.
- valid retry token enqueues a new job and consumes token.

- [ ] **Step 2: Implement `HandleWebhookEvent`**

Implementation must:

1. accept only `WebhookEventPullRequestOpened` and `WebhookEventPullRequestUpdated`.
2. find connected repo by provider and ref.
3. require `Status == RepoStatusActive` and `AIConnectorID.Valid`.
4. fetch PR metadata to get `HeadSHA`.
5. create check/status queued.
6. enqueue job with `CheckExternalID`.

- [ ] **Step 3: Implement `EnqueueReviewForPR`**

Publish to `constant.PubSubTopicPRReview` with a random job key. Return `EnqueueReviewResponse` with `Status=constant.ReviewJobStatusQueued` and `ConnectorID` equal to the connected repo AI connector.

- [ ] **Step 4: Implement `RunReviewForPR`**

Break the method into private helpers in the same file to keep each function small:

- `startPRReview`
- `resolvePreviousComments`
- `fetchReviewDiff`
- `reviewDiffChunks`
- `postInlineComments`
- `postSummaryComment`
- `finalizePRReview`
- `failPRReview`

Use `ReviewDiff` for each chunk. Use 3 transient retries with 1s, 4s, 10s backoff.

- [ ] **Step 5: Implement `RetryReviewForPR`**

Find token, verify failed status, consume token atomically, enqueue new job with `ParentReviewID`.

- [ ] **Step 6: Verify Task 6**

Run:

```bash
go test ./internal/usecase/review/...
```

Expected: PASS.

---

## Task 7: HTTP and Worker Transport Wiring

**Files:**
- Modify: `internal/handler/http/repo.go`
- Modify: `cmd/http/routes/repo.go`
- Modify: `internal/handler/worker/review.go`
- Modify: `cmd/cli/runner/worker.go`

- [ ] **Step 1: Add HTTP webhook handler tests**

Test that invalid signatures produce 401, unsupported events produce 200, valid parsed event delegates to `HandleWebhookEvent`, and retry endpoint delegates to `RetryReviewForPR`.

- [ ] **Step 2: Implement `HandleVCSWebhook`**

Use path mapping:

```go
github-app -> constant.ProviderTypeGitHub
bitbucket  -> constant.ProviderTypeBitbucket
```

Read raw body with Fiber body APIs, normalize headers to lower-case keys, load provider, create VCS service, verify webhook, parse event, delegate to review usecase. Return 200 for unsupported event and 202 for enqueued event.

- [ ] **Step 3: Implement `HandleRetryPRReview`**

Read `token`. Empty token returns 400. Invalid token returns 404. Successful enqueue returns HTML for browser accept headers and JSON otherwise.

- [ ] **Step 4: Add routes**

Modify `cmd/http/routes/repo.go`:

```go
router.Post("/github-app/webhook", h.HandleVCSWebhook)
router.Post("/gitlab/webhook", h.HandleVCSWebhook)
router.Post("/bitbucket/webhook", h.HandleVCSWebhook)
router.Get("/reviews/retry", h.HandleRetryPRReview)
```

- [ ] **Step 5: Add worker handler and subscription**

In `internal/handler/worker/review.go`, add `HandlePRReview` that unmarshals `reviewucm.PRReviewJob` and delegates to `RunReviewForPR`.

In `cmd/cli/runner/worker.go`, subscribe to `PubSubTopicPRReview` with group `PubSubChannelPRReview` and concurrency 5.

- [ ] **Step 6: Verify Task 7**

Run:

```bash
go test ./internal/handler/http ./internal/handler/worker ./cmd/http/routes/...
```

Expected: PASS.

---

## Task 8: Cron Reaper

**Files:**
- Modify: `internal/usecase/review/interface.go`
- Modify/Create: `internal/usecase/review/implementation/pr_review.go`
- Modify: `internal/handler/cron/handler.go`
- Create: `internal/handler/cron/pr_review.go`
- Modify: `cmd/cli/runner/cron.go`

- [ ] **Step 1: Add usecase method**

Add to `IReviewUsecase`:

```go
ReapStalePRReviews(ctx context.Context) errors.IError
```

Implement it to mark running reviews older than 30 minutes as failed and retry check finalization for terminal reviews with missing check conclusion.

- [ ] **Step 2: Add cron handler**

Modify `internal/handler/cron/handler.go` to inject `review.IReviewUsecase`. Create `internal/handler/cron/pr_review.go`:

```go
package cron

import "context"

func (h *Handler) HandlePRReviewReaper(ctx context.Context) error {
	if errs := h.reviewUsecase.ReapStalePRReviews(ctx); errs != nil {
		return errs.GetSysMessage()
	}
	return nil
}
```

- [ ] **Step 3: Register schedule**

In `cmd/cli/runner/cron.go`, add this registration after the existing example schedule:

```go
_ = cronManager.ScheduleFunc("*/5 * * * *", constant.CronPRReviewReaper, app.CronHandler.HandlePRReviewReaper)
```

Add `CronPRReviewReaper = "pr_review_reaper"` to the cron constants file used by `constant.CronExample`.

- [ ] **Step 4: Verify Task 8**

Run:

```bash
go test ./internal/handler/cron ./internal/usecase/review/...
```

Expected: PASS.

---

## Task 9: Wire and Generated Mocks

**Files:**
- Modify: `cmd/cli/wire.go`
- Generate: `cmd/cli/wire_gen.go`
- Generate mocks under new/changed interfaces.

- [ ] **Step 1: Wire new repository**

Add import:

```go
prreviewrpi "github.com/miqdadyyy/reviewly/internal/repository/prreview/implementation"
```

Add to `RepoSet`:

```go
prreviewrpi.NewPRReviewRepository,
```

- [ ] **Step 2: Run Wire**

Run:

```bash
make wire
```

Expected: `cmd/cli/wire_gen.go` regenerates and compiles constructor changes.

- [ ] **Step 3: Regenerate mocks**

Use the checked-in `.mockery.yaml` and run:

```bash
mockery
```

This regenerates mocks for:

- `IReviewUsecase`
- `IPRReviewRepository`
- `IVCSService`
- `IConnectedRepoRepository` if test expectations change.

- [ ] **Step 4: Verify Task 9**

Run:

```bash
go test ./cmd/cli ./internal/... 
```

Expected: PASS or only provider API behavior tests fail if provider implementation details are incomplete. Fix before Task 10.

---

## Task 10: End-to-End Verification

**Files:**
- No new files unless tests reveal gaps.

- [ ] **Step 1: Run LSP diagnostics on changed Go directories**

Use `lsp_diagnostics` for:

- `internal/repository/prreview`
- `internal/services/vcs`
- `internal/usecase/review`
- `internal/handler/http`
- `internal/handler/worker`
- `internal/handler/cron`
- `cmd/cli`

Expected: zero errors.

- [ ] **Step 2: Run focused tests**

```bash
go test ./internal/repository/prreview/... ./internal/services/vcs/... ./internal/usecase/review/... ./internal/handler/http ./internal/handler/worker ./internal/handler/cron
```

Expected: PASS.

- [ ] **Step 3: Run all backend tests**

```bash
go test ./...
```

Expected: PASS.

- [ ] **Step 4: Run build**

```bash
go build -v ./cmd/cli
```

Expected: exit code 0. Remove generated local `cli` binary if created.

- [ ] **Step 5: Run lint if installed**

```bash
make lint
```

Expected: exit code 0.

- [ ] **Step 6: Manual smoke test with local payloads**

Start app with local config, then send a signed GitHub pull request `opened` payload to `/api/v1/repos/github-app/webhook`. Verify logs show enqueue, worker processing, check creation, review completion, comments posted, and summary posted. Repeat with an inactive repo and verify no job is enqueued.

---

## Self-Review Checklist

- Spec coverage: per-repo AI connector, webhook, orchestrator worker, review persistence, inline comments, summary comments, retry token, provider checks/statuses, reaper, and AutoMigrate are covered by Tasks 1-10.
- Type consistency: `PRReviewJob.CheckExternalID`, `ProviderCommentURL`, `IPRReviewRepository`, VCS comment/check method names, and review usecase methods match the design spec.
- Execution safety: no SQL migration tasks are present; no commit steps are present because commits require explicit user approval in this session.
