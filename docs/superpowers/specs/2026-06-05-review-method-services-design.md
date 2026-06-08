# Review Method Services — Design

**Date**: 2026-06-05
**Scope**: `internal/services/review/implementation/`
**Status**: Design approved, ready for implementation plan

---

## Goal

Implement the five review method services declared in `internal/constant/review.go` so the existing `IReviewMethodServiceFactory` returns working strategies for:

- `diff_only` — full impl
- `file_by_file` — full impl
- `two_pass` — full impl
- `dependency_aware` — stub with `TODO` (separate future spec)
- `semantic_chunk` — stub with `TODO` (separate future spec)

Each service is selected dynamically by `factory.ForMethod(method)` and loads its own configuration from the global `settings` table at call time.

---

## Non-goals

- Static dependency / call-graph analysis for `dependency_aware` (deferred — needs language-agnostic approach for arbitrary PR repos).
- Embedding service / vector store for `semantic_chunk` (deferred — no embedding infra exists yet).
- Posting comments back to the VCS provider (the caller of `StartReviewPullRequest` owns that).
- Persisting review job status (caller owns the job lifecycle).
- Changing the `IReviewMethodService` interface signature.
- Changing the `ReviewDefaultSystemPrompt` constant.

---

## Contract changes

### 1. `StartReviewPullRequestPayload` (currently empty)

Pre-resolved context is passed in by the caller. Method services never touch provider lookup, project lookup, or job lookup.

```go
// internal/services/review/models/review.go
type StartReviewPullRequestPayload struct {
    // GitProvider is the resolved VCS provider (already authenticated upstream).
    GitProvider *providerrpm.Provider
    // LLMProvider is the resolved LLM provider used for all completions.
    LLMProvider *providerrpm.Provider

    // PullRequest is the PR being reviewed, already fetched by the caller.
    PullRequest *gitsm.PullRequest
    // PullRequestRef points at the PR for any follow-up provider calls.
    PullRequestRef gitsm.PullRequestRef

    // GitService is pre-constructed for the resolved GitProvider (saves a
    // factory call per method invocation, and lets callers control token
    // persistence).
    GitService gitsvc.IGitService
    // LLMService is pre-constructed for the resolved LLMProvider.
    LLMService llmsvc.ILLMService
}

// Import aliases used throughout this design (matches existing project convention):
//   gitsvc  "github.com/miqdadyyy/reviewly/internal/services/git"
//   gitsm   "github.com/miqdadyyy/reviewly/internal/services/git/models"
//   llmsvc  "github.com/miqdadyyy/reviewly/internal/services/llm"
//   llmsm   "github.com/miqdadyyy/reviewly/internal/services/llm/models"
//   settingrp  "github.com/miqdadyyy/reviewly/internal/repository/setting"
//   providerrpm "github.com/miqdadyyy/reviewly/internal/repository/provider/models"
```

The caller (upstream usecase) is responsible for:
- Resolving providers from job/repo metadata.
- Calling `gitFactory.ForProvider(...)` and `llmFactory.ForProvider(...)`.
- Calling `GetPullRequest` once.

Method services consume `payload.GitService` / `payload.LLMService` directly.

### 2. `StartReviewPullRequestResult` (unchanged shape, populated by mapping layer)

```go
type StartReviewPullRequestResult struct {
    Summary string
    Items   []ReviewPullRequestItem
}

type ReviewPullRequestItem struct {
    FilePath  string
    Content   string                    // markdown: **title**\n\nbody\n\n```suggestion\n...\n```
    LineStart int                       // = LLM `line` value
    LineEnd   int                       // = LLM `line` value (single-line for v1)
    Level     constant.ReviewIssueLevel // mapped from LLM `severity`
}
```

### 3. `IReviewMethodService` (unchanged)

```go
StartReviewPullRequest(ctx, payload) (result, error)
```

Methods return plain `error` (matches the existing interface). Internal `errors.IError` may be used inside helpers but is converted at the boundary.

---

## Architecture

```
                  ┌──────────────────────────────────────┐
                  │ ReviewMethodServiceFactory            │
                  │   reviewMethodMap[ReviewMethod] →    │
                  │     IReviewMethodService              │
                  └────────────────┬──────────────────────┘
                                   │ ForMethod(method)
                                   ▼
       ┌───────────────────────────────────────────────────────┐
       │ Concrete service (e.g. TwoPassReviewMethodService)    │
       │                                                       │
       │   ISettingRepository  ──► loadMethodConfig[T]         │
       │   payload.GitService  ──► GetChangedFiles / Content   │
       │   payload.LLMService  ──► Complete (per file / pass)  │
       │   shared.go helpers   ──► parse / map / aggregate     │
       └───────────────────────────────────────────────────────┘
```

### File layout

```
internal/services/review/implementation/
  factory.go            (updated DI wiring)
  shared.go             (NEW — unexported helpers)
  diff_only.go          (full impl + diffOnlyConfig)
  file_by_file.go       (full impl + fileByFileConfig)
  two_pass.go           (full impl + twoPassConfig)
  dependency_aware.go   (stub + clearly-marked TODO)
  semantic_chunk.go     (stub + clearly-marked TODO)
```

### Factory wiring

```go
type ReviewMethodServiceFactory struct {
    reviewMethodMap map[constant.ReviewMethod]reviewsv.IReviewMethodService
    pubSubClient    pubsub.IPubSub
}

func NewReviewMethodFactory(
    pubSubClient pubsub.IPubSub,
    settingRepository settingrp.ISettingRepository,
) reviewsv.IReviewMethodServiceFactory {
    return &ReviewMethodServiceFactory{
        pubSubClient: pubSubClient,
        reviewMethodMap: map[constant.ReviewMethod]reviewsv.IReviewMethodService{
            constant.ReviewMethodDiffOnly:        NewDiffOnlyReviewMethodService(settingRepository),
            constant.ReviewMethodFileByFile:      NewFileByFileReviewMethodService(settingRepository),
            constant.ReviewMethodTwoPass:         NewTwoPassReviewMethodService(settingRepository),
            constant.ReviewMethodDependencyAware: NewDependencyAwareReviewMethodService(settingRepository),
            constant.ReviewMethodSemanticChunk:   NewSemanticChunkReviewMethodService(settingRepository),
        },
    }
}
```

`pubSubClient` stays on the factory for future use (e.g. emitting per-method events) but is not consumed by v1 methods.

The Wire provider set in `cmd/cli/wire.go` gains `settingrp.ISettingRepository` dependency for the factory.

---

## Configuration

### Storage convention

All review-method configuration lives in the existing `settings` table:

- `Type` = `constant.SettingTypeReviewMethod` (`"review_method"`)
- `Key` = the method's string value (`"file_by_file"`, `"diff_only"`, `"two_pass"`, `"dependency_aware"`, `"semantic_chunk"`)
- `Value` = JSON blob holding all knobs for that method

One row per method. Global scope (no per-project/per-repo override in v1 — matches existing `uniqueIndex:idx_settings_type_key` schema).

### Per-method config shapes

```go
// diff_only
type diffOnlyConfig struct {
    Model       string  `json:"model"`         // "" → LLM default
    MaxTokens   int     `json:"max_tokens"`    // 0 → LLMDefaultMaxTokens
    Temperature float64 `json:"temperature"`   // 0 → LLMDefaultTemperature
}

// file_by_file
type fileByFileConfig struct {
    Model            string  `json:"model"`
    MaxTokens        int     `json:"max_tokens"`
    Temperature      float64 `json:"temperature"`
    MaxParallelFiles int     `json:"max_parallel_files"` // 0 → default 5
    MaxFileBytes     int     `json:"max_file_bytes"`     // 0 → default 262144
}

// two_pass
type twoPassConfig struct {
    TriageModel        string  `json:"triage_model"`
    AdvancedModel      string  `json:"advanced_model"`
    TriageMaxTokens    int     `json:"triage_max_tokens"`
    AdvancedMaxTokens  int     `json:"advanced_max_tokens"`
    Temperature        float64 `json:"temperature"`
    MaxParallelFiles   int     `json:"max_parallel_files"` // both passes
    MaxFileBytes       int     `json:"max_file_bytes"`
}
```

### Missing-row behavior

If `settingRepository.First(... Type=review_method, Key=<method>)` returns the GORM `ErrRecordNotFound` sentinel, the method proceeds with the zero-value config. Each numeric field falls back to its documented default. Model fields stay `""`, which routes through `CompletionRequest.ResolvedModel` to the LLM provider's default.

Any other repository error short-circuits the method with a logged error and is returned to the caller.

JSON-unmarshal errors on a present row are treated as fatal: log and return the error. (Better to fail loud than silently apply defaults when the operator clearly set something.)

### Helper

```go
// shared.go
func loadMethodConfig[T any](
    ctx context.Context,
    repo settingrp.ISettingRepository,
    key constant.ReviewMethod,
) (cfg T, err error)
```

Single typed loader used by every service. Returns zero T + nil err on `ErrRecordNotFound`.

---

## Method implementations

### diff_only (Method 2)

```
GetChangedFiles → for each file with non-null Patch → goroutine:
   build prompt (header + file path + patch only)
   LLM.Complete
   parse JSON → items
collect all items → Summary = template ("N issues: H high, M medium, L low")
```

- No full-file fetch.
- Files without a patch are skipped + logged at warning level.
- Goroutines bounded by `max_parallel_files` (default 5) via semaphore channel.

### file_by_file (Method 1)

```
GetChangedFiles → for each file → goroutine:
   if Patch nil → skip
   GetFileContent at PullRequest.HeadSHA
   if len(content) > MaxFileBytes → skip + log (binary / huge)
   build prompt (header + file path + patch + full file)
   LLM.Complete
   parse JSON → items
collect → Summary template
```

- Goroutines bounded by `max_parallel_files`.

### two_pass (Method 4)

```
Pass 1 — Triage  (parallel, TriageModel)
   GetChangedFiles → for each file → goroutine:
      build triage prompt: "Respond ONLY with one of: SKIP|FLAG|CRITICAL"
      LLM.Complete (TriageModel, TriageMaxTokens)
      parse verdict
   collect verdicts

filter files where verdict ∈ {FLAG, CRITICAL}

Pass 2 — Deep review  (parallel, AdvancedModel)
   for each flagged file → goroutine:
      GetFileContent at HeadSHA
      build deep prompt (full file + patch + verdict hint)
      LLM.Complete (AdvancedModel, AdvancedMaxTokens)
      parse JSON → items
      if Pass 1 verdict == CRITICAL → upgrade item Level to ReviewIssueLevelCritical
collect → Summary template (counts include critical bucket)
```

Both passes use goroutines with the same `max_parallel_files` semaphore.

### dependency_aware (stub)

```go
func (r *DependencyAwareReviewMethodService) StartReviewPullRequest(
    ctx context.Context,
    payload reviewsvm.StartReviewPullRequestPayload,
) (reviewsvm.StartReviewPullRequestResult, error) {
    // TODO(reviewly): implement language-agnostic dependency-aware review.
    // See review-method-design.md §Method 3. Requires call-graph / import-graph
    // construction across arbitrary repo languages. Will get its own future
    // spec under docs/superpowers/specs/.
    return reviewsvm.StartReviewPullRequestResult{}, fmt.Errorf("review method dependency_aware: not implemented")
}
```

### semantic_chunk (stub)

```go
func (r *SemanticChunkReviewMethodService) StartReviewPullRequest(
    ctx context.Context,
    payload reviewsvm.StartReviewPullRequestPayload,
) (reviewsvm.StartReviewPullRequestResult, error) {
    // TODO(reviewly): implement semantic chunking + RAG review.
    // See review-method-design.md §Method 5. Requires embedding service and
    // vector store, neither of which exists in this repo yet. Will get its
    // own future spec under docs/superpowers/specs/.
    return reviewsvm.StartReviewPullRequestResult{}, fmt.Errorf("review method semantic_chunk: not implemented")
}
```

Both stub services still take `ISettingRepository` in their constructor so the factory wiring is uniform.

---

## Shared helpers (`shared.go`)

```go
// loadMethodConfig — typed setting fetch with default-on-missing.
func loadMethodConfig[T any](
    ctx context.Context,
    repo settingrp.ISettingRepository,
    key constant.ReviewMethod,
) (T, error)

// parseLLMReviewJSON — parses the {"comments":[...]} envelope emitted by
// ReviewDefaultSystemPrompt. Tolerates leading/trailing whitespace and code
// fences (```json ... ```).
func parseLLMReviewJSON(raw string) (rawReviewComments, error)

// rawReviewComments mirrors the LLM JSON shape.
type rawReviewComments struct {
    Comments []rawReviewComment `json:"comments"`
}
type rawReviewComment struct {
    FilePath   string `json:"file_path"`
    Line       int    `json:"line"`
    Severity   string `json:"severity"`   // info|warning|error
    Title      string `json:"title"`
    Body       string `json:"body"`
    Suggestion string `json:"suggestion"`
}

// mapSeverityToLevel — LLM severity → ReviewIssueLevel.
//   info    → low
//   warning → medium
//   error   → high
//   (anything else) → low
func mapSeverityToLevel(severity string) constant.ReviewIssueLevel

// buildItemContent — markdown content from title/body/suggestion.
func buildItemContent(c rawReviewComment) string

// toReviewItems — full mapping rawReviewComments → []ReviewPullRequestItem.
func toReviewItems(raw rawReviewComments) []reviewsvm.ReviewPullRequestItem

// buildSummaryTemplate — deterministic summary string from item counts.
//   "Found 7 issue(s): 1 critical, 2 high, 3 medium, 1 low."
func buildSummaryTemplate(items []reviewsvm.ReviewPullRequestItem) string

// runBoundedParallel — goroutine fan-out helper.
//   - starts one goroutine per input
//   - bounds concurrency via a semaphore of size `limit` (limit ≤ 0 → unlimited)
//   - honors ctx.Done (each worker checks before doing real work)
//   - errors are NOT fatal: collected, logged, and the partial result kept
// Returns the partial successes and the per-input error map.
func runBoundedParallel[I any, O any](
    ctx context.Context,
    inputs []I,
    limit int,
    work func(ctx context.Context, in I) (O, error),
) (results []O, perInputErrs []error)
```

`runBoundedParallel` is the single place goroutine + WaitGroup + semaphore + mutex live. Every method calls it; no method writes its own concurrency code.

---

## Error handling policy

### Per-method (top-level)

- Setting load errors that are not `ErrRecordNotFound` → log via `log.WithContext(ctx).Errorf(...)` and return.
- `GetChangedFiles` error → log and return.
- All files failed in the parallel stage → return `fmt.Errorf("review %s: all %d files failed", method, n)`.
- ≥1 file succeeded → return success with whatever was produced (best-effort).

### Per-file (inside goroutines)

- File-level errors (missing patch, oversized file, fetch failure, LLM failure, JSON parse failure) are logged at warning/error level and contribute to `perInputErrs`. The file is skipped — no panic, no fatal return.
- Goroutines check `ctx.Err()` before doing real work and exit early on cancellation. Cancellation is *not* counted as a per-file failure.

### LLM contract failures

- Empty `Content` from LLM → log warning, skip file.
- JSON envelope present but `Comments` empty → success with zero items contributed (legitimate "nothing to flag").
- JSON parse failure → log warning with file path + first 200 chars of content, skip file.

---

## Skipped-file rules (full-file methods)

1. `ChangedFile.Patch` is null → skip.
2. `ChangedFile.ChangeType == constant.GitFileChangeRemoved` → skip (no current content to review).
3. `GetFileContent` returns non-nil error → skip + log.
4. `len(content.Content) > cfg.MaxFileBytes` (default 262144) → skip + log "oversized".
5. Binary detection: `bytes.IndexByte(content.Content, 0) >= 0` → skip + log "binary".

`diff_only` only applies rules 1 and 2 (no content fetch).

---

## Logging

Every method:

- `logger := log.WithContext(ctx)`
- `logger.Infof("review %s: start pr=%d files=%d", method, prNumber, fileCount)` at entry
- `logger.Infof("review %s: done items=%d failures=%d", method, len(items), len(perInputErrs))` at exit
- Per-file failures logged inside `runBoundedParallel`'s caller's `work` func (so file path is in scope).

No new logger plumbing — uses the existing `internal/pkg/log` package.

---

## Testing

### Unit tests (one file per service + one for shared helpers)

```
internal/services/review/implementation/
  shared_test.go
  diff_only_test.go
  file_by_file_test.go
  two_pass_test.go
```

Table-driven tests per the project's `repo_test.go` pattern. Mocks needed:

- `internal/repository/setting/mocks` — `ISettingRepository`
- `internal/services/llm/mocks` — `ILLMService` (already exists)
- `internal/services/git/mocks` — `IGitService` (already exists)

`run_in_background` policy + `errors.IError` not relevant here (interface returns plain `error`).

#### shared_test.go cases

- `parseLLMReviewJSON`: clean JSON, fenced JSON, leading prose + JSON, malformed JSON, empty comments.
- `mapSeverityToLevel`: each known severity + an unknown one.
- `buildSummaryTemplate`: 0 items, mixed levels, all-critical.
- `runBoundedParallel`: limit honored, all-success, partial failures, ctx-cancelled mid-flight.
- `loadMethodConfig`: missing row → zero T + nil error; bad JSON → error; happy path.

#### Per-method tests

For each of `diff_only`, `file_by_file`, `two_pass`:

- `[happy]` — all files return parseable JSON → items mapped + Summary populated.
- `[failed-1]` setting repo returns unexpected error → propagated.
- `[failed-2]` `GetChangedFiles` errors → propagated.
- `[partial]` half files fail LLM call → method returns success with partial items.
- `[all-failed]` every file fails → method returns aggregate error.
- `[ctx-cancelled]` ctx cancel before any work → returns ctx.Err() unwrapped.

`two_pass` additionally:

- `[triage-skip]` all files triage SKIP → result has zero items.
- `[critical-upgrade]` Pass 1 returns CRITICAL → item Level is `ReviewIssueLevelCritical` even if Pass 2 said `error`.

### No integration tests in this scope

The end-to-end PR review workflow is owned by its own spec (`2026-06-05-end-to-end-pr-review-workflow-design.md`). This spec ships unit-tested method services only.

### Lint + diagnostics

- `make lint` must pass.
- `lsp_diagnostics` clean on every file in `internal/services/review/`.

---

## Out-of-scope follow-ups (tracked as separate future specs)

1. **`dependency_aware` full implementation** — language-agnostic call-graph + caller discovery for arbitrary PR repos.
2. **`semantic_chunk` full implementation** — embedding provider + vector store + chunking strategy + freshness.
3. **Per-project / per-repo config overrides** — schema change to `settings` to add scope, plus loader fallthrough.
4. **LLM-generated summary** — replacing the deterministic template with an aggregation completion call.
5. **Multi-line review comments** — currently `LineStart == LineEnd`; LLM prompt would need a contract change for ranges.

---

## Acceptance

This spec is implementable when:

- `IReviewMethodService` interface unchanged.
- `StartReviewPullRequestPayload` fields above are added.
- `factory.go` wires `settingRepository` into all five constructors.
- `shared.go` exposes the helpers above with unit tests.
- `diff_only.go`, `file_by_file.go`, `two_pass.go` implement the flows above with unit tests covering happy / partial / all-failed / ctx-cancelled paths.
- `dependency_aware.go`, `semantic_chunk.go` return an explicit "not implemented" error and carry `TODO` comments pointing at future specs.
- `make lint` and `make cover` pass.
