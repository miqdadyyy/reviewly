# Structured Review Rules Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add per-repository structured review rules for severity filtering, configurable merge-gate blocking, and ignored file patterns.

**Architecture:** Extend the existing `repository_rule` setting JSON instead of adding tables. Load one normalized repository rule config in the review usecase, pass severity/file-ignore config into review method services, and re-load the same config before finalizing the merge-gate check. Extend the existing `/web/rules` screen with controls that map directly to the new API fields.

**Tech Stack:** Go 1.26, Fiber v3, GORM settings repository, React/Vite/TypeScript, TanStack Query, shadcn/ui.

---

## Files to Modify

- `internal/constant/review.go` — add block threshold sentinel, severity defaults, and severity ranking helpers.
- `internal/usecase/setting/models/setting.go` — extend API/storage structs with `severities`, `block_threshold`, and `ignored_file_types`.
- `internal/usecase/setting/implementation/setting.go` — normalize defaults and persist/read new fields.
- `internal/usecase/review/implementation/review.go` — replace `loadRepositoryRule` with richer config, pass config to review methods, and use configurable block threshold.
- `internal/services/review/models/review.go` — add structured rule fields to `StartReviewPullRequestPayload`.
- `internal/services/review/implementation/shared.go` — add severity prompt, severity filtering, file-ignore matching, and block comparison helpers.
- `internal/services/review/implementation/diff_only.go` — apply file ignore, severity prompt, and severity filtering.
- `internal/services/review/implementation/file_by_file.go` — apply file ignore, severity prompt, and severity filtering.
- `internal/services/review/implementation/two_pass.go` — apply file ignore in triage, severity prompt in deep pass, and severity filtering after critical override.
- `web/src/lib/types.ts` — extend frontend rule types.
- `web/src/screens/rules-screen.tsx` — add checkbox/dropdown/tag input UI and send new fields.

## Task 1: Backend rule model, constants, and normalization

**Files:**
- Modify: `internal/constant/review.go`
- Modify: `internal/usecase/setting/models/setting.go`
- Modify: `internal/usecase/setting/implementation/setting.go`

- [ ] **Step 1: Add review rule constants**

In `internal/constant/review.go`, add `ReviewIssueLevelNone` and helper vars after the existing issue level constants:

```go
ReviewIssueLevelNone ReviewIssueLevel = "none"
```

Then add after the existing maps:

```go
var ReviewAllIssueLevels = []ReviewIssueLevel{
    ReviewIssueLevelLow,
    ReviewIssueLevelMedium,
    ReviewIssueLevelHigh,
    ReviewIssueLevelCritical,
}

var ReviewIssueLevelRankMap = map[ReviewIssueLevel]int{
    ReviewIssueLevelLow:      1,
    ReviewIssueLevelMedium:   2,
    ReviewIssueLevelHigh:     3,
    ReviewIssueLevelCritical: 4,
}
```

- [ ] **Step 2: Extend setting models**

In `internal/usecase/setting/models/setting.go`, replace the repository rule structs with:

```go
UpsertRepositoryRuleRequest struct {
    RepositoryID      int64                       `json:"repository_id"       validate:"required"`
    Content           string                      `json:"content"             validate:"required"`
    IsEnabled         null.Bool                   `json:"is_enabled"`
    Severities        []constant.ReviewIssueLevel `json:"severities"          validate:"omitempty,dive,oneof=low medium high critical"`
    BlockThreshold    constant.ReviewIssueLevel   `json:"block_threshold"     validate:"omitempty,oneof=low medium high critical none"`
    IgnoredFileTypes  []string                    `json:"ignored_file_types"  validate:"omitempty,dive,min=1,max=100"`
}

RepositoryRuleItem struct {
    RepositoryID      int64                       `json:"repository_id"`
    Content           string                      `json:"content"`
    IsEnabled         bool                        `json:"is_enabled"`
    Severities        []constant.ReviewIssueLevel `json:"severities"`
    BlockThreshold    constant.ReviewIssueLevel   `json:"block_threshold"`
    IgnoredFileTypes  []string                    `json:"ignored_file_types"`
}

RepositoryRuleValue struct {
    Content           string                      `json:"content"`
    IsEnabled         bool                        `json:"is_enabled"`
    Severities        []constant.ReviewIssueLevel `json:"severities"`
    BlockThreshold    constant.ReviewIssueLevel   `json:"block_threshold"`
    IgnoredFileTypes  []string                    `json:"ignored_file_types"`
}
```

- [ ] **Step 3: Add normalization helpers**

In `internal/usecase/setting/implementation/setting.go`, add helpers after `repositoryRuleSettingKey`:

```go
func normalizeRepositoryRuleValue(value settingucm.RepositoryRuleValue) settingucm.RepositoryRuleValue {
    if len(value.Severities) == 0 {
        value.Severities = append([]constant.ReviewIssueLevel(nil), constant.ReviewAllIssueLevels...)
    }
    if value.BlockThreshold == "" {
        value.BlockThreshold = constant.ReviewIssueLevelHigh
    }
    if value.IgnoredFileTypes == nil {
        value.IgnoredFileTypes = []string{}
    }
    return value
}

func repositoryRuleItem(repositoryID int64, value settingucm.RepositoryRuleValue) settingucm.RepositoryRuleItem {
    value = normalizeRepositoryRuleValue(value)
    return settingucm.RepositoryRuleItem{
        RepositoryID:      repositoryID,
        Content:           value.Content,
        IsEnabled:         value.IsEnabled,
        Severities:        value.Severities,
        BlockThreshold:    value.BlockThreshold,
        IgnoredFileTypes:  value.IgnoredFileTypes,
    }
}
```

- [ ] **Step 4: Use normalization in Get/Upsert**

In `GetRepositoryRule`, replace the response assignment with:

```go
response.Rule = util.ToPointer(repositoryRuleItem(request.RepositoryID, value))
```

If `util.ToPointer` does not exist, use:

```go
item := repositoryRuleItem(request.RepositoryID, value)
response.Rule = &item
```

In `UpsertRepositoryRule`, build the value with new fields:

```go
value := normalizeRepositoryRuleValue(settingucm.RepositoryRuleValue{
    Content:          request.Content,
    IsEnabled:        isEnabled,
    Severities:       request.Severities,
    BlockThreshold:   request.BlockThreshold,
    IgnoredFileTypes: request.IgnoredFileTypes,
})
```

Then replace response construction with:

```go
response.Rule = repositoryRuleItem(request.RepositoryID, value)
```

- [ ] **Step 5: Run backend package test for settings**

Run: `go test ./internal/usecase/setting/...`

Expected: compile succeeds. Existing tests may need fixture updates if they assert exact JSON/structs.

## Task 2: Shared review helpers

**Files:**
- Modify: `internal/services/review/models/review.go`
- Modify: `internal/services/review/implementation/shared.go`

- [ ] **Step 1: Extend payload**

In `internal/services/review/models/review.go`, add fields after `RepositoryRule string`:

```go
Severities       []constant.ReviewIssueLevel
BlockThreshold   constant.ReviewIssueLevel
IgnoredFileTypes []string
```

- [ ] **Step 2: Add helper imports**

In `shared.go`, add imports:

```go
"path"
"sort"
```

- [ ] **Step 3: Add severity helpers**

In `shared.go`, after `limitReviewItems`, add:

```go
func normalizedSeverities(severities []constant.ReviewIssueLevel) []constant.ReviewIssueLevel {
    if len(severities) == 0 {
        return append([]constant.ReviewIssueLevel(nil), constant.ReviewAllIssueLevels...)
    }
    allowed := make([]constant.ReviewIssueLevel, 0, len(severities))
    seen := map[constant.ReviewIssueLevel]bool{}
    for _, level := range severities {
        if _, ok := constant.ReviewIssueLevelRankMap[level]; !ok {
            continue
        }
        if seen[level] {
            continue
        }
        seen[level] = true
        allowed = append(allowed, level)
    }
    if len(allowed) == 0 {
        return append([]constant.ReviewIssueLevel(nil), constant.ReviewAllIssueLevels...)
    }
    sort.Slice(allowed, func(i, j int) bool {
        return constant.ReviewIssueLevelRankMap[allowed[i]] < constant.ReviewIssueLevelRankMap[allowed[j]]
    })
    return allowed
}

func filterItemsBySeverity(
    items []reviewsvm.ReviewPullRequestItem,
    severities []constant.ReviewIssueLevel,
) []reviewsvm.ReviewPullRequestItem {
    allowedLevels := normalizedSeverities(severities)
    allowed := make(map[constant.ReviewIssueLevel]bool, len(allowedLevels))
    for _, level := range allowedLevels {
        allowed[level] = true
    }
    filtered := make([]reviewsvm.ReviewPullRequestItem, 0, len(items))
    for _, item := range items {
        if allowed[item.Level] {
            filtered = append(filtered, item)
        }
    }
    return filtered
}

func severityPrompt(severities []constant.ReviewIssueLevel) string {
    allowed := normalizedSeverities(severities)
    if len(allowed) == len(constant.ReviewAllIssueLevels) {
        return ""
    }
    labels := make([]string, 0, len(allowed))
    for _, level := range allowed {
        labels = append(labels, string(level))
    }
    return "Only report findings with these severities: " + strings.Join(labels, ", ") + ". Ignore findings outside this selected severity set."
}
```

- [ ] **Step 4: Add system prompt helper**

Replace `composeSystemPrompt(base, rule string)` with:

```go
func composeSystemPrompt(base, rule string, severities ...[]constant.ReviewIssueLevel) string {
    prompt := base
    if severityText := severityPrompt(firstSeveritySet(severities)); severityText != "" {
        prompt += "\n\n### Repository Severity Filter\n" + severityText
    }
    if strings.TrimSpace(rule) == "" {
        return prompt
    }
    return prompt +
        "\n\n### Repository-Specific Review Rules\n" +
        "Strictly enforce the following custom rules for this repository:\n" +
        rule
}

func firstSeveritySet(severities [][]constant.ReviewIssueLevel) []constant.ReviewIssueLevel {
    if len(severities) == 0 {
        return nil
    }
    return severities[0]
}
```

This keeps existing two-argument calls compiling until review methods are updated.

- [ ] **Step 5: Add file ignore helpers**

In `shared.go`, add:

```go
func shouldIgnoreFile(filePath string, patterns []string) bool {
    cleanedPath := strings.TrimPrefix(path.Clean(strings.TrimSpace(filePath)), "./")
    if cleanedPath == "." || cleanedPath == "" {
        return false
    }
    base := path.Base(cleanedPath)
    for _, rawPattern := range patterns {
        pattern := strings.TrimSpace(rawPattern)
        if pattern == "" {
            continue
        }
        target := cleanedPath
        if !strings.Contains(pattern, "/") {
            target = base
            if strings.HasPrefix(pattern, ".") {
                pattern = "*" + pattern
            }
        }
        if globMatch(pattern, target) {
            return true
        }
    }
    return false
}

func globMatch(pattern, value string) bool {
    regexPattern := globToRegexp(pattern)
    matched, err := regexp.MatchString(regexPattern, value)
    return err == nil && matched
}

func globToRegexp(pattern string) string {
    var builder strings.Builder
    builder.WriteString("^")
    for i := 0; i < len(pattern); i++ {
        switch pattern[i] {
        case '*':
            if i+1 < len(pattern) && pattern[i+1] == '*' {
                builder.WriteString(".*")
                i++
                continue
            }
            builder.WriteString("[^/]*")
        case '?':
            builder.WriteString("[^/]")
        default:
            builder.WriteString(regexp.QuoteMeta(string(pattern[i])))
        }
    }
    builder.WriteString("$")
    return builder.String()
}

func shouldFailCheck(level, threshold constant.ReviewIssueLevel) bool {
    if threshold == "" {
        threshold = constant.ReviewIssueLevelHigh
    }
    if threshold == constant.ReviewIssueLevelNone {
        return false
    }
    itemRank, itemOK := constant.ReviewIssueLevelRankMap[level]
    thresholdRank, thresholdOK := constant.ReviewIssueLevelRankMap[threshold]
    return itemOK && thresholdOK && itemRank >= thresholdRank
}
```

- [ ] **Step 6: Run shared package tests**

Run: `go test ./internal/services/review/implementation -run 'Test.*(Severity|Ignore|Prompt|Check)'`

Expected before adding tests: may report no tests; package compiles.

## Task 3: Review pipeline enforcement

**Files:**
- Modify: `internal/usecase/review/implementation/review.go`
- Modify: `internal/services/review/implementation/diff_only.go`
- Modify: `internal/services/review/implementation/file_by_file.go`
- Modify: `internal/services/review/implementation/two_pass.go`

- [ ] **Step 1: Add richer config type in review usecase**

In `review.go`, before `loadRepositoryRule`, add:

```go
type repositoryRuleConfig struct {
    Content          string
    Severities       []constant.ReviewIssueLevel
    BlockThreshold   constant.ReviewIssueLevel
    IgnoredFileTypes []string
}
```

- [ ] **Step 2: Replace `loadRepositoryRule`**

Replace the current `loadRepositoryRule(ctx, repositoryID) string` with:

```go
func (u *ReviewUsecase) loadRepositoryRule(
    ctx context.Context,
    repositoryID int64,
) repositoryRuleConfig {
    logger := log.WithContext(ctx)
    cfg := defaultRepositoryRuleConfig()
    setting, err := u.settingRepository.First(ctx, settingrpm.FindByPayload{
        Type: null.StringFrom(string(constant.SettingTypeRepositoryRule)),
        Key:  null.StringFrom(strconv.FormatInt(repositoryID, 10)),
    })
    if err != nil {
        if !stderrors.Is(err, gorm.ErrRecordNotFound) {
            logger.Errorf("failed to load repository rule for repository %d: %v", repositoryID, err)
        }
        return cfg
    }

    value, parseErr := util.ParseStringToStruct[settingucm.RepositoryRuleValue](setting.Value)
    if parseErr != nil {
        logger.Errorf("failed to parse repository rule for repository %d: %v", repositoryID, parseErr)
        return cfg
    }
    cfg.Severities = value.Severities
    if len(cfg.Severities) == 0 {
        cfg.Severities = append([]constant.ReviewIssueLevel(nil), constant.ReviewAllIssueLevels...)
    }
    cfg.BlockThreshold = value.BlockThreshold
    if cfg.BlockThreshold == "" {
        cfg.BlockThreshold = constant.ReviewIssueLevelHigh
    }
    cfg.IgnoredFileTypes = value.IgnoredFileTypes
    if cfg.IgnoredFileTypes == nil {
        cfg.IgnoredFileTypes = []string{}
    }
    if value.IsEnabled {
        cfg.Content = value.Content
    }
    return cfg
}

func defaultRepositoryRuleConfig() repositoryRuleConfig {
    return repositoryRuleConfig{
        Severities:       append([]constant.ReviewIssueLevel(nil), constant.ReviewAllIssueLevels...),
        BlockThreshold:   constant.ReviewIssueLevelHigh,
        IgnoredFileTypes: []string{},
    }
}
```

- [ ] **Step 3: Pass config in AnalyzeSourceCode**

Before calling `StartReviewPullRequest`, add:

```go
repositoryRule := u.loadRepositoryRule(ctx, review.RepositoryID)
```

Then replace `RepositoryRule: u.loadRepositoryRule(ctx, review.RepositoryID),` with:

```go
RepositoryRule:   repositoryRule.Content,
Severities:       repositoryRule.Severities,
BlockThreshold:   repositoryRule.BlockThreshold,
IgnoredFileTypes: repositoryRule.IgnoredFileTypes,
```

- [ ] **Step 4: Use block threshold in PostAnalyzedSourceCodeResult**

Replace the hardcoded high/critical loop with:

```go
repositoryRule := u.loadRepositoryRule(ctx, review.RepositoryID)
conclusion := constant.GitCheckConclusionSuccess
for _, item := range review.ResultItems {
    if shouldFailCheck(item.Level, repositoryRule.BlockThreshold) {
        conclusion = constant.GitCheckConclusionFailure
        break
    }
}
```

Because `shouldFailCheck` is in the services implementation package, either move it to `internal/constant/review.go` as `ReviewIssueLevelMeetsThreshold`, or duplicate a small unexported helper in `review.go`. Prefer moving to constants:

```go
func ReviewIssueLevelMeetsThreshold(level, threshold ReviewIssueLevel) bool {
    if threshold == "" {
        threshold = ReviewIssueLevelHigh
    }
    if threshold == ReviewIssueLevelNone {
        return false
    }
    itemRank, itemOK := ReviewIssueLevelRankMap[level]
    thresholdRank, thresholdOK := ReviewIssueLevelRankMap[threshold]
    return itemOK && thresholdOK && itemRank >= thresholdRank
}
```

Then call `constant.ReviewIssueLevelMeetsThreshold(...)` from both packages and remove `shouldFailCheck` from `shared.go` if added there.

- [ ] **Step 5: Apply diff-only enforcement**

In `diff_only.go`, inside the per-file closure before patch checks, add:

```go
if shouldIgnoreFile(f.Path, payload.IgnoredFileTypes) {
    log.WithContext(ctx).Warnf("review diff_only: skip %s (ignored file type)", f.Path)
    return reviewChunk{}, nil
}
```

Change `composeSystemPrompt(...payload.RepositoryRule)` to:

```go
composeSystemPrompt(
    constant.ReviewDefaultSystemPrompt,
    payload.RepositoryRule,
    payload.Severities,
)
```

Change returned items to:

```go
Items: filterItemsBySeverity(toReviewItems(parsed), payload.Severities),
```

Update attempted count to exclude ignored files.

- [ ] **Step 6: Apply file-by-file enforcement**

Make the same three changes in `file_by_file.go`: skip ignored files before patch/content fetch, pass `payload.Severities` to `composeSystemPrompt`, and filter `toReviewItems(parsed)`.

- [ ] **Step 7: Apply two-pass enforcement**

In `two_pass.go`, skip ignored files in the triage closure before patch checks:

```go
if shouldIgnoreFile(f.Path, payload.IgnoredFileTypes) {
    log.WithContext(ctx).Warnf("review two_pass: skip %s (ignored file type)", f.Path)
    return triageOutcome{File: f, Verdict: constant.ReviewTriageVerdictSkip}, nil
}
```

Pass `payload.Severities` to the deep-pass `composeSystemPrompt`. After the critical override loop, add:

```go
items = filterItemsBySeverity(items, payload.Severities)
```

- [ ] **Step 8: Run review packages**

Run: `go test ./internal/services/review/... ./internal/usecase/review/...`

Expected: compile succeeds; update tests if mocks assert the old payload shape.

## Task 4: Frontend structured controls

**Files:**
- Modify: `web/src/lib/types.ts`
- Modify: `web/src/screens/rules-screen.tsx`

- [ ] **Step 1: Extend TS types**

In `web/src/lib/types.ts`, add:

```ts
export type ReviewIssueLevel = "low" | "medium" | "high" | "critical"
export type ReviewBlockThreshold = ReviewIssueLevel | "none"
```

Then extend `RepositoryRule` and `UpsertRepositoryRuleRequest`:

```ts
severities: ReviewIssueLevel[]
block_threshold: ReviewBlockThreshold
ignored_file_types: string[]
```

- [ ] **Step 2: Import UI dependencies**

In `rules-screen.tsx`, import `KeyboardEvent` type if needed, `Input`, and `Checkbox`:

```tsx
import { type KeyboardEvent, useEffect, useMemo, useState } from "react"
import { Checkbox } from "@/components/ui/checkbox"
import { Input } from "@/components/ui/input"
import type { ReviewBlockThreshold, ReviewIssueLevel } from "@/lib/types"
```

- [ ] **Step 3: Add constants and state**

Add near the top:

```tsx
const ALL_SEVERITIES: ReviewIssueLevel[] = ["low", "medium", "high", "critical"]

const SEVERITY_OPTIONS: Array<{ value: ReviewIssueLevel; label: string }> = [
  { value: "low", label: "Low" },
  { value: "medium", label: "Medium" },
  { value: "high", label: "High" },
  { value: "critical", label: "Critical" },
]

const BLOCK_THRESHOLD_OPTIONS: Array<{ value: ReviewBlockThreshold; label: string }> = [
  { value: "critical", label: "Block on Critical only" },
  { value: "high", label: "Block on High and above" },
  { value: "medium", label: "Block on Medium and above" },
  { value: "low", label: "Block on Low and above" },
  { value: "none", label: "Never block" },
]
```

Inside component state:

```tsx
const [severities, setSeverities] = useState<ReviewIssueLevel[]>(ALL_SEVERITIES)
const [blockThreshold, setBlockThreshold] = useState<ReviewBlockThreshold>("high")
const [ignoredFileTypes, setIgnoredFileTypes] = useState<string[]>([])
const [ignoredFileTypeInput, setIgnoredFileTypeInput] = useState<string>("")
```

- [ ] **Step 4: Seed state from loaded rule**

In the rule load effect, when `rule` exists, add:

```tsx
setSeverities(rule.severities?.length ? rule.severities : ALL_SEVERITIES)
setBlockThreshold(rule.block_threshold ?? "high")
setIgnoredFileTypes(rule.ignored_file_types ?? [])
setIgnoredFileTypeInput("")
```

In the no-rule branch, add defaults.

- [ ] **Step 5: Save new fields**

In `handleSave`, include:

```tsx
severities,
block_threshold: blockThreshold,
ignored_file_types: ignoredFileTypes,
```

- [ ] **Step 6: Add UI controls**

Add below the enabled switch:

```tsx
<div className="space-y-3 rounded-lg border border-border/80 bg-muted/20 p-4">
  <div>
    <Label className="text-sm font-medium">Severities to review</Label>
    <p className="text-xs text-muted-foreground">Findings outside the selected severities are not reported.</p>
  </div>
  <div className="grid gap-3 sm:grid-cols-2">
    {SEVERITY_OPTIONS.map((option) => (
      <label key={option.value} className="flex items-center gap-2 text-sm">
        <Checkbox
          checked={severities.includes(option.value)}
          onCheckedChange={(checked) => {
            setSeverities((current) =>
              checked
                ? Array.from(new Set([...current, option.value]))
                : current.filter((level) => level !== option.value)
            )
            if (savedAt !== null) setSavedAt(null)
          }}
        />
        {option.label}
      </label>
    ))}
  </div>
</div>
```

Add block threshold select and ignore tags similarly using existing shadcn `Select` and `Input`.

- [ ] **Step 7: Run frontend typecheck/build**

Run: `bun --cwd web run build` (or `make build-web` if Bun is not directly available)

Expected: Vite build succeeds.

## Task 5: Tests and verification

**Files:**
- Modify/Add tests near existing test files as needed.

- [ ] **Step 1: Add focused shared helper tests**

Add tests in `internal/services/review/implementation/shared_test.go` for:
- `filterItemsBySeverity` drops unselected levels.
- `composeSystemPrompt` includes severity text only for a subset.
- `shouldIgnoreFile` matches `.md`, `*.lock`, `vendor/**`, and does not match unrelated paths.
- `constant.ReviewIssueLevelMeetsThreshold` handles `none`, `high`, `low`.

- [ ] **Step 2: Add/adjust setting tests**

Update setting tests to cover new-field persistence and read-time defaults.

- [ ] **Step 3: Run LSP diagnostics**

Run `lsp_diagnostics` on all modified Go/TS files. Expected: zero errors.

- [ ] **Step 4: Run Go tests**

Run: `go test ./internal/usecase/setting/... ./internal/services/review/... ./internal/usecase/review/...`

Expected: pass.

- [ ] **Step 5: Run project verification**

Run: `make cover` and `make build-web`.

Expected: both pass; coverage remains above project threshold.
