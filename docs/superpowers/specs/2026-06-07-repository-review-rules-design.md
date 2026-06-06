# Repository Review Rules — Design

**Date:** 2026-06-07
**Status:** Approved
**Scope:** Add a per-repository custom review rule that is edited from the `/web/rules` screen and appended to the default LLM review prompt during pull request reviews.

## Goal

Today every LLM review uses a fixed default prompt (`constant.ReviewDefaultSystemPrompt` + `constant.ReviewDefaultUserPromptHeader`). We want each connected repository to optionally carry its own custom review rule text. When a review runs for that repository, the custom rule is appended to the default prompt so reviewers can encode repository-specific expectations (e.g. "always check that Fiber status constants are used, never net/http").

## Decisions

- **Granularity:** One active text rule per repository (1:1 with `repositories`). This matches the user statement "each repository will have its own rule". Multiple/path-scoped rules are explicitly out of scope for v1, but the schema is shaped so they can be added later without breaking the review pipeline.
- **`/web/rules` is a frontend route**, served by the SPA static handler in `cmd/cli/runner/http.go` (`/web/*`). The backend feature is exposed as a JSON API under `/api/v1/rules`, consistent with all other domains (`/api/v1/git`, `/api/v1/setting`, `/api/v1/reviews`). The React `rules-screen.tsx` calls the backend API.
- **Prompt composition happens once per review**, in `ReviewUsecase.AnalyzeSourceCode`, by loading the repository rule and passing it through `StartReviewPullRequestPayload`. Each review method service appends it to the system prompt. This avoids per-file DB lookups and keeps all review methods consistent.
- **Persistence** follows the existing GORM `AutoMigrate` convention (no golang-migrate files), as used for all current models.

## Current Context

- Routes: backend groups live under `/api/v1` in `cmd/cli/runner/http.go`; each domain has an `Init<Domain>Router` in `cmd/http/routes/`. `/web/*` serves the SPA.
- Review flow: webhook → `GitUsecase.ProcessIncomingWebhook` → `ReviewUsecase.ProcessReview` (creates `Review`, publishes `analyze_source_code`) → worker → `ReviewUsecase.AnalyzeSourceCode` → `IReviewMethodService.StartReviewPullRequest`.
- `AnalyzeSourceCode` already loads `review.Repository` (preloaded) and builds `StartReviewPullRequestPayload`. This is the natural seam to inject the rule.
- Prompt constants are in `internal/constant/review.go`. The methods `diff_only`, `file_by_file`, `two_pass` each build `llmsm.CompletionRequest{ System: constant.ReviewDefaultSystemPrompt, ... }`.
- No auth middleware is currently enforced on API routes (consistent with the rest of the app).

## Data Model

New GORM model `internal/repository/repository_rule/models/repository_rule.go`:

```go
type RepositoryRule struct {
    ID           int64                     `gorm:"primaryKey;autoIncrement" json:"id"`
    RepositoryID int64                     `gorm:"uniqueIndex;not null"     json:"repository_id"`
    Repository   *repositoryrpm.Repository `gorm:"foreignKey:RepositoryID;constraint:OnDelete:CASCADE" json:"repository,omitempty"`
    Content      string                    `gorm:"type:text;not null"       json:"content"`
    IsEnabled    bool                      `gorm:"not null;default:true"    json:"is_enabled"`
    CreatedAt    *time.Time                `gorm:"autoCreateTime"           json:"created_at"`
    UpdatedAt    *time.Time                `gorm:"autoUpdateTime"           json:"updated_at"`
}

type FindByPayload struct {
    ID           null.Int
    RepositoryID null.Int
}
```

- `RepositoryID` is uniquely indexed: one rule row per repository.
- `IsEnabled` lets users keep a rule on file but turn it off without deleting it; disabled rules are not appended to prompts.
- Registered in `internal/pkg/provider/database.go` `AutoMigrate(...)`.

## Repository Layer

`internal/repository/repository_rule/`

- `interface.go` — `IRepositoryRuleRepository`:
  - `First(ctx, payload FindByPayload, opts...) (*RepositoryRule, error)`
  - `Upsert(ctx, rule *RepositoryRule, opts...) error` (on conflict by `repository_id`, update `content`, `is_enabled`, `updated_at`)
  - `Delete(ctx, id int64, opts...) error`
- `implementation/repository_rule.go` — embeds `*pkgrepository.BaseRepository`, constructor returns the interface type.

## Usecase Layer

`internal/usecase/repository_rule/`

- `models/repository_rule.go`:
  - `GetRepositoryRuleRequest{ RepositoryID int64 }`
  - `GetRepositoryRuleResponse{ Rule *RepositoryRuleItem }` (nil when none set)
  - `UpsertRepositoryRuleRequest{ RepositoryID int64 \`validate:"required"\`; Content string \`validate:"required"\`; IsEnabled null.Bool }`
  - `UpsertRepositoryRuleResponse{ Rule RepositoryRuleItem }`
  - `RepositoryRuleItem{ ID, RepositoryID int64; Content string; IsEnabled bool; CreatedAt, UpdatedAt *time.Time }`
- `interface.go` — `IRepositoryRuleUsecase` with `GetRepositoryRule` and `UpsertRepositoryRule`.
- `implementation/repository_rule.go`:
  - `UpsertRepositoryRule` validates the repository exists (via existing `IRepository.First`), then upserts. `IsEnabled` defaults to `true` when omitted.
  - `GetRepositoryRule` returns the rule or an empty response when not found (`gorm.ErrRecordNotFound` → nil rule, not an error).
  - Errors returned as `errors.IError`; reusable errors (e.g. `ErrRepositoryRuleNotFound` if needed) added to `internal/pkg/errors/constant.go`. Repository-not-found reuses existing `errors.ErrRepositoryNotFound`.

## Handler + Routes

`internal/handler/http/repository_rule.go` (methods on existing `*Handler`):

- `HandleGetRepositoryRule` — reads `repository_id` query param, calls usecase, renders via `response.New`.
- `HandleUpsertRepositoryRule` — binds body, validates, calls usecase.

The `Handler` struct and `NewHandler` constructor in `internal/handler/http/handler.go` gain a `repositoryRuleUsecase` dependency.

`cmd/http/routes/repository_rule.go`:

```go
func InitRuleRouter(router fiber.Router, h *http.Handler) {
    router.Get("/", h.HandleGetRepositoryRule)   // GET /api/v1/rules?repository_id=123
    router.Put("/", h.HandleUpsertRepositoryRule) // PUT /api/v1/rules
}
```

Registered in `cmd/cli/runner/http.go`:

```go
ruleRouter := apiV1.Group("/rules")
routes.InitRuleRouter(ruleRouter, app.HTTPHandler)
```

Response envelope is the standard `metadata`/`data`/`message` shape via `internal/pkg/response`.

## Prompt Composition

1. **Payload field** — add `RepositoryRule string` to `StartReviewPullRequestPayload` in `internal/services/review/models/review.go`.
2. **Load in usecase** — in `ReviewUsecase.AnalyzeSourceCode`, after the review/repository is loaded, fetch the rule via the new repository (`First` by `RepositoryID = review.RepositoryID`). If present and `IsEnabled`, set `payload.RepositoryRule = rule.Content`. Missing rule → empty string (no behavior change).
   - `ReviewUsecase` gains a `repositoryRuleRepository` dependency.
3. **Compose in services** — add a shared helper in `internal/services/review/implementation/shared.go`:

   ```go
   func composeSystemPrompt(base, rule string) string {
       if strings.TrimSpace(rule) == "" {
           return base
       }
       return base +
           "\n\n### Repository-Specific Review Rules\n" +
           "Strictly enforce the following custom rules for this repository:\n" +
           rule
   }
   ```

   Each review method replaces `System: constant.ReviewDefaultSystemPrompt` with `System: composeSystemPrompt(constant.ReviewDefaultSystemPrompt, payload.RepositoryRule)`. For `two_pass`, only the deep-review system prompt gets the rule; the triage prompt stays unchanged (triage is a one-word classifier and should not be biased by custom rules).

## Dependency Injection

In `cmd/cli/wire.go`:

- `RepoSet` += `repositoryrulerpi.NewRepositoryRuleRepository`
- `UsecaseSet` += `repositoryruleuci.NewRepositoryRuleUsecase`
- `ReviewUsecase` and `Handler` constructors gain the new dependencies (Wire resolves them automatically).
- Run `make wire` to regenerate `wire_gen.go` (never edited by hand).

## Frontend

`web/src/screens/rules-screen.tsx` currently uses mock data. Wire it to the backend:

- Select a connected repository (reuse repository list source already used by the repos screen).
- `GET /api/v1/rules?repository_id=<id>` to load the current rule.
- Textarea for `content` + an enabled toggle; **Save** calls `PUT /api/v1/rules`.

The frontend is served at `/web/rules`; no backend route changes are needed for the screen itself.

## Error Handling

- Handlers: bad `repository_id` → `fiber.StatusBadRequest`; validation failure → `fiber.StatusUnprocessableEntity`.
- Usecase: repository missing → `fiber.StatusNotFound` with `errors.ErrRepositoryNotFound`; DB errors wrapped as `fiber.StatusInternalServerError`. All handled errors logged with `logger.Errorf`.

## Testing

- Repository: covered indirectly; follow existing repo test style if a unit test is added.
- Usecase (`internal/usecase/repository_rule/implementation/repository_rule_test.go`): table-driven with testify + generated mocks, covering: upsert success, repository-not-found, get-existing, get-missing-returns-nil, DB error wrapping. Failure cases prefixed `[failed-N]`.
- Services: extend `diff_only_test.go` (and assert via the existing `llmsm.CompletionRequest` matcher pattern used in `two_pass_test.go`) to confirm `payload.RepositoryRule` appears in the system prompt when set and is absent when empty.
- Verification: `make wire`, `make lint`, `make cover`, plus `lsp_diagnostics` on changed files.

## Out of Scope (v1)

- Multiple rules per repository and path/glob-scoped rules (schema leaves room to add later).
- Reading a rules file from the repository's git contents (rules are stored in Reviewly's DB, edited via UI).
- Auth/permissions on the rules API (none enforced anywhere yet).
