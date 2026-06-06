# Repository Review Rules Implementation Plan (settings-backed)

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add a per-repository custom review rule, edited from `/web/rules`, that is appended to the default LLM review prompt during pull-request reviews.

**Architecture (REVISED per user direction):** Reuse the existing `settings` table and `ISettingRepository` instead of a new domain. A repository rule is stored as one `Setting` row: `type = "repository_rule"`, `key = "<repository_id>"`, `value = JSON {"content": string, "is_enabled": bool}` (Option B), `metadata = "{}"`. The setting usecase gains `GetRepositoryRule` / `UpsertRepositoryRule`. `ReviewUsecase.AnalyzeSourceCode` loads the rule via `settingRepository` and forwards it through `StartReviewPullRequestPayload.RepositoryRule`; each review method composes the final system prompt (triage prompt untouched).

**Tech Stack:** Go 1.26 · Fiber v3 · GORM · Google Wire · validator v10 · React + TanStack Query.

**Spec:** `docs/superpowers/specs/2026-06-07-repository-review-rules-design.md` (the new-table data-model section is superseded by this settings-backed approach).

---

## Conventions
- Reuse `internal/repository/setting` (`ISettingRepository`) — NO new repository/model/migration/repo-mocks.
- Setting key for a repo rule = repository ID as string (`strconv.FormatInt(id, 10)`).
- Handler validates; usecase enforces business rules. Fiber status constants only.
- `errs` for `errors.IError`, `err` for stdlib; log every handled error with `logger.Errorf`.
- Stage only the files listed per task when committing (working tree has unrelated, user-accepted changes — never `git add -A`/`.`).

---

## Task R1: Constant for repository-rule setting type
**Files:** Modify `internal/constant/setting.go`
- [ ] Add `SettingTypeRepositoryRule SettingType = "repository_rule"` to the const block.
- [ ] `go build ./internal/constant/...` → PASS.
- [ ] Commit only that file: `feat(constant): add repository_rule setting type`

## Task R2: Setting usecase models for repository rule
**Files:** Modify `internal/usecase/setting/models/setting.go`
- [ ] Add `GetRepositoryRuleRequest`, `GetRepositoryRuleResponse`, `UpsertRepositoryRuleRequest`, `UpsertRepositoryRuleResponse`, `RepositoryRuleItem`, and EXPORTED `RepositoryRuleValue{Content string; IsEnabled bool}` (json tags `content`/`is_enabled`). Add `time`/`null` imports only if used.
- [ ] `go build ./internal/usecase/setting/...` → PASS.
- [ ] Commit only that file: `feat(setting): add repository rule request/response models`

## Task R3: Setting usecase methods + error constant
**Files:** Modify `internal/usecase/setting/interface.go`, `internal/usecase/setting/implementation/setting.go`, `internal/pkg/errors/constant.go`, regenerate `internal/usecase/setting/mocks/mock_ISettingUsecase.go`
- [ ] Add `GetRepositoryRule` / `UpsertRepositoryRule` to `ISettingUsecase`.
- [ ] Add `ErrRepositoryRuleEmpty = errors.New("repository rule content is empty")` to errors constant.
- [ ] Implement both methods using `settingRepository.First`/`Upsert` with `type=SettingTypeRepositoryRule`, `key=strconv.FormatInt(repoID,10)`, `value=util.StructToString(RepositoryRuleValue{...})`. Get returns nil rule on `gorm.ErrRecordNotFound`; Upsert rejects empty content with `ErrRepositoryRuleEmpty` (BadRequest).
- [ ] Regenerate setting usecase mock.
- [ ] `go build ./...` + `go test ./internal/usecase/setting/...` → PASS.
- [ ] Commit touched files: `feat(setting): add get/upsert repository rule usecase`

## Task R4: HTTP handlers + route
**Files:** Create `internal/handler/http/repository_rule.go`, create `cmd/http/routes/repository_rule.go`, modify `cmd/cli/runner/http.go`
- [ ] Handlers call `h.settingUsecase.GetRepositoryRule`/`UpsertRepositoryRule` (no new Handler dependency, no Wire change). GET reads `repository_id` query; PUT binds+validates body.
- [ ] `InitRuleRouter` registers `GET /` and `PUT /`; mount `apiV1.Group("/rules")`.
- [ ] `go build ./...` → PASS.
- [ ] Commit: `feat(http): add /api/v1/rules endpoints`

## Task R5: Plumb rule into review pipeline
**Files:** `internal/services/review/models/review.go`, `internal/services/review/implementation/{shared,diff_only,file_by_file,two_pass}.go`, `internal/usecase/review/implementation/review.go`, regenerate Wire.
- [ ] Add `RepositoryRule string` to `StartReviewPullRequestPayload`.
- [ ] Add `composeSystemPrompt(base, rule string) string` to shared.go (returns base unchanged when rule blank; else appends `### Repository-Specific Review Rules` block).
- [ ] Use composer in diff_only, file_by_file, and two_pass DEEP prompt only (leave triage prompt).
- [ ] Add `settingRepository settingrp.ISettingRepository` to `ReviewUsecase` (param + field; already provided by Wire `RepoSet`). In `AnalyzeSourceCode`, load setting by `type=repository_rule`, `key=review.RepositoryID`, unmarshal `RepositoryRuleValue`, use `Content` when `IsEnabled`; pass via payload.
- [ ] `make wire`; `go build ./...`; `go test ./internal/services/review/...` → PASS.
- [ ] Commit: `feat(review): apply repository rule to LLM system prompt`

## Task R6: Tests
**Files:** `internal/services/review/implementation/shared_test.go`, `internal/services/review/implementation/diff_only_test.go`, `internal/usecase/setting/implementation/setting_test.go`
- [ ] composeSystemPrompt: empty/whitespace returns base; set rule appends header+content.
- [ ] diff_only: `payload.RepositoryRule` appears in captured `CompletionRequest.System`.
- [ ] setting usecase: upsert success; empty content → `ErrRepositoryRuleEmpty`; get existing; get missing → nil; repo error wrapped. Table-driven, `[failed-N]` prefixes.
- [ ] `go test ./internal/services/review/... ./internal/usecase/setting/...` → PASS.
- [ ] Commit: `test: cover repository rule usecase and prompt composition`

## Task R7: Frontend wiring
**Files:** `web/src/lib/types.ts`, create `web/src/lib/queries/rules.ts`, `web/src/screens/rules-screen.tsx`, `web/src/App.tsx`
- [ ] Types: `RepositoryRule{repository_id,content,is_enabled}`, `GetRepositoryRuleResponse{rule|null}`, `UpsertRepositoryRuleRequest`, `UpsertRepositoryRuleResponse`.
- [ ] Hooks: `useRepositoryRule(repoId)` → `GET /rules/?repository_id=`, `useUpsertRepositoryRule()` → `PUT /rules/`.
- [ ] Screen: repo selector (via `useRepos`), textarea content, enabled switch, Save; drop mock + `onOpenFlow`. Update App.tsx to `<RulesScreen />` and remove unused rule modal.
- [ ] `npm --prefix web run build` → PASS.
- [ ] Commit: `feat(web): wire rules screen to /api/v1/rules`

## Task R8: Final verification
- [ ] `make wire`, `make lint`, `make cover` → PASS (report unrelated pre-existing failures, don't fix).
- [ ] Optional curl smoke test on `/api/v1/rules/`.

---

## Notes
- No new GORM model, migration, repository, or repository mocks (settings table reused).
- `ErrRepositoryRuleEmpty` is the only new error constant.
- `RepositoryRuleValue` exported from `internal/usecase/setting/models` so both setting and review usecases unmarshal the stored JSON.
