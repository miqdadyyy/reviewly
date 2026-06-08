# End-to-End PR Review Workflow Design

Date: 2026-06-05

## Goal

Implement an end-to-end workflow that receives VCS pull-request webhooks, reviews active connected repositories with the repository's configured AI connector, posts provider-native inline review comments, posts a final summary comment, and updates provider-native merge-gate checks/statuses.

The workflow covers GitHub, GitLab, and Bitbucket. GitHub uses Checks API, GitLab uses commit statuses, and Bitbucket uses build statuses through a unified VCS abstraction.

## Approved Decisions

- AI connector selection is per connected repository: `connected_repos.ai_connector_id` points to a provider with `Category=ai`.
- The orchestration lives in the existing `review` usecase, not in a new usecase package.
- Webhooks enqueue one PR-level orchestrator job. The worker owns fetch, review, comment posting, summary posting, persistence, and check finalization.
- PR updates resolve/minimize/delete previous Reviewly comments before posting a fresh review.
- Review history is stored in two GORM-managed tables: `pr_reviews` and `pr_review_comments`.
- SQL migrations are not created; the project uses GORM AutoMigrate.
- Comments are batched: all chunks are reviewed first, results are deduplicated, then inline comments and the summary are posted.
- The summary includes counts, grouped findings by severity, file/line links, model, and token usage.
- A merge-gate check fails when any `high` severity finding exists. Infrastructure failures also fail the check.
- On terminal failure, Reviewly posts a failure summary with a unique single-use retry link. Successful retry posts a new summary comment and leaves the failed summary as history.

## Current Codebase Context

Existing code already provides these building blocks:

- GitHub App manifest generation points webhooks to `/api/v1/repos/github-app/webhook`.
- `IVCSService` already supports `VerifyWebhook`, `ParseWebhook`, `GetPullRequest`, `GetChangedFiles`, and `GetFileContent`.
- Provider-specific webhook parsing already normalizes PR opened/updated events for GitHub, GitLab, and Bitbucket.
- `IPRFetcherUsecase.FetchPRDiff` loads connected repo/provider data and returns chunked PR diffs.
- `IReviewUsecase.ReviewDiff` runs the LLM review for one diff chunk and returns parsed comments.
- `connected_repos.status` already marks active repositories with `constant.RepoStatusActive = 200`.

Missing pieces are the webhook route/handler, PR-level orchestration, provider comment/check APIs, per-repo AI connector configuration, persistence models, worker subscription, retry endpoint, and reaper.

## Architecture

```text
VCS provider
  POST /api/v1/repos/<provider>/webhook
    -> HTTP Handler.HandleVCSWebhook
       - read provider path, headers, raw body
       - verify signature via IVCSService
       - parse normalized webhook event
       - delegate parsed event to ReviewUsecase.HandleWebhookEvent
    -> ReviewUsecase.HandleWebhookEvent
       - find matching active connected repo
       - skip if repo is inactive or has no ai_connector_id
       - create provider check/status as queued
       - enqueue PRReviewJob on PubSubTopicPRReview

Worker.HandlePRReview
  -> ReviewUsecase.RunReviewForPR
     1. create pr_reviews row in running state
     2. resolve prior active comments for the PR
     3. update check/status to in_progress
     4. fetch PR diff through IPRFetcherUsecase
     5. call ReviewDiff for each chunk with retry/backoff
     6. batch and dedupe comments
     7. post inline comments and persist pr_review_comments rows
     8. post summary comment and persist it
     9. finalize pr_reviews and provider check/status

GET /api/v1/repos/reviews/retry?token=<token>
  -> ReviewUsecase.RetryReviewForPR
     - consume single-use token
     - enqueue a new PRReviewJob with parent_review_id
```

Handlers remain thin. `ReviewUsecase` owns PR-level orchestration, persistence, dedupe, summary rendering, retry-token issuance, and check/status finalization. `PRFetcherUsecase` and chunk-level `ReviewDiff` remain reusable lower-level operations.

## Data Model

### `connected_repos`

Add:

- `AIConnectorID null.Int` with `gorm` FK/index tags.
- `AIConnector *providerrpm.Provider` with `OnDelete:SET NULL`.

`BulkUpsert` must continue excluding user-controlled fields. It must not overwrite `status` or `ai_connector_id` during provider re-sync.

### `pr_reviews`

One row per review run.

Fields:

- `ID`
- `ConnectedRepoID`
- `ConnectedRepo`
- `PRNumber`
- `HeadSHA`
- `ProviderType`
- `ConnectorID`
- `Connector`
- `Model`
- `PromptTemplate`
- `SystemPrompt`
- `UserPrompt`
- `RawResponse`
- `PromptTokens`
- `CompletionTokens`
- `TotalTokens`
- `Status`: `queued`, `running`, `succeeded`, `failed`, `cancelled`
- `ErrorMessage`
- `CheckExternalID`
- `CheckConclusion`: `success`, `failure`, `cancelled`
- `SummaryCommentID`
- `ParentReviewID`
- `RetryToken`
- `RetryTokenUsedAt`
- `CreatedAt`
- `UpdatedAt`
- `CompletedAt`

Indexes:

- `(connected_repo_id, pr_number, status)`
- `status`
- unique nullable `retry_token`
- idempotency guard for active/running review on `(connected_repo_id, pr_number, head_sha)`. Because this project uses GORM AutoMigrate and supports multiple databases, the repository must enforce this in a transaction even if a database-specific partial unique index is unavailable.

Large audit fields (`user_prompt`, `raw_response`) are capped at 1 MB each, with a truncation marker if exceeded.

### `pr_review_comments`

One row per posted or attempted comment.

Fields:

- `ID`
- `PRReviewID`
- `PRReview`
- `Kind`: `inline` or `summary`
- `ProviderCommentID`
- `ProviderThreadID`
- `ProviderCommentURL`
- `FilePath`
- `Line`
- `Severity`
- `Title`
- `Body`
- `Suggestion`
- `Status`: `active`, `resolved`, `failed_to_post`
- `ResolvedAt`
- `CreatedAt`
- `UpdatedAt`

Indexes:

- `(pr_review_id, kind)`
- `status`
- unique `(pr_review_id, provider_comment_id)`

## Repositories

Add `internal/repository/prreview` with:

```go
type IPRReviewRepository interface {
    CreateReview(ctx context.Context, review *prreviewrpm.PRReview, opts ...repository.Options) error
    UpdateReview(ctx context.Context, review *prreviewrpm.PRReview, opts ...repository.Options) error
    GetReview(ctx context.Context, id int64, opts ...repository.Options) (*prreviewrpm.PRReview, error)
    FindLatestForPR(ctx context.Context, connectedRepoID, prNumber int64, opts ...repository.Options) (*prreviewrpm.PRReview, error)
    FindByRetryToken(ctx context.Context, token string, opts ...repository.Options) (*prreviewrpm.PRReview, error)
    MarkRetryConsumed(ctx context.Context, id int64, opts ...repository.Options) error
    CreateComment(ctx context.Context, comment *prreviewrpm.PRReviewComment, opts ...repository.Options) error
    UpdateCommentStatus(ctx context.Context, id int64, status string, opts ...repository.Options) error
    ListActiveCommentsByReview(ctx context.Context, reviewID int64, opts ...repository.Options) ([]*prreviewrpm.PRReviewComment, error)
    ListActiveCommentsByPR(ctx context.Context, connectedRepoID, prNumber int64, opts ...repository.Options) ([]*prreviewrpm.PRReviewComment, error)
}
```

Implementation follows the existing `BaseRepository` pattern.

## VCS Service Additions

Extend `IVCSService` with provider-native comment and check operations:

```go
PostInlineComment(ctx context.Context, req vcssm.InlineCommentRequest) (vcssm.PostedComment, errors.IError)
PostSummaryComment(ctx context.Context, req vcssm.SummaryCommentRequest) (vcssm.PostedComment, errors.IError)
UpdateComment(ctx context.Context, ref vcssm.CommentRef, body string) errors.IError
ResolveComment(ctx context.Context, ref vcssm.CommentRef) errors.IError
CreateCheck(ctx context.Context, req vcssm.CreateCheckRequest) (vcssm.CheckRef, errors.IError)
UpdateCheck(ctx context.Context, ref vcssm.CheckRef, req vcssm.UpdateCheckRequest) errors.IError
```

New model shapes:

```go
type InlineCommentRequest struct {
    Ref      PullRequestRef
    HeadSHA  string
    FilePath string
    Line     int
    Body     string
}

type SummaryCommentRequest struct {
    Ref  PullRequestRef
    Body string
}

type PostedComment struct {
    ProviderCommentID string
    ProviderThreadID  null.String
    URL               null.String
}

type CommentRef struct {
    Ref               PullRequestRef
    ProviderCommentID string
    ProviderThreadID  null.String
}

type CreateCheckRequest struct {
    Ref     PullRequestRef
    HeadSHA string
    Name    string
    Status  constant.CheckStatus
}

type UpdateCheckRequest struct {
    Status     constant.CheckStatus
    Conclusion null.String
    Title      null.String
    Summary    null.String
}

type CheckRef struct {
    Ref        PullRequestRef
    ExternalID string
}
```

Provider mappings:

- GitHub: Checks API for merge gate, PR review comments for inline findings, issue comments for summary, GraphQL minimize for resolve.
- GitLab: commit statuses for merge gate, MR discussions for inline findings, MR notes for summary, discussion resolve for resolve.
- Bitbucket: build statuses for merge gate, PR comments for inline findings and summary, delete comment for resolve because there is no universal resolved state.

## Review Usecase Additions

Keep existing chunk-level methods:

```go
EnqueueReviewDiff(ctx context.Context, req reviewucm.ReviewDiffRequest) (*reviewucm.EnqueueReviewResponse, errors.IError)
ReviewDiff(ctx context.Context, req reviewucm.ReviewDiffRequest) (*reviewucm.ReviewDiffResponse, errors.IError)
```

Add PR-level orchestration:

```go
HandleWebhookEvent(ctx context.Context, event vcssm.WebhookEvent, providerID int64) errors.IError
EnqueueReviewForPR(ctx context.Context, req reviewucm.PRReviewJob) (*reviewucm.EnqueueReviewResponse, errors.IError)
RunReviewForPR(ctx context.Context, req reviewucm.PRReviewJob) (*reviewucm.PRReviewResult, errors.IError)
RetryReviewForPR(ctx context.Context, token string) (*reviewucm.EnqueueReviewResponse, errors.IError)
```

New review models:

```go
type PRReviewJob struct {
    ConnectedRepoID int64  `json:"connected_repo_id"`
    PRNumber        int64  `json:"pr_number"`
    HeadSHA         string `json:"head_sha"`
    CheckExternalID string `json:"check_external_id,omitempty"`
    ParentReviewID  int64  `json:"parent_review_id,omitempty"`
}

type PRReviewResult struct {
    ReviewID        int64
    Status          string
    CommentsPosted  int
    CheckConclusion string
}
```

The extended `ReviewUsecase` constructor receives:

- provider repository
- connected repo repository
- prompt template repository
- PR review repository
- PR fetcher usecase
- VCS factory
- LLM factory
- PubSub client

## Routes and Workers

Routes under `/api/v1/repos`:

- `POST /github-app/webhook`
- `POST /gitlab/webhook`
- `POST /bitbucket/webhook`
- `GET /reviews/retry?token=...`

Worker subscription:

- `PubSubTopicPRReview = "pr_review_topic"`
- `PubSubChannelPRReview = "pr_review_channel"`
- handler: `HandlePRReview`
- concurrency: 5

Existing `review_diff_topic` remains available for chunk-level review jobs.

## Detailed Data Flow

### Webhook

1. HTTP handler derives provider type from path and reads raw body/headers.
2. Provider is loaded and used to construct `IVCSService`.
3. Webhook signature is verified in the HTTP handler.
4. Payload is parsed to `WebhookEvent` in the HTTP handler.
5. Unsupported events return HTTP 200 and do nothing.
6. Active connected repo is resolved from `WebhookEvent.Ref` and provider ID.
7. Inactive repos and repos with no `ai_connector_id` are skipped with HTTP 200.
8. PR metadata is loaded to get `HeadSHA`.
9. A provider check/status is created as queued by `ReviewUsecase.HandleWebhookEvent`.
10. A PR review job is enqueued with `CheckExternalID` and HTTP returns 202.

### Worker

1. Load connected repo, provider, AI connector, VCS service, and LLM service.
2. Insert `pr_reviews` row in running state.
3. Resolve prior active comments for the same repo/PR.
4. Update check/status to in_progress.
5. Fetch PR diff via `IPRFetcherUsecase.FetchPRDiff`.
6. For each diff chunk, call `ReviewDiff` with up to three transient retries and jittered backoff.
7. Accumulate usage and comments.
8. Dedupe by `sha256(file_path + "|" + line + "|" + lower(title))`; severity preference is high > medium > low.
9. Post inline comments and persist successful or failed posting attempts.
10. Post summary comment and persist it.
11. Finalize check/status: failure if any high finding exists, success otherwise.
12. Finalize `pr_reviews` with status, usage, error, completion time, and check conclusion.

### Failure

Terminal failure occurs when the diff cannot be fetched or every chunk fails. Then:

1. `pr_reviews.status = failed`.
2. `check_conclusion = failure`.
3. Generate a cryptographically random single-use `retry_token`.
4. Post a failure summary with a retry link.
5. Update provider check/status as failed.

Partial chunk failures do not fail the whole review if at least one chunk succeeds. They are shown in the summary footer.

### Retry

`GET /api/v1/repos/reviews/retry?token=...`:

1. Finds an unused retry token.
2. Returns 404 for missing, invalid, or already-used tokens.
3. Atomically marks token consumed.
4. Enqueues a new PR review job with `ParentReviewID` set to the failed review.
5. Returns a small success page or JSON response.

The failed summary remains in the PR. The retry creates a new review row and posts a new summary.

## Comment Templates

### Inline comment

```markdown
**[<SEVERITY>]** <TITLE>

<BODY>

<SUGGESTION_BLOCK>

<!-- reviewly-comment review_id=<REVIEW_ID> kind=inline -->
```

Provider-specific suggestions:

- GitHub: native `suggestion` fenced block.
- GitLab: native suggestion fenced block.
- Bitbucket: plain fenced block.

The HTML marker is audit-only. Comment identity comes from `pr_review_comments.provider_comment_id`.

### Success summary

```markdown
## Reviewly review

**Result:** ✅ <PASS_LABEL>
**Files reviewed:** <FILE_COUNT>
**Findings:** <TOTAL> · 🔴 <HIGH> high · 🟠 <MEDIUM> medium · 🟡 <LOW> low

### Findings

#### 🔴 High (<HIGH>)
- [`<file>:<line>`](<inline_comment_url>) — <title>

#### 🟠 Medium (<MEDIUM>)
- [`<file>:<line>`](<inline_comment_url>) — <title>

#### 🟡 Low (<LOW>)
- [`<file>:<line>`](<inline_comment_url>) — <title>

<FAILED_CHUNKS_FOOTER>

---
<sub>Model: `<MODEL>` · Tokens: <TOTAL_TOKENS> (prompt <PROMPT>, completion <COMPLETION>) · Review #<REVIEW_ID></sub>

<!-- reviewly-summary review_id=<REVIEW_ID> -->
```

Omit empty severity groups. Items whose inline comment failed to post are listed without links.

### Failure summary

```markdown
## Reviewly review

**Result:** ❌ Could not complete

> Error: <ERROR_MESSAGE_TRUNCATED>

[🔁 Retry review](<RETRY_URL>)

<sub>Model: `<MODEL>` · Review #<REVIEW_ID></sub>

<!-- reviewly-summary review_id=<REVIEW_ID> failed=true -->
```

## Check Output

Use stable check/status name `reviewly`.

Rules:

- `success` when review completes and there are no high-severity findings.
- `failure` when review fails or has at least one high-severity finding.

GitHub receives full check output title and markdown summary. GitLab and Bitbucket receive concise status/build descriptions; full details remain in PR comments.

## Error Handling

- Invalid webhook signature: HTTP 401.
- Unsupported event: HTTP 200, no-op.
- Unknown/inactive repo: HTTP 200, no-op.
- Repo with no AI connector: HTTP 200, no-op.
- Check creation failure before enqueue: log and continue.
- Diff fetch failure: terminal failure summary + failed check.
- Single chunk failure: continue and mention skipped chunk in summary.
- All chunks fail: terminal failure summary + failed check.
- Inline comment post failure: persist `failed_to_post`, continue, list finding without link.
- Summary post failure: log and still finalize review/check.
- Final check update failure: log; reaper retries.
- Retry token invalid/used: HTTP 404.

Every handled error is logged with context fields where available: `pr_review_id`, `connected_repo_id`, `pr_number`, and `head_sha`.

## Reaper

Add a cron handler for stale review cleanup:

- Running reviews older than 30 minutes are marked failed and can be retried.
- Terminal reviews with missing check conclusion are retried for check/status finalization.
- After three check-finalization attempts, stop retrying and leave audit state in DB/logs.

## Testing Strategy

Add table-driven tests with testify and generated mocks.

Required coverage:

- PR review repository CRUD, retry-token consumption, active-comment queries.
- GitHub/GitLab/Bitbucket inline comment, summary comment, resolve, create check/status, update check/status HTTP calls.
- Webhook handling for unsupported event, inactive repo, missing AI connector, valid enqueue.
- Worker orchestration happy path with low/medium findings => check success.
- Worker orchestration with high finding => check failure.
- Prior comments are resolved before new comments are posted.
- One chunk failure still succeeds with summary footer.
- All chunks fail creates retry token and failure summary.
- Inline comment post failure creates `failed_to_post` row and summary item without link.
- PubSub redelivery of same running review is a no-op.
- Retry token valid path enqueues new job with parent review ID.
- Retry token reused/invalid path returns `ErrRetryTokenInvalid`.
- HTTP retry endpoint and worker handler unmarshalling/delegation.
- Cron reaper handles stale running reviews and stuck checks.

## Out of Scope

- Frontend UI for selecting `ai_connector_id` per repo.
- Configurable per-repo severity threshold. High severity is fixed as the blocking threshold.
- Retroactive review of historical PRs.
- Provider rate-limit controls beyond transient retry/backoff.
- Internationalized comment templates.
