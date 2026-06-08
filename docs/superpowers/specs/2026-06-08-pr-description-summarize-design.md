# PR Description Summarize — Design

**Date:** 2026-06-08
**Status:** Approved
**Scope:** Add a per-repository toggle that rewrites pull request descriptions with an AI-generated summary on every review run, preserving existing descriptions below the summary.

## Goal

When `summarize_pr_description` is enabled for a repository, Reviewly generates a concise AI summary of the PR (from title, description, changed files, and diffs) and updates the PR description on the Git provider. The existing user-written description is preserved below the summary. On subsequent review runs (PR updated), the previous AI summary block is replaced with a fresh one.

## Decisions (from brainstorming)

- **Scope:** per-repository, stored in the existing `repository_rule` setting JSON alongside `content`, `severities`, `block_threshold`, `ignored_file_types`.
- **Timing:** every review run (opened or updated). The AI summary is regenerated each time so it stays current as commits change.
- **Failure behavior:** non-blocking. If LLM summary generation or provider description update fails, log a warning and continue the review (comments, checks, summary comment proceed normally).
- **Default:** `false`. Existing repositories are unaffected after upgrade.

## Current Context

- **Repository rule config** (`internal/usecase/setting/models/setting.go`): `RepositoryRuleValue` JSON already stores `content`, `is_enabled`, `severities`, `block_threshold`, `ignored_file_types`.
- **Review flow** (`internal/usecase/review/implementation/review.go`): `AnalyzeSourceCode` loads PR metadata, changed files, and the LLM service. The repository rule config is loaded via `loadRepositoryRule`. This is the natural seam to insert description summarization — after PR/LLM are available, before or alongside analysis.
- **PullRequest model** (`internal/services/git/models/models.go`): `PullRequest.Description` already carries the existing PR body from the provider.
- **Git service interface** (`internal/services/git/interface.go`): has `GetPullRequest`, `PostSummaryComment`, `UpdateComment`, `PostInlineComment`, `UpdateCheck` — but **no** `UpdatePullRequestDescription` method yet.
- **Provider implementations**: GitHub (`PATCH /repos/{owner}/{repo}/pulls/{number}`), GitLab (`PUT /projects/{id}/merge_requests/{iid}`), Bitbucket (`PUT /repositories/{workspace}/{repo}/pullrequests/{id}`) all support updating PR/MR descriptions.
- **LLM service** (`internal/services/llm/interface.go`): `ILLMService.Complete(ctx, CompletionRequest)` returns `CompletionResult` with `Content` string. Reusable for summary generation.
- **Frontend**: `web/src/screens/rules-screen.tsx` already shows per-repository rule controls (severities, block threshold, ignore patterns). The new toggle goes here.

## Data Model

Extend `RepositoryRuleValue`, `RepositoryRuleItem`, and `UpsertRepositoryRuleRequest` in `internal/usecase/setting/models/setting.go`:

```go
SummarizePRDescription bool `json:"summarize_pr_description"`
```

Default at read time: `false` (no normalization needed — Go zero value is correct).

Frontend types (`web/src/lib/types.ts`): add `summarize_pr_description: boolean` to `RepositoryRule` and `UpsertRepositoryRuleRequest`.

## Description Composition

The updated PR description uses HTML comment markers to delimit the AI summary block so it can be identified and replaced on subsequent runs:

```md
<!-- reviewly:ai-summary:start -->
## AI Summary

<generated summary text>

<!-- reviewly:ai-summary:end -->

---

## Original Description

<existing user description with any previous AI summary block stripped>
```

- If the PR had no original description (empty string): omit the "Original Description" section entirely.
- On each run: strip any existing `<!-- reviewly:ai-summary:start -->...<!-- reviewly:ai-summary:end -->` block and the following `---\n\n## Original Description\n\n` header from the current description to recover the original user text, then recompose.

Helper functions in the review usecase or a shared utility:

```go
func stripReviewlySummaryBlock(description string) string
func composePRDescription(aiSummary, originalDescription string) string
```

## LLM Prompt

A dedicated system prompt for description summarization (added to `internal/constant/review.go`):

```go
const ReviewPRDescriptionSummarizeSystemPrompt = "You are a senior software engineer. " +
    "Write a concise pull request description summarizing what this PR does and why. " +
    "Use markdown. Include: a one-line summary, key changes (bulleted), and any notable decisions or risks. " +
    "Keep it under 300 words. Do not include code fences or JSON."

const ReviewPRDescriptionSummarizeUserPromptTemplate = "Summarize this pull request.\n\n" +
    "Title: %s\n\n" +
    "Changed files:\n%s\n\n" +
    "Diff (truncated):\n```diff\n%s\n```"
```

- Input: PR title, list of changed file paths, and a truncated combined diff (capped to avoid token limits — e.g. first 8000 chars of combined patches).
- Max tokens: 800.
- Temperature: 0.2.
- Model: uses the same repository LLM connector already resolved in `AnalyzeSourceCode`.

## Review Flow Integration

In `ReviewUsecase.AnalyzeSourceCode`, after the LLM/Git services are resolved but before or after calling `StartReviewPullRequest`:

```go
if repositoryRule.SummarizePRDescription {
    u.summarizePRDescription(ctx, llmService, gitHostService, pullRequest, pullRequestRef, files)
}
```

The helper `summarizePRDescription` is a private method on `ReviewUsecase`:

1. Build the LLM prompt from PR title, changed file paths, and truncated diffs.
2. Call `llmService.Complete(ctx, req)`.
3. If LLM fails → log warning, return (non-blocking).
4. Strip any existing Reviewly summary block from `pullRequest.Description`.
5. Compose the new description via `composePRDescription(aiSummary, originalDescription)`.
6. Call `gitHostService.UpdatePullRequestDescription(ctx, ref, newDescription)`.
7. If provider update fails → log warning, return (non-blocking).

This runs in the same goroutine as analysis since it's a single LLM call + one API call, and both are fast relative to the full review.

## Git Service — New Method

Add to `IGitService`:

```go
UpdatePullRequestDescription(
    ctx context.Context,
    ref gitsm.PullRequestRef,
    description string,
) (err errors.IError)
```

### Provider implementations:

**GitHub:**
```go
func (s *GithubGitService) UpdatePullRequestDescription(ctx context.Context, ref gitsm.PullRequestRef, description string) errors.IError {
    token, ierr := s.GetAccessToken(ctx)
    if ierr != nil { return ierr }
    owner, repo := s.resolveRepo(ref)
    body := map[string]interface{}{"body": description}
    url := fmt.Sprintf("/repos/%s/%s/pulls/%d", owner, repo, ref.Number)
    r := s.authedReq(token).SetJSON(body)
    return doJSON(ctx, r, "PATCH", url, nil)
}
```

**GitLab:**
```go
func (s *GitlabGitService) UpdatePullRequestDescription(ctx context.Context, ref gitsm.PullRequestRef, description string) errors.IError {
    token, ierr := s.GetAccessToken(ctx)
    if ierr != nil { return ierr }
    body := map[string]interface{}{"description": description}
    endpoint := fmt.Sprintf("/projects/%s/merge_requests/%d", url.PathEscape(ref.ProjectID), ref.Number)
    r := s.authedReqWithToken(token.Token).SetJSON(body)
    return doJSON(ctx, r, http.MethodPut, endpoint, nil)
}
```

**Bitbucket:**
```go
func (s *BitbucketGitService) UpdatePullRequestDescription(ctx context.Context, ref gitsm.PullRequestRef, description string) errors.IError {
    token, ierr := s.GetAccessToken(ctx)
    if ierr != nil { return ierr }
    workspace := firstNonEmpty(ref.Workspace, s.meta.Workspace)
    // Bitbucket requires title in the PATCH body
    body := map[string]interface{}{
        "description": description,
    }
    endpoint := fmt.Sprintf("/repositories/%s/%s/pullrequests/%d", workspace, ref.Repo, ref.Number)
    r := s.authedReqWithToken(token.Token).SetJSON(body)
    return doJSON(ctx, r, http.MethodPut, endpoint, nil)
}
```

## Frontend

In `web/src/screens/rules-screen.tsx`, add a `Switch` below the existing "Ignore file types" section:

- Label: **Rewrite pull request description with AI summary**
- Helper: "When enabled, Reviewly updates the PR description on every review run. Existing text is preserved below the AI summary."
- State: `summarizePRDescription: boolean`, default `false`.
- Seeded from loaded rule; included in the upsert mutation body.

## Handler / Routes

No new endpoints. The existing `PUT /api/v1/rules` accepts the extended `UpsertRepositoryRuleRequest` which already includes the new boolean field via the model extension. Validation: the field is a boolean with a Go zero default — no special validation tag needed.

## Dependency Injection

No new providers. `ReviewUsecase` already has `settingRepository` (for rule config) and creates `gitHostService` + `llmService` per review. The new `UpdatePullRequestDescription` method is on the existing `IGitService` interface, so all three providers implement it and Wire picks it up automatically.

Mock regeneration: `make mock` to update `mock_IGitService.go` with the new method.

## Error Handling

- LLM call failure → `logger.Warnf("failed to generate PR description summary for review %d: %v", review.ID, err)` → continue.
- Provider update failure → `logger.Warnf("failed to update PR description for review %d: %v", review.ID, errs)` → continue.
- Both are intentionally non-blocking: the PR review (comments, check, summary comment) proceeds regardless.

## Testing

- **Setting models**: `summarize_pr_description` persists and round-trips through get/upsert.
- **Description composition**: `stripReviewlySummaryBlock` removes markers correctly; `composePRDescription` produces expected format; handles empty original description; handles already-stripped text.
- **Review usecase**: when enabled, `summarizePRDescription` calls LLM + `UpdatePullRequestDescription`; when disabled, neither is called; on LLM failure, review continues; on provider failure, review continues.
- **Git service**: unit tests for `UpdatePullRequestDescription` on each provider (GitHub/GitLab/Bitbucket) verifying correct HTTP method, URL, and body.
- **Frontend**: build/typecheck passes with new switch field.
- **Verification**: `make mock`, `make wire` (if needed), `make lint`, `make cover`, `make build-web`.

## Out of Scope (YAGNI)

- Global toggle or per-method override (per-repo only).
- Custom summary prompt per repository (uses fixed prompt).
- Summary caching / deduplication across runs.
- Separate LLM model selection for summarization (reuses repo's assigned connector).
- Rate limiting the description update.
