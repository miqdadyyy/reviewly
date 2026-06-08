# Structured Review Rules per Repository — Design

**Date:** 2026-06-08
**Status:** Approved
**Scope:** Extend the existing per-repository review rule (`/web/rules`, `repository_rule` setting) with three structured controls — **Severity selection**, **Block-check threshold**, and **Ignore file types** — and enforce them in the review pipeline.

## Goal

Today the per-repository review rule stores only free-text `content` plus an `is_enabled` flag, and the merge-gate behavior is hardcoded: any `high` or `critical` finding fails the GitHub check, every finding is surfaced, and no files are skipped by type. We want each repository to additionally configure:

1. **Severities** — which severity levels (`low`, `medium`, `high`, `critical`) the reviewer should report. Findings outside the selected set are not surfaced.
2. **Block threshold** — the minimum severity that fails the merge-gate check (or "never block").
3. **Ignored file types** — extensions / glob patterns whose changed files are skipped before review.

These three settings live alongside the existing `content`/`is_enabled` in the **same** `repository_rule` setting JSON, are edited on the existing `RulesScreen`, and are enforced at three points in the review pipeline.

## Decisions (from brainstorming)

- **Storage:** extend the existing `RepositoryRuleValue` JSON blob in the `settings` table (`type = repository_rule`, `key = <repository_id>`). No new table, no migration. One row per repo, one API (`PUT /api/v1/rules`), one screen.
- **Severity enforcement:** **both prompt + filter.** Inject the selected severities into the LLM system prompt as a hint, AND filter findings after mapping as the source of truth. The filter guarantees correctness regardless of LLM obedience or post-hoc severity assignment (e.g. `two_pass`).
- **Block configuration:** a single ordered **threshold** (`critical` / `high` / `medium` / `low` / `none`). Default `high` reproduces today's "high or critical fails".
- **Block vs severity-filter interaction:** **block respects the severity filter.** The block check evaluates only the findings that survived severity filtering. A severity the user unchecked can never block — "what you don't review can't block."
- **Ignore file types input:** **free-form extensions + globs** (e.g. `.md`, `*.lock`, `vendor/**`), stored as `[]string`, matched against each changed file path before review.
- **Defaults (no migration):** when the new fields are absent (existing rows or unconfigured), apply: all four severities selected, block threshold = `high`, ignored file types = empty. This exactly preserves current behavior; defaults are applied at read time.

## Current Context (ground truth)

> NOTE: The earlier `2026-06-07-repository-review-rules-design.md` proposed a dedicated `repository_rule` GORM table. The **implemented** code instead stores the rule in the generic `settings` table. This design targets the implemented reality.

- **Storage / usecase:** `internal/usecase/setting/implementation/setting.go` — `GetRepositoryRule` / `UpsertRepositoryRule`. Reads/writes a `Setting{Type: SettingTypeRepositoryRule, Key: strconv(repoID), Value: <json RepositoryRuleValue>}` via `settingRepository.First` / `.Upsert`. Uses `util.ParseStringToStruct` / `util.StructToString`.
- **Models:** `internal/usecase/setting/models/setting.go` — `RepositoryRuleValue{Content, IsEnabled}`, `RepositoryRuleItem`, `GetRepositoryRuleResponse{Rule *RepositoryRuleItem}`, `UpsertRepositoryRuleRequest{RepositoryID, Content, IsEnabled null.Bool}`, `UpsertRepositoryRuleResponse`.
- **Handlers / routes:** `internal/handler/http/repository_rule.go`; `cmd/http/routes/repository_rule.go` registers `GET /` and `PUT /` under `/api/v1/rules` (mounted in `cmd/cli/runner/http.go`).
- **Severity constants:** `internal/constant/review.go` — `ReviewIssueLevel` (`pass`/`low`/`medium`/`high`/`critical`), LLM strings (`info`/`warning`/`error`), `ReviewIssueSeverityLevelLabelMap`.
- **Severity mapping seam:** `internal/services/review/implementation/shared.go` — `mapSeverityToLevel(sev)` and `toReviewItems(raw)`. `two_pass.go` overrides level to `critical` post-hoc.
- **Prompt seam:** `composeSystemPrompt(base, rule string)` in `shared.go`; each method (`diff_only.go`, `file_by_file.go`, `two_pass.go`) calls it with `payload.RepositoryRule`.
- **Payload:** `StartReviewPullRequestPayload` in `internal/services/review/models/review.go` already carries `RepositoryRule string`. The rule is loaded once in `ReviewUsecase.AnalyzeSourceCode` via the helper `loadRepositoryRule(ctx, repositoryID) string` (review.go ~L793), which reads the setting, parses `RepositoryRuleValue`, and returns `""` when not found, unparseable, or `IsEnabled == false`. `ReviewUsecase` already holds `settingRepository settingrp.ISettingRepository` (review.go ~L44) — **no new DI is needed.**
- **File loop seam:** every method iterates changed files via `runBoundedParallel(...)`, skipping empty patch / removed / oversized / binary files. There is currently **no** file-type filtering.
- **Block seam:** `internal/usecase/review/implementation/review.go`, `PostAnalyzedSourceCodeResult` (~L462): hardcoded loop sets `conclusion = failure` if any `ResultItem.Level` is `high` or `critical`, then `gitHostService.UpdateCheck`.

## Data Model

Extend `RepositoryRuleValue` and the API models in `internal/usecase/setting/models/setting.go`:

```go
type RepositoryRuleValue struct {
    Content          string                      `json:"content"`
    IsEnabled        bool                        `json:"is_enabled"`
    Severities       []constant.ReviewIssueLevel `json:"severities"`
    BlockThreshold   constant.ReviewIssueLevel   `json:"block_threshold"`
    IgnoredFileTypes []string                    `json:"ignored_file_types"`
}
```

`RepositoryRuleItem` gains the same three fields (returned to the frontend). `UpsertRepositoryRuleRequest` gains:

```go
Severities       []constant.ReviewIssueLevel `json:"severities"        validate:"omitempty,dive,oneof=low medium high critical"`
BlockThreshold   constant.ReviewIssueLevel   `json:"block_threshold"   validate:"omitempty,oneof=low medium high critical none"`
IgnoredFileTypes []string                    `json:"ignored_file_types" validate:"omitempty,dive,min=1,max=100"`
```

`Content` stays `validate:"required"`; `IsEnabled` stays `null.Bool`.

### Defaults & normalization (read time)

A new constant + helper in `internal/constant/review.go`:

```go
const ReviewBlockThresholdNone ReviewIssueLevel = "none"

// ascending rank for threshold comparison; "none"/"pass" rank 0.
var ReviewIssueLevelRank = map[ReviewIssueLevel]int{
    ReviewIssueLevelLow: 1, ReviewIssueLevelMedium: 2,
    ReviewIssueLevelHigh: 3, ReviewIssueLevelCritical: 4,
}

var ReviewAllSeverities = []ReviewIssueLevel{
    ReviewIssueLevelLow, ReviewIssueLevelMedium,
    ReviewIssueLevelHigh, ReviewIssueLevelCritical,
}
```

In `SettingUsecase.GetRepositoryRule` and `UpsertRepositoryRule`, after parsing the stored value, normalize:
- `Severities` empty/nil → `ReviewAllSeverities`.
- `BlockThreshold` empty → `ReviewIssueLevelHigh`.
- `IgnoredFileTypes` nil → `[]string{}`.

This keeps existing rows behaving exactly as today and gives fresh rules sane defaults.

## Backend Behavior — three enforcement points

The rule must reach the review pipeline. `StartReviewPullRequestPayload` already has `RepositoryRule string`; add:

```go
Severities       []constant.ReviewIssueLevel
BlockThreshold   constant.ReviewIssueLevel
IgnoredFileTypes []string
```

**Loading — single source of truth.** Replace the existing `loadRepositoryRule(ctx, repositoryID) string` with a richer helper that returns the full normalized config:

```go
type repositoryRuleConfig struct {
    Content          string // empty when IsEnabled == false (prompt is gated)
    Severities       []constant.ReviewIssueLevel
    BlockThreshold   constant.ReviewIssueLevel
    IgnoredFileTypes []string
}

func (u *ReviewUsecase) loadRepositoryRule(ctx context.Context, repositoryID int64) repositoryRuleConfig
```

Behavior:
- Not found / parse error → return the fully-defaulted config (all severities, `high`, empty ignore, empty content). The review still runs with today's behavior.
- `Content` is included only when `IsEnabled == true` (preserves the current prose-rule gate). **Severities, block threshold, and ignored file types are NOT gated by `IsEnabled`** — they are structural review configuration, applied whenever set. Apply the read-time normalization defaults from the Data Model section.

`AnalyzeSourceCode` calls this helper and copies all four fields into `payload`. `PostAnalyzedSourceCodeResult` calls the **same** helper (the repo ID is on the `Review`) to obtain `BlockThreshold` — no config is threaded through the pubsub message, keeping one source of truth. No new providers; no `make wire` needed unless an unrelated signature changes.

### 1. Severity — prompt hint + result filter

- **Prompt:** extend `composeSystemPrompt` (or add a sibling that the methods call) to append a line listing the selected severities, e.g.:
  `"Only report findings of the following severities: high, critical. Ignore lower-severity issues."`
  Emit this only when `Severities` is a strict subset of all four (no need to nag the LLM when all are selected).
- **Filter (source of truth):** after `toReviewItems` produces items (and after `two_pass` applies its `critical` override), drop any item whose `Level` is not in `Severities`. Implement as a shared helper `filterItemsBySeverity(items, allowed)` in `shared.go`, applied inside each method just before returning the chunk's items — placed **after** any post-hoc level reassignment so `two_pass` criticals are filtered correctly.

### 2. Block threshold

Replace the hardcoded loop in `PostAnalyzedSourceCodeResult`:

```go
conclusion := constant.GitCheckConclusionSuccess
threshold := rule.BlockThreshold // normalized; "none" disables blocking
if threshold != constant.ReviewBlockThresholdNone {
    minRank := constant.ReviewIssueLevelRank[threshold]
    for _, item := range review.ResultItems {
        if constant.ReviewIssueLevelRank[item.Level] >= minRank {
            conclusion = constant.GitCheckConclusionFailure
            break
        }
    }
}
```

Because severity filtering already removed unselected severities before persistence, `review.ResultItems` contains only surfaced findings — so the block check inherently "respects the severity filter." `none` → never fails the check (always `success`).

### 3. Ignore file types

Add a shared helper in `shared.go`:

```go
// shouldIgnoreFile reports whether path matches any ignore pattern.
// A pattern with no '/' and starting with '.' or '*' is treated as an
// extension/basename glob (matched against path.Base); otherwise it is a
// full-path glob. "**" is supported.
func shouldIgnoreFile(filePath string, patterns []string) bool
```

Matching rules:
- Trim/empty patterns are skipped.
- Patterns containing `/` → match against the full file path.
- Patterns without `/` → match against `path.Base(filePath)` (so `.md`, `*.lock`, `*_test.go` work).
- A bare extension like `.md` is normalized to `*.md` (suffix match on basename).
- **`**` (recursive) support:** `doublestar`/`bmatcuk` is **not** currently a dependency. Implement a minimal in-house glob (translate `**` → match-any-including-`/`, `*` → match-any-except-`/`, anchor full match) so **no new dependency is added**. Adding `github.com/bmatcuk/doublestar/v4` is an optional alternative only if the team prefers it — default to the in-house implementation to keep the dependency surface flat.

Apply in each method (`diff_only.go`, `file_by_file.go`, `two_pass.go`, and the no-op planned methods are unaffected) inside the per-file `work` closure passed to `runBoundedParallel`, at the same place empty/removed/binary files are skipped: if `shouldIgnoreFile(f.Path, payload.IgnoredFileTypes)` → return an empty `reviewChunk{}` (skip), with a `log.WithContext(ctx).Warnf("review: skip %s (ignored file type)", f.Path)` for observability.

## Handler / Routes

No new endpoints. `HandleUpsertRepositoryRule` already binds `UpsertRepositoryRuleRequest` and validates via the validator; the new validation tags are picked up automatically. `HandleGetRepositoryRule` returns the extended `RepositoryRuleItem`. Response envelope unchanged.

## Dependency Injection

`PostAnalyzedSourceCodeResult` reads the repository rule through the existing `loadRepositoryRule` helper, which already uses `ReviewUsecase.settingRepository` (`settingrp.ISettingRepository`). No new dependencies are introduced, so `cmd/cli/wire.go` and `wire_gen.go` are unchanged and `make wire` is not required for this feature. (If implementation reveals an unavoidable new provider, add it to the appropriate Wire set and run `make wire`; **never edit `wire_gen.go` by hand.**)

## Frontend

Extend the existing "Review rule" card in `web/src/screens/rules-screen.tsx` (no new screen/route). Below the existing prose `Textarea` and enabled `Switch`, add three labeled blocks:

- **Severities** — four `Checkbox`es (Low / Medium / High / Critical) bound to a `string[]` state (`severities`). Helper text: "Findings outside the selected severities are not reported."
- **Block checks** — a `Select` with options mapping to `block_threshold`:
  - `critical` → "Block on Critical only"
  - `high` → "Block on High and above" (default)
  - `medium` → "Block on Medium and above"
  - `low` → "Block on Low and above"
  - `none` → "Never block"
  Helper text: "Choose the minimum severity that fails the merge-gate check. Only reviewed severities can block."
- **Ignore file types** — a chip/tag input: an `Input` where comma or Enter commits a token rendered as a removable chip; stored as `string[]` (`ignored_file_types`). Helper text: "e.g. `.md`, `*.lock`, `vendor/**`. Matching files are skipped during review."

State, types, and the save mutation:
- `web/src/lib/types.ts` — extend `RepositoryRule`, `GetRepositoryRuleResponse`, `UpsertRepositoryRuleRequest`, `UpsertRepositoryRuleResponse` with `severities: string[]`, `block_threshold: string`, `ignored_file_types: string[]`.
- `web/src/lib/queries/rules.ts` — no signature change; the mutation body just carries the new fields.
- In `RulesScreen`: add `useState` for the three fields; seed them in the load effect (existing rule → use its values; no rule → all severities, `high`, `[]`); include them in `handleSave`'s `mutateAsync` body. `canSave` unchanged (still gated on non-empty content).

## Error Handling

- Handler: validation failure → `fiber.StatusUnprocessableEntity` (existing path). Bad `repository_id` → `fiber.StatusBadRequest` (existing path).
- Usecase: empty content → `errors.ErrRepositoryRuleEmpty` (existing). DB/parse errors → `fiber.StatusInternalServerError`, logged with `logger.Errorf`.
- Pipeline: a malformed stored value or failed re-load in `PostAnalyzedSourceCodeResult` falls back to the normalized defaults (review everything, block on high) rather than failing the review; log the parse error.

## Testing

- **Setting usecase** (`internal/usecase/setting/implementation/setting_test.go`): table-driven, extend existing cases — upsert persists the three new fields; get returns them; read-time defaults applied when fields absent (back-compat); validation boundaries. Failure cases prefixed `[failed-N]`.
- **Shared helpers** (`internal/services/review/implementation/shared_test.go`): unit tests for `filterItemsBySeverity` (subset filtering, all-selected no-op) and `shouldIgnoreFile` (extension, basename glob, `**` path glob, `/`-path glob, empty patterns, non-match).
- **Method services**: extend `diff_only_test.go` / `two_pass_test.go` to assert (a) selected-severity prompt line appears when a subset is configured and is absent when all are selected, (b) ignored files are skipped, (c) filtered-out severities don't appear in returned items.
- **Review usecase** (`internal/usecase/review/implementation/review_test.go`): table-driven block-threshold evaluation — `none` never fails; `high` fails on high/critical only; `low` fails on any; respects that only surfaced (filtered) items are present.
- **Verification:** `make wire` (if DI changed), `make lint`, `make cover` (must keep total ≥ 60%), and `lsp_diagnostics` clean on every changed Go and TS file.

## Out of Scope (YAGNI)

- Per-review-method severity/ignore overrides (config is repo-global).
- Regex file matching (glob only).
- Preset/curated ignore lists in the UI (free-form input only).
- Path-scoped severities or per-directory thresholds.
- Auth/permissions on the rules API (none enforced anywhere yet).
