# Repository Review Rules Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Add a per-repository custom review rule, edited from `/web/rules`, that is appended to the default LLM review prompt during pull-request reviews.

**Architecture:** New `repository_rule` domain (repository → usecase → handler) exposed as `GET/PUT /api/v1/rules`. `ReviewUsecase.AnalyzeSourceCode` loads the active rule once per review and forwards it via `StartReviewPullRequestPayload.RepositoryRule`. Each review method service composes the final LLM system prompt with a shared helper that appends the rule to `constant.ReviewDefaultSystemPrompt` (triage prompt untouched).

**Tech Stack:** Go 1.26 · Fiber v3 · GORM (Postgres/SQLite, AutoMigrate) · Google Wire · go-playground/validator v10 · React + TanStack Query + axios.

**Spec:** `docs/superpowers/specs/2026-06-07-repository-review-rules-design.md`

---

## File Plan

Create:

- `internal/repository/repository_rule/models/repository_rule.go`
- `internal/repository/repository_rule/interface.go`
- `internal/repository/repository_rule/implementation/repository_rule.go`
- `internal/repository/repository_rule/implementation/repository_rule_test.go`
- `internal/usecase/repository_rule/models/repository_rule.go`
- `internal/usecase/repository_rule/interface.go`
- `internal/usecase/repository_rule/implementation/repository_rule.go`
- `internal/usecase/repository_rule/implementation/repository_rule_test.go`
- `internal/handler/http/repository_rule.go`
- `cmd/http/routes/repository_rule.go`
- `web/src/lib/queries/rules.ts`

Modify:

- `internal/pkg/provider/database.go` — register the new model in `AutoMigrate`.
- `internal/pkg/errors/constant.go` — add `ErrRepositoryRuleEmpty`.
- `internal/services/review/models/review.go` — add `RepositoryRule string` to `StartReviewPullRequestPayload`.
- `internal/services/review/implementation/shared.go` — add `composeSystemPrompt(base, rule string) string`.
- `internal/services/review/implementation/diff_only.go` — use composer for system prompt.
- `internal/services/review/implementation/file_by_file.go` — use composer for system prompt.
- `internal/services/review/implementation/two_pass.go` — use composer only on the deep-review prompt.
- `internal/usecase/review/implementation/review.go` — depend on `repositoryrulerp.IRepositoryRuleRepository`; load active rule in `AnalyzeSourceCode` and pass via payload.
- `internal/handler/http/handler.go` — inject `IRepositoryRuleUsecase`.
- `cmd/cli/wire.go` — register the new repository + usecase in `RepoSet` / `UsecaseSet`.
- `cmd/cli/runner/http.go` — mount `apiV1.Group("/rules")` via `routes.InitRuleRouter`.
- `web/src/lib/types.ts` — add `RepositoryRule`, `UpsertRepositoryRuleRequest` types.
- `web/src/screens/rules-screen.tsx` — replace mock with live data flow.
- `web/src/App.tsx` — drop the now-unused `setRuleModal` callback wiring (RulesScreen no longer takes `onOpenFlow`).

Regenerated (do **not** edit manually):

- `cmd/cli/wire_gen.go` (via `make wire`)
- Any mocks under `internal/repository/repository_rule/mocks` and `internal/usecase/repository_rule/mocks` (via the existing mock generation workflow, see Task 14).

---

## Conventions Recap (read before coding)

- Import aliases (per `CLAUDE.md`): repository layer `repositoryrulerp` / `repositoryrulerpm` / `repositoryrulerpi`; usecase layer `repositoryruleuc` / `repositoryruleucm` / `repositoryruleuci`.
- Constructors return interface types (e.g. `func NewRepositoryRuleRepository(...) repositoryrulerp.IRepositoryRuleRepository`).
- Use Fiber status constants (`fiber.StatusOK`, never `net/http.StatusOK`).
- Validation happens in the handler; usecase only enforces business rules.
- `errors.IError` locals are named `errs`; stdlib errors stay `err`.
- All handled errors logged with `logger.Errorf("...: %s", err.Error())`.
- Never edit `wire_gen.go`; run `make wire` after touching `wire.go`.
- Test naming: failure cases prefixed `[failed-N]`; one `tt.mock(args)` per case; `assert.EqualError(t, errs, tt.wantErrs.Error())` for `IError`.

---

## Task 1: GORM model + repository interface

**Files:**
- Create: `internal/repository/repository_rule/models/repository_rule.go`
- Create: `internal/repository/repository_rule/interface.go`

- [ ] **Step 1: Write the model file**

Create `internal/repository/repository_rule/models/repository_rule.go`:

```go
package models

import (
	"time"

	repositoryrpm "github.com/miqdadyyy/reviewly/internal/repository/repository/models"
	"gopkg.in/guregu/null.v4"
)

func (RepositoryRule) TableName() string {
	return "repository_rules"
}

type (
	RepositoryRule struct {
		ID           int64                     `gorm:"primaryKey;autoIncrement"                           json:"id"`
		RepositoryID int64                     `gorm:"uniqueIndex:idx_repository_rules_repo;not null"     json:"repository_id"`
		Repository   *repositoryrpm.Repository `gorm:"foreignKey:RepositoryID;constraint:OnDelete:CASCADE" json:"repository,omitempty"`
		Content      string                    `gorm:"type:text;not null"                                 json:"content"`
		IsEnabled    bool                      `gorm:"not null;default:true"                              json:"is_enabled"`
		CreatedAt    *time.Time                `gorm:"autoCreateTime"                                     json:"created_at"`
		UpdatedAt    *time.Time                `gorm:"autoUpdateTime"                                     json:"updated_at"`
	}

	FindByPayload struct {
		ID           null.Int
		RepositoryID null.Int
	}
)
```

- [ ] **Step 2: Write the repository interface**

Create `internal/repository/repository_rule/interface.go`:

```go
package repository_rule

import (
	"context"

	pkgrepository "github.com/miqdadyyy/reviewly/internal/pkg/repository"
	repositoryrulerpm "github.com/miqdadyyy/reviewly/internal/repository/repository_rule/models"
)

type IRepositoryRuleRepository interface {
	First(
		ctx context.Context,
		payload repositoryrulerpm.FindByPayload,
		opts ...pkgrepository.Options,
	) (rule *repositoryrulerpm.RepositoryRule, err error)
	Upsert(
		ctx context.Context,
		rule *repositoryrulerpm.RepositoryRule,
		opts ...pkgrepository.Options,
	) (err error)
	Delete(
		ctx context.Context,
		id int64,
		opts ...pkgrepository.Options,
	) (err error)
}
```

- [ ] **Step 3: Build to verify the model compiles**

Run: `go build ./internal/repository/repository_rule/...`
Expected: PASS (no output, exit 0).

- [ ] **Step 4: Commit**

```bash
git add internal/repository/repository_rule/models/repository_rule.go \
        internal/repository/repository_rule/interface.go
git commit -m "feat(repository): add repository_rule model + interface"
```

---

## Task 2: Repository implementation

**Files:**
- Create: `internal/repository/repository_rule/implementation/repository_rule.go`

- [ ] **Step 1: Write the implementation**

```go
package implementation

import (
	"context"

	pkgrepository "github.com/miqdadyyy/reviewly/internal/pkg/repository"
	repositoryrulerp "github.com/miqdadyyy/reviewly/internal/repository/repository_rule"
	repositoryrulerpm "github.com/miqdadyyy/reviewly/internal/repository/repository_rule/models"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type RepositoryRuleRepository struct {
	*pkgrepository.BaseRepository
}

func NewRepositoryRuleRepository(
	baseRepository *pkgrepository.BaseRepository,
) repositoryrulerp.IRepositoryRuleRepository {
	return &RepositoryRuleRepository{
		BaseRepository: baseRepository,
	}
}

func (r *RepositoryRuleRepository) First(
	ctx context.Context,
	payload repositoryrulerpm.FindByPayload,
	opts ...pkgrepository.Options,
) (rule *repositoryrulerpm.RepositoryRule, err error) {
	db := r.GetDatabaseInstance(opts...)
	db = applyFindByPayload(db, payload)

	var result repositoryrulerpm.RepositoryRule
	if err = db.WithContext(ctx).First(&result).Error; err != nil {
		return nil, err
	}
	return &result, nil
}

func (r *RepositoryRuleRepository) Upsert(
	ctx context.Context,
	rule *repositoryrulerpm.RepositoryRule,
	opts ...pkgrepository.Options,
) (err error) {
	db := r.GetDatabaseInstance(opts...)
	return db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "repository_id"}},
			DoUpdates: clause.AssignmentColumns(
				[]string{"content", "is_enabled", "updated_at"},
			),
		}).
		Create(rule).Error
}

func (r *RepositoryRuleRepository) Delete(
	ctx context.Context,
	id int64,
	opts ...pkgrepository.Options,
) (err error) {
	db := r.GetDatabaseInstance(opts...)
	return db.WithContext(ctx).Delete(&repositoryrulerpm.RepositoryRule{}, id).Error
}

func applyFindByPayload(
	db *gorm.DB,
	payload repositoryrulerpm.FindByPayload,
) *gorm.DB {
	if payload.ID.Valid {
		db = db.Where("id = ?", payload.ID.Int64)
	}
	if payload.RepositoryID.Valid {
		db = db.Where("repository_id = ?", payload.RepositoryID.Int64)
	}
	return db
}
```

- [ ] **Step 2: Build to verify it compiles**

Run: `go build ./internal/repository/repository_rule/...`
Expected: PASS.

- [ ] **Step 3: Commit**

```bash
git add internal/repository/repository_rule/implementation/repository_rule.go
git commit -m "feat(repository): implement repository_rule repository"
```

---

## Task 3: Register model in AutoMigrate

**Files:**
- Modify: `internal/pkg/provider/database.go`

- [ ] **Step 1: Add the import**

In the import block of `internal/pkg/provider/database.go`, add (alphabetical neighbour of `repositoryrpm`):

```go
repositoryrulerpm "github.com/miqdadyyy/reviewly/internal/repository/repository_rule/models"
```

- [ ] **Step 2: Register the model**

Inside `autoMigrate`, change the `db.AutoMigrate(...)` call from:

```go
if err := db.AutoMigrate(
    &providerrpm.Provider{},
    &repositoryrpm.Repository{},
    &reviewrpm.Review{},
    &reviewrpm.ReviewResultItem{},
    &settingrpm.Setting{},
); err != nil {
```

to:

```go
if err := db.AutoMigrate(
    &providerrpm.Provider{},
    &repositoryrpm.Repository{},
    &repositoryrulerpm.RepositoryRule{},
    &reviewrpm.Review{},
    &reviewrpm.ReviewResultItem{},
    &settingrpm.Setting{},
); err != nil {
```

- [ ] **Step 3: Build to verify**

Run: `go build ./internal/pkg/provider/...`
Expected: PASS.

- [ ] **Step 4: Commit**

```bash
git add internal/pkg/provider/database.go
git commit -m "feat(db): auto-migrate repository_rules table"
```

---

## Task 4: Reusable error constant

**Files:**
- Modify: `internal/pkg/errors/constant.go`

- [ ] **Step 1: Add the error variable**

Add this line to the existing `var (...)` block (alphabetical neighbour of `ErrRepositoryNotFound`):

```go
ErrRepositoryRuleEmpty = errors.New("repository rule content is empty")
```

- [ ] **Step 2: Build to verify**

Run: `go build ./internal/pkg/errors/...`
Expected: PASS.

- [ ] **Step 3: Commit**

```bash
git add internal/pkg/errors/constant.go
git commit -m "feat(errors): add ErrRepositoryRuleEmpty"
```

---

## Task 5: Usecase models + interface

**Files:**
- Create: `internal/usecase/repository_rule/models/repository_rule.go`
- Create: `internal/usecase/repository_rule/interface.go`

- [ ] **Step 1: Write the request/response models**

```go
package models

import (
	"time"

	"gopkg.in/guregu/null.v4"
)

type (
	GetRepositoryRuleRequest struct {
		RepositoryID int64 `query:"repository_id" validate:"required"`
	}

	GetRepositoryRuleResponse struct {
		Rule *RepositoryRuleItem `json:"rule"`
	}

	UpsertRepositoryRuleRequest struct {
		RepositoryID int64     `json:"repository_id" validate:"required"`
		Content      string    `json:"content"       validate:"required"`
		IsEnabled    null.Bool `json:"is_enabled"`
	}

	UpsertRepositoryRuleResponse struct {
		Rule RepositoryRuleItem `json:"rule"`
	}

	RepositoryRuleItem struct {
		ID           int64      `json:"id"`
		RepositoryID int64      `json:"repository_id"`
		Content      string     `json:"content"`
		IsEnabled    bool       `json:"is_enabled"`
		CreatedAt    *time.Time `json:"created_at"`
		UpdatedAt    *time.Time `json:"updated_at"`
	}
)
```

- [ ] **Step 2: Write the usecase interface**

Create `internal/usecase/repository_rule/interface.go`:

```go
package repository_rule

import (
	"context"

	"github.com/miqdadyyy/reviewly/internal/pkg/errors"
	repositoryruleucm "github.com/miqdadyyy/reviewly/internal/usecase/repository_rule/models"
)

type IRepositoryRuleUsecase interface {
	GetRepositoryRule(
		ctx context.Context,
		request repositoryruleucm.GetRepositoryRuleRequest,
	) (response repositoryruleucm.GetRepositoryRuleResponse, errs errors.IError)
	UpsertRepositoryRule(
		ctx context.Context,
		request repositoryruleucm.UpsertRepositoryRuleRequest,
	) (response repositoryruleucm.UpsertRepositoryRuleResponse, errs errors.IError)
}
```

- [ ] **Step 3: Build to verify**

Run: `go build ./internal/usecase/repository_rule/...`
Expected: PASS.

- [ ] **Step 4: Commit**

```bash
git add internal/usecase/repository_rule/models/repository_rule.go \
        internal/usecase/repository_rule/interface.go
git commit -m "feat(usecase): add repository_rule interface + models"
```

---

## Task 6: Usecase implementation

**Files:**
- Create: `internal/usecase/repository_rule/implementation/repository_rule.go`

- [ ] **Step 1: Write the implementation**

```go
package implementation

import (
	"context"
	stderrors "errors"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/miqdadyyy/reviewly/internal/pkg/errors"
	"github.com/miqdadyyy/reviewly/internal/pkg/log"
	repositoryrp "github.com/miqdadyyy/reviewly/internal/repository/repository"
	repositoryrpm "github.com/miqdadyyy/reviewly/internal/repository/repository/models"
	repositoryrulerp "github.com/miqdadyyy/reviewly/internal/repository/repository_rule"
	repositoryrulerpm "github.com/miqdadyyy/reviewly/internal/repository/repository_rule/models"
	repositoryruleuc "github.com/miqdadyyy/reviewly/internal/usecase/repository_rule"
	repositoryruleucm "github.com/miqdadyyy/reviewly/internal/usecase/repository_rule/models"
	"gopkg.in/guregu/null.v4"
	"gorm.io/gorm"
)

type RepositoryRuleUsecase struct {
	gitRepository            repositoryrp.IRepository
	repositoryRuleRepository repositoryrulerp.IRepositoryRuleRepository
}

func NewRepositoryRuleUsecase(
	gitRepository repositoryrp.IRepository,
	repositoryRuleRepository repositoryrulerp.IRepositoryRuleRepository,
) repositoryruleuc.IRepositoryRuleUsecase {
	return &RepositoryRuleUsecase{
		gitRepository:            gitRepository,
		repositoryRuleRepository: repositoryRuleRepository,
	}
}

func (u *RepositoryRuleUsecase) GetRepositoryRule(
	ctx context.Context,
	request repositoryruleucm.GetRepositoryRuleRequest,
) (response repositoryruleucm.GetRepositoryRuleResponse, errs errors.IError) {
	logger := log.WithContext(ctx)

	rule, err := u.repositoryRuleRepository.First(ctx, repositoryrulerpm.FindByPayload{
		RepositoryID: null.IntFrom(request.RepositoryID),
	})
	if err != nil {
		if stderrors.Is(err, gorm.ErrRecordNotFound) {
			return response, nil
		}
		logger.Errorf(
			"failed to load repository rule for repository %d: %s",
			request.RepositoryID,
			err.Error(),
		)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	item := toRepositoryRuleItem(rule)
	response.Rule = &item
	return response, nil
}

func (u *RepositoryRuleUsecase) UpsertRepositoryRule(
	ctx context.Context,
	request repositoryruleucm.UpsertRepositoryRuleRequest,
) (response repositoryruleucm.UpsertRepositoryRuleResponse, errs errors.IError) {
	logger := log.WithContext(ctx)

	if strings.TrimSpace(request.Content) == "" {
		logger.Errorf("empty rule content for repository %d", request.RepositoryID)
		return response, errors.New(fiber.StatusBadRequest, errors.ErrRepositoryRuleEmpty)
	}

	if _, err := u.gitRepository.First(ctx, repositoryrpm.FindByPayload{
		ID: null.IntFrom(request.RepositoryID),
	}); err != nil {
		logger.Errorf(
			"repository %d not found for rule upsert: %s",
			request.RepositoryID,
			err.Error(),
		)
		return response, errors.New(fiber.StatusNotFound, errors.ErrRepositoryNotFound)
	}

	isEnabled := true
	if request.IsEnabled.Valid {
		isEnabled = request.IsEnabled.Bool
	}

	rule := &repositoryrulerpm.RepositoryRule{
		RepositoryID: request.RepositoryID,
		Content:      request.Content,
		IsEnabled:    isEnabled,
	}
	if err := u.repositoryRuleRepository.Upsert(ctx, rule); err != nil {
		logger.Errorf(
			"failed to upsert repository rule for repository %d: %s",
			request.RepositoryID,
			err.Error(),
		)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	saved, err := u.repositoryRuleRepository.First(ctx, repositoryrulerpm.FindByPayload{
		RepositoryID: null.IntFrom(request.RepositoryID),
	})
	if err != nil {
		logger.Errorf(
			"failed to reload repository rule for repository %d: %s",
			request.RepositoryID,
			err.Error(),
		)
		return response, errors.New(fiber.StatusInternalServerError, err)
	}

	response.Rule = toRepositoryRuleItem(saved)
	return response, nil
}

func toRepositoryRuleItem(
	rule *repositoryrulerpm.RepositoryRule,
) repositoryruleucm.RepositoryRuleItem {
	return repositoryruleucm.RepositoryRuleItem{
		ID:           rule.ID,
		RepositoryID: rule.RepositoryID,
		Content:      rule.Content,
		IsEnabled:    rule.IsEnabled,
		CreatedAt:    rule.CreatedAt,
		UpdatedAt:    rule.UpdatedAt,
	}
}
```

- [ ] **Step 2: Build to verify**

Run: `go build ./internal/usecase/repository_rule/...`
Expected: PASS.

- [ ] **Step 3: Commit**

```bash
git add internal/usecase/repository_rule/implementation/repository_rule.go
git commit -m "feat(usecase): implement repository_rule usecase"
```

---

## Task 7: HTTP handlers

**Files:**
- Create: `internal/handler/http/repository_rule.go`
- Modify: `internal/handler/http/handler.go`

- [ ] **Step 1: Add the usecase to the Handler struct**

In `internal/handler/http/handler.go`, add the import (matching existing import style):

```go
repositoryruleuc "github.com/miqdadyyy/reviewly/internal/usecase/repository_rule"
```

Add a field in the `Handler` struct (after `reviewUsecase`):

```go
repositoryRuleUsecase repositoryruleuc.IRepositoryRuleUsecase
```

Extend `NewHandler` with the new constructor argument and assign it. After the change the relevant region of `handler.go` should look like:

```go
func NewHandler(
	cfg config.Config,
	logger *log.Logger,
	flaggo *flaggo.Flaggo,
	validator *validator.Validator,
	exampleUsecase exampleuc.IExampleUsecase,
	gitUsecase gituc.IGitUsecase,
	llmConnectorUsecase llm_provideruc.ILLMProviderUsecase,
	reviewUsecase reviewuc.IReviewUsecase,
	settingUsecase settinguc.ISettingUsecase,
	repositoryRuleUsecase repositoryruleuc.IRepositoryRuleUsecase,
	gitFactory gitsvc.IGitFactory,
) *Handler {
	return &Handler{
		httpConfig:            cfg.HttpApp,
		logger:                logger,
		flaggo:                flaggo,
		validator:             validator,
		exampleUsecase:        exampleUsecase,
		gitUsecase:            gitUsecase,
		llmConnectorUsecase:   llmConnectorUsecase,
		reviewUsecase:         reviewUsecase,
		settingUsecase:        settingUsecase,
		repositoryRuleUsecase: repositoryRuleUsecase,
	}
}
```

- [ ] **Step 2: Write the rule handlers**

Create `internal/handler/http/repository_rule.go`:

```go
package http

import (
	"strconv"

	"github.com/gofiber/fiber/v3"

	"github.com/miqdadyyy/reviewly/internal/pkg/response"
	repositoryruleucm "github.com/miqdadyyy/reviewly/internal/usecase/repository_rule/models"
)

func (h *Handler) HandleGetRepositoryRule(ctx fiber.Ctx) error {
	repositoryID, err := strconv.ParseInt(ctx.Query("repository_id", "0"), 10, 64)
	if err != nil || repositoryID <= 0 {
		return response.New(fiber.StatusBadRequest, "invalid repository id", nil).Render(ctx)
	}

	req := repositoryruleucm.GetRepositoryRuleRequest{RepositoryID: repositoryID}
	if err := h.validator.ValidateStruct(req); err != nil {
		return response.New(fiber.StatusUnprocessableEntity, fiber.ErrUnprocessableEntity.Error(), err).
			Render(ctx)
	}

	resp, errs := h.repositoryRuleUsecase.GetRepositoryRule(ctx.Context(), req)
	if errs != nil {
		return response.New(errs.GetHttpCode(), errs.GetMessage(), nil).Render(ctx)
	}
	return response.New(fiber.StatusOK, "OK", resp).Render(ctx)
}

func (h *Handler) HandleUpsertRepositoryRule(ctx fiber.Ctx) error {
	var req repositoryruleucm.UpsertRepositoryRuleRequest
	if err := ctx.Bind().Body(&req); err != nil {
		return response.New(fiber.StatusBadRequest, err.Error(), nil).Render(ctx)
	}

	if err := h.validator.ValidateStruct(req); err != nil {
		return response.New(fiber.StatusUnprocessableEntity, fiber.ErrUnprocessableEntity.Error(), err).
			Render(ctx)
	}

	resp, errs := h.repositoryRuleUsecase.UpsertRepositoryRule(ctx.Context(), req)
	if errs != nil {
		return response.New(errs.GetHttpCode(), errs.GetMessage(), nil).Render(ctx)
	}
	return response.New(fiber.StatusOK, "OK", resp).Render(ctx)
}
```

- [ ] **Step 3: Build to verify**

Run: `go build ./internal/handler/http/...`
Expected: PASS.

- [ ] **Step 4: Commit**

```bash
git add internal/handler/http/handler.go internal/handler/http/repository_rule.go
git commit -m "feat(http): add repository rule handlers"
```

---

## Task 8: Route registration

**Files:**
- Create: `cmd/http/routes/repository_rule.go`
- Modify: `cmd/cli/runner/http.go`

- [ ] **Step 1: Add the route initializer**

Create `cmd/http/routes/repository_rule.go`:

```go
package routes

import (
	"github.com/gofiber/fiber/v3"

	"github.com/miqdadyyy/reviewly/internal/handler/http"
)

func InitRuleRouter(router fiber.Router, h *http.Handler) {
	router.Get("/", h.HandleGetRepositoryRule)
	router.Put("/", h.HandleUpsertRepositoryRule)
}
```

- [ ] **Step 2: Mount the group**

In `cmd/cli/runner/http.go`, immediately after the `reviewRouter` block:

```go
reviewRouter := apiV1.Group("/reviews")
routes.InitReviewRouter(reviewRouter, app.HTTPHandler)
```

add:

```go
ruleRouter := apiV1.Group("/rules")
routes.InitRuleRouter(ruleRouter, app.HTTPHandler)
```

- [ ] **Step 3: Build to verify**

Run: `go build ./cmd/...`
Expected: FAIL (Wire has not been regenerated yet — `NewHandler` now requires the new dependency). This is expected; Task 9 fixes it.

- [ ] **Step 4: Commit**

```bash
git add cmd/http/routes/repository_rule.go cmd/cli/runner/http.go
git commit -m "feat(http): mount /api/v1/rules router"
```

---

## Task 9: Wire registration

**Files:**
- Modify: `cmd/cli/wire.go`
- Regenerate: `cmd/cli/wire_gen.go`

- [ ] **Step 1: Add the imports**

In `cmd/cli/wire.go`, add (next to the existing provider/usecase implementation aliases):

```go
repositoryrulerpi "github.com/miqdadyyy/reviewly/internal/repository/repository_rule/implementation"
repositoryruleuci "github.com/miqdadyyy/reviewly/internal/usecase/repository_rule/implementation"
```

- [ ] **Step 2: Register the providers**

Inside `RepoSet`, append after `repositoryrpi.NewRepository`:

```go
repositoryrulerpi.NewRepositoryRuleRepository,
```

Inside `UsecaseSet`, append after `reviewuci.NewReviewUsecase`:

```go
repositoryruleuci.NewRepositoryRuleUsecase,
```

- [ ] **Step 3: Regenerate Wire**

Run: `make wire`
Expected: `wire_gen.go` updated, build clean.

- [ ] **Step 4: Build to verify the whole binary compiles**

Run: `go build ./cmd/cli/...`
Expected: PASS.

- [ ] **Step 5: Commit**

```bash
git add cmd/cli/wire.go cmd/cli/wire_gen.go
git commit -m "feat(wire): register repository_rule providers"
```

---

## Task 10: Plumb the rule through the review pipeline

**Files:**
- Modify: `internal/services/review/models/review.go`
- Modify: `internal/services/review/implementation/shared.go`
- Modify: `internal/services/review/implementation/diff_only.go`
- Modify: `internal/services/review/implementation/file_by_file.go`
- Modify: `internal/services/review/implementation/two_pass.go`
- Modify: `internal/usecase/review/implementation/review.go`

- [ ] **Step 1: Extend the payload**

In `internal/services/review/models/review.go`, replace the `StartReviewPullRequestPayload` struct with:

```go
StartReviewPullRequestPayload struct {
    GitProvider *providerrpm.Provider
    LLMProvider *providerrpm.Provider

    PullRequest    *gitsm.PullRequest
    PullRequestRef gitsm.PullRequestRef

    GitService gitsvc.IGitService
    LLMService llmsvc.ILLMService

    RepositoryRule string
}
```

- [ ] **Step 2: Add the shared composer**

Append to `internal/services/review/implementation/shared.go` (after the existing helpers):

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

`strings` is already imported in `shared.go`.

- [ ] **Step 3: Update diff_only.go**

In `internal/services/review/implementation/diff_only.go`, replace the line:

```go
System: constant.ReviewDefaultSystemPrompt,
```

with:

```go
System: composeSystemPrompt(constant.ReviewDefaultSystemPrompt, payload.RepositoryRule),
```

- [ ] **Step 4: Update file_by_file.go**

In `internal/services/review/implementation/file_by_file.go`, apply the same substitution:

```go
System: composeSystemPrompt(constant.ReviewDefaultSystemPrompt, payload.RepositoryRule),
```

- [ ] **Step 5: Update two_pass.go (deep prompt only)**

In `internal/services/review/implementation/two_pass.go`, replace **only** the deep-review `System: constant.ReviewDefaultSystemPrompt,` line (the one whose user content includes "Triage verdict") with:

```go
System: composeSystemPrompt(constant.ReviewDefaultSystemPrompt, payload.RepositoryRule),
```

Leave `constant.ReviewTwoPassTriageSystemPrompt` untouched.

- [ ] **Step 6: Load the rule in AnalyzeSourceCode**

In `internal/usecase/review/implementation/review.go`:

Add imports (near the other repository imports):

```go
repositoryrulerp "github.com/miqdadyyy/reviewly/internal/repository/repository_rule"
repositoryrulerpm "github.com/miqdadyyy/reviewly/internal/repository/repository_rule/models"
```

Add a field to `ReviewUsecase`:

```go
repositoryRuleRepository repositoryrulerp.IRepositoryRuleRepository
```

Update `NewReviewUsecase` to accept and assign it (insert after `gitRepository`):

```go
func NewReviewUsecase(
    cfg config.Config,
    pubSubClient pubsub.IPubSub,
    providerRepository providerrp.IProviderRepository,
    gitRepository repositoryrp.IRepository,
    repositoryRuleRepository repositoryrulerp.IRepositoryRuleRepository,
    reviewRepository reviewrp.IReviewRepository,
    reviewResultItemRepository reviewrp.IReviewResultItemRepository,
    reviewMethodServiceFactory review_methodsv.IReviewMethodServiceFactory,
    gitHostServiceFactory git.IGitFactory,
    llmServiceFactory llm.ILLMFactory,
) reviewuc.IReviewUsecase {
    return &ReviewUsecase{
        cfg:                        cfg,
        pubSubClient:               pubSubClient,
        providerRepository:         providerRepository,
        gitRepository:              gitRepository,
        repositoryRuleRepository:   repositoryRuleRepository,
        reviewRepository:           reviewRepository,
        reviewResultItemRepository: reviewResultItemRepository,
        reviewMethodServiceFactory: reviewMethodServiceFactory,
        gitHostServiceFactory:      gitHostServiceFactory,
        llmServiceFactory:          llmServiceFactory,
    }
}
```

In `AnalyzeSourceCode`, immediately before the `reviewMethod.StartReviewPullRequest(...)` call, insert:

```go
repositoryRule := ""
if rule, err := u.repositoryRuleRepository.First(
    ctx,
    repositoryrulerpm.FindByPayload{
        RepositoryID: null.IntFrom(review.RepositoryID),
    },
); err != nil {
    if !stderrors.Is(err, gorm.ErrRecordNotFound) {
        logger.Errorf(
            "failed to load repository rule for review %d: %s",
            review.ID,
            err.Error(),
        )
        return response, errors.New(fiber.StatusInternalServerError, err)
    }
} else if rule != nil && rule.IsEnabled {
    repositoryRule = rule.Content
}
```

Then replace the existing `StartReviewPullRequestPayload{...}` literal to include the new field:

```go
reviewResult, err := reviewMethod.StartReviewPullRequest(
    ctx,
    reviewsvm.StartReviewPullRequestPayload{
        GitProvider:    provider,
        LLMProvider:    llmProvider,
        PullRequest:    &pullRequest,
        PullRequestRef: pullRequestRef,
        GitService:     gitHostService,
        LLMService:     llmService,
        RepositoryRule: repositoryRule,
    },
)
```

Note: `null`, `stderrors`, and `gorm` are already imported in this file.

- [ ] **Step 7: Regenerate Wire (NewReviewUsecase signature changed)**

Run: `make wire`
Expected: clean regeneration.

- [ ] **Step 8: Build all packages**

Run: `go build ./...`
Expected: PASS.

- [ ] **Step 9: Run service tests**

Run: `go test ./internal/services/review/...`
Expected: PASS (existing tests should remain green because `payload.RepositoryRule` defaults to `""`, leaving prompts unchanged).

- [ ] **Step 10: Commit**

```bash
git add internal/services/review/models/review.go \
        internal/services/review/implementation/shared.go \
        internal/services/review/implementation/diff_only.go \
        internal/services/review/implementation/file_by_file.go \
        internal/services/review/implementation/two_pass.go \
        internal/usecase/review/implementation/review.go \
        cmd/cli/wire_gen.go
git commit -m "feat(review): apply repository rule to LLM system prompt"
```

---

## Task 11: Service-layer test — composeSystemPrompt

**Files:**
- Modify: `internal/services/review/implementation/shared_test.go`

- [ ] **Step 1: Write the test**

Append to `internal/services/review/implementation/shared_test.go`:

```go
func TestComposeSystemPrompt(t *testing.T) {
	t.Run("[success-1] empty rule returns base unchanged", func(t *testing.T) {
		got := composeSystemPrompt("BASE", "")
		assert.Equal(t, "BASE", got)
	})

	t.Run("[success-2] whitespace-only rule returns base unchanged", func(t *testing.T) {
		got := composeSystemPrompt("BASE", "   \n\t  ")
		assert.Equal(t, "BASE", got)
	})

	t.Run("[success-3] appends rule with header when set", func(t *testing.T) {
		got := composeSystemPrompt("BASE", "no direct sql")
		assert.Contains(t, got, "BASE")
		assert.Contains(t, got, "Repository-Specific Review Rules")
		assert.Contains(t, got, "no direct sql")
	})
}
```

Confirm the file already imports `testing` and `github.com/stretchr/testify/assert`; add them if missing.

- [ ] **Step 2: Run the test**

Run: `go test ./internal/services/review/implementation/ -run TestComposeSystemPrompt -v`
Expected: PASS (3 subtests).

- [ ] **Step 3: Commit**

```bash
git add internal/services/review/implementation/shared_test.go
git commit -m "test(review): cover composeSystemPrompt"
```

---

## Task 12: Service-layer test — rule appears in diff_only system prompt

**Files:**
- Modify: `internal/services/review/implementation/diff_only_test.go`

- [ ] **Step 1: Write the test**

Append a new test at the end of `internal/services/review/implementation/diff_only_test.go` (reuse the `newDiffOnlyPayload` helper already present in that file):

```go
func TestDiffOnlyReviewMethodService_AppendsRepositoryRule(t *testing.T) {
	ctx := context.Background()
	repo := settingmocks.NewMockISettingRepository(t)
	gitSvc := gitmocks.NewMockIGitService(t)
	llmSvc := llmmocks.NewMockILLMService(t)

	gitSvc.On("GetChangedFiles", ctx, mock.Anything).Return(
		[]*gitsm.ChangedFile{
			{
				Path:       "main.go",
				ChangeType: constant.GitFileChangeModified,
				Patch:      null.StringFrom("@@ -1 +1 @@\n-old\n+new"),
			},
		},
		nil,
	)
	repo.On("First", ctx, mock.Anything).
		Return(nil, gorm.ErrRecordNotFound)

	captured := ""
	llmSvc.On("Complete", ctx, mock.MatchedBy(func(req llmsm.CompletionRequest) bool {
		captured = req.System
		return true
	})).Return(
		&llmsm.CompletionResult{Content: `{"summary":"ok","comments":[]}`},
		nil,
	)

	payload := newDiffOnlyPayload(gitSvc, llmSvc)
	payload.RepositoryRule = "ALWAYS prefer fiber status constants"

	svc := NewDiffOnlyReviewMethodService(repo)
	_, err := svc.StartReviewPullRequest(ctx, payload)
	require.NoError(t, err)

	assert.Contains(t, captured, constant.ReviewDefaultSystemPrompt)
	assert.Contains(t, captured, "Repository-Specific Review Rules")
	assert.Contains(t, captured, "ALWAYS prefer fiber status constants")
}
```

If `require` is not already imported, add `"github.com/stretchr/testify/require"` to the import block; all other imports (`context`, `gorm`, `null`, `mock`, the existing `*mocks` aliases, `constant`, `gitsm`, `llmsm`) are already used by neighbouring tests.

- [ ] **Step 2: Run the test**

Run: `go test ./internal/services/review/implementation/ -run TestDiffOnlyReviewMethodService_AppendsRepositoryRule -v`
Expected: PASS.

- [ ] **Step 3: Run the whole service test package to confirm no regressions**

Run: `go test ./internal/services/review/...`
Expected: PASS.

- [ ] **Step 4: Commit**

```bash
git add internal/services/review/implementation/diff_only_test.go
git commit -m "test(review): verify diff_only injects repository rule"
```

---

## Task 13: Usecase test — repository_rule

**Files:**
- Create: `internal/usecase/repository_rule/implementation/repository_rule_test.go`

- [ ] **Step 1: Generate the mocks needed by the test**

Mocks live under `internal/repository/<domain>/mocks` per existing convention. Generate or verify mocks for `IRepository` (already exists) and the new `IRepositoryRuleRepository` (see Task 14 — run that step first if `mocks/mock_IRepositoryRuleRepository.go` does not yet exist).

- [ ] **Step 2: Write the table-driven test**

```go
package implementation

import (
	"context"
	"errors"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"gopkg.in/guregu/null.v4"
	"gorm.io/gorm"

	apperrors "github.com/miqdadyyy/reviewly/internal/pkg/errors"
	repositorymocks "github.com/miqdadyyy/reviewly/internal/repository/repository/mocks"
	repositoryrpm "github.com/miqdadyyy/reviewly/internal/repository/repository/models"
	repositoryrulemocks "github.com/miqdadyyy/reviewly/internal/repository/repository_rule/mocks"
	repositoryrulerpm "github.com/miqdadyyy/reviewly/internal/repository/repository_rule/models"
	repositoryruleucm "github.com/miqdadyyy/reviewly/internal/usecase/repository_rule/models"
)

func TestRepositoryRuleUsecase_GetRepositoryRule(t *testing.T) {
	type args struct {
		ctx context.Context
		req repositoryruleucm.GetRepositoryRuleRequest
	}

	mockGitRepo := repositorymocks.NewMockIRepository(t)
	mockRuleRepo := repositoryrulemocks.NewMockIRepositoryRuleRepository(t)
	usecase := NewRepositoryRuleUsecase(mockGitRepo, mockRuleRepo)

	tests := []struct {
		name     string
		args     args
		wantRule *repositoryruleucm.RepositoryRuleItem
		wantErrs apperrors.IError
		mock     func(args args)
	}{
		{
			name: "[success-1] returns existing rule",
			args: args{
				ctx: context.Background(),
				req: repositoryruleucm.GetRepositoryRuleRequest{RepositoryID: 7},
			},
			wantRule: &repositoryruleucm.RepositoryRuleItem{
				ID:           1,
				RepositoryID: 7,
				Content:      "rule body",
				IsEnabled:    true,
			},
			mock: func(args args) {
				mockRuleRepo.On("First", args.ctx, mock.MatchedBy(func(p repositoryrulerpm.FindByPayload) bool {
					return p.RepositoryID.Valid && p.RepositoryID.Int64 == 7
				})).Return(&repositoryrulerpm.RepositoryRule{
					ID:           1,
					RepositoryID: 7,
					Content:      "rule body",
					IsEnabled:    true,
				}, nil).Once()
			},
		},
		{
			name: "[success-2] returns nil rule when not found",
			args: args{
				ctx: context.Background(),
				req: repositoryruleucm.GetRepositoryRuleRequest{RepositoryID: 8},
			},
			wantRule: nil,
			mock: func(args args) {
				mockRuleRepo.On("First", args.ctx, mock.Anything).
					Return(nil, gorm.ErrRecordNotFound).Once()
			},
		},
		{
			name: "[failed-1] internal error from repo",
			args: args{
				ctx: context.Background(),
				req: repositoryruleucm.GetRepositoryRuleRequest{RepositoryID: 9},
			},
			wantErrs: apperrors.New(
				fiber.StatusInternalServerError,
				errors.New("boom"),
			),
			mock: func(args args) {
				mockRuleRepo.On("First", args.ctx, mock.Anything).
					Return(nil, errors.New("boom")).Once()
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mock(tt.args)

			resp, errs := usecase.GetRepositoryRule(tt.args.ctx, tt.args.req)
			if tt.wantErrs != nil {
				assert.EqualError(t, errs, tt.wantErrs.Error())
				return
			}
			assert.NoError(t, errs)
			assert.Equal(t, tt.wantRule, resp.Rule)
		})
	}
}

func TestRepositoryRuleUsecase_UpsertRepositoryRule(t *testing.T) {
	type args struct {
		ctx context.Context
		req repositoryruleucm.UpsertRepositoryRuleRequest
	}

	mockGitRepo := repositorymocks.NewMockIRepository(t)
	mockRuleRepo := repositoryrulemocks.NewMockIRepositoryRuleRepository(t)
	usecase := NewRepositoryRuleUsecase(mockGitRepo, mockRuleRepo)

	tests := []struct {
		name     string
		args     args
		wantErrs apperrors.IError
		mock     func(args args)
	}{
		{
			name: "[success-1] upserts and reloads rule",
			args: args{
				ctx: context.Background(),
				req: repositoryruleucm.UpsertRepositoryRuleRequest{
					RepositoryID: 7,
					Content:      "rule body",
				},
			},
			mock: func(args args) {
				mockGitRepo.On("First", args.ctx, mock.MatchedBy(func(p repositoryrpm.FindByPayload) bool {
					return p.ID.Valid && p.ID.Int64 == 7
				})).Return(&repositoryrpm.Repository{ID: 7}, nil).Once()
				mockRuleRepo.On("Upsert", args.ctx, mock.MatchedBy(func(r *repositoryrulerpm.RepositoryRule) bool {
					return r.RepositoryID == 7 && r.Content == "rule body" && r.IsEnabled
				})).Return(nil).Once()
				mockRuleRepo.On("First", args.ctx, mock.Anything).Return(&repositoryrulerpm.RepositoryRule{
					ID:           1,
					RepositoryID: 7,
					Content:      "rule body",
					IsEnabled:    true,
				}, nil).Once()
			},
		},
		{
			name: "[failed-1] empty content",
			args: args{
				ctx: context.Background(),
				req: repositoryruleucm.UpsertRepositoryRuleRequest{
					RepositoryID: 7,
					Content:      "   ",
				},
			},
			wantErrs: apperrors.New(fiber.StatusBadRequest, apperrors.ErrRepositoryRuleEmpty),
			mock:     func(args args) {},
		},
		{
			name: "[failed-2] repository not found",
			args: args{
				ctx: context.Background(),
				req: repositoryruleucm.UpsertRepositoryRuleRequest{
					RepositoryID: 99,
					Content:      "rule body",
				},
			},
			wantErrs: apperrors.New(fiber.StatusNotFound, apperrors.ErrRepositoryNotFound),
			mock: func(args args) {
				mockGitRepo.On("First", args.ctx, mock.Anything).
					Return(nil, gorm.ErrRecordNotFound).Once()
			},
		},
		{
			name: "[failed-3] upsert error",
			args: args{
				ctx: context.Background(),
				req: repositoryruleucm.UpsertRepositoryRuleRequest{
					RepositoryID: 7,
					Content:      "rule body",
				},
			},
			wantErrs: apperrors.New(
				fiber.StatusInternalServerError,
				errors.New("db down"),
			),
			mock: func(args args) {
				mockGitRepo.On("First", args.ctx, mock.Anything).
					Return(&repositoryrpm.Repository{ID: 7}, nil).Once()
				mockRuleRepo.On("Upsert", args.ctx, mock.Anything).
					Return(errors.New("db down")).Once()
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.mock(tt.args)

			_, errs := usecase.UpsertRepositoryRule(tt.args.ctx, tt.args.req)
			if tt.wantErrs != nil {
				assert.EqualError(t, errs, tt.wantErrs.Error())
				return
			}
			assert.NoError(t, errs)
		})
	}
}
```

- [ ] **Step 3: Run the test**

Run: `go test ./internal/usecase/repository_rule/...`
Expected: PASS.

- [ ] **Step 4: Commit**

```bash
git add internal/usecase/repository_rule/implementation/repository_rule_test.go
git commit -m "test(usecase): cover repository_rule usecase"
```

---

## Task 14: Generate mocks for the new interfaces

**Files:**
- Create: `internal/repository/repository_rule/mocks/mock_IRepositoryRuleRepository.go`
- Create: `internal/usecase/repository_rule/mocks/mock_IRepositoryRuleUsecase.go`

- [ ] **Step 1: Locate the existing mock generation command**

Run: `grep -nE "mockery|go:generate" Makefile internal/repository/setting/interface.go internal/usecase/setting/interface.go`
Expected: find the project's mock generation invocation (Makefile target or `go:generate` directive). Use the same tool/flags for the new packages.

- [ ] **Step 2: Generate mocks**

If the Makefile exposes `make mocks` (or similar), run it. Otherwise reproduce the existing mockery invocation for the two new interfaces, targeting:

- `internal/repository/repository_rule/mocks/`
- `internal/usecase/repository_rule/mocks/`

Verify both files now exist and contain `MockIRepositoryRuleRepository` / `MockIRepositoryRuleUsecase`.

- [ ] **Step 3: Build to verify**

Run: `go build ./...`
Expected: PASS.

- [ ] **Step 4: Commit**

```bash
git add internal/repository/repository_rule/mocks/ internal/usecase/repository_rule/mocks/
git commit -m "chore(mocks): generate repository_rule mocks"
```

> If Task 13 was run before Task 14, the test file will fail to build until these mocks exist — run Task 14 first in that case, then re-run Task 13.

---

## Task 15: Frontend types + query hooks

**Files:**
- Modify: `web/src/lib/types.ts`
- Create: `web/src/lib/queries/rules.ts`

- [ ] **Step 1: Add types**

Append to `web/src/lib/types.ts`:

```ts
export interface RepositoryRule {
  id: number
  repository_id: number
  content: string
  is_enabled: boolean
  created_at: string | null
  updated_at: string | null
}

export interface GetRepositoryRuleResponse {
  rule: RepositoryRule | null
}

export interface UpsertRepositoryRuleRequest {
  repository_id: number
  content: string
  is_enabled?: boolean
}

export interface UpsertRepositoryRuleResponse {
  rule: RepositoryRule
}
```

- [ ] **Step 2: Add the React Query hooks**

Create `web/src/lib/queries/rules.ts`:

```ts
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query"

import { apiGet, apiPut } from "@/lib/api"
import type {
  GetRepositoryRuleResponse,
  UpsertRepositoryRuleRequest,
  UpsertRepositoryRuleResponse,
} from "@/lib/types"

export function useRepositoryRule(repositoryId: number | null) {
  return useQuery({
    queryKey: ["repository-rule", repositoryId],
    enabled: repositoryId !== null && repositoryId > 0,
    queryFn: async (): Promise<GetRepositoryRuleResponse> => {
      const resp = await apiGet<GetRepositoryRuleResponse>(
        `/rules/?repository_id=${repositoryId}`,
      )
      return { rule: resp.rule ?? null }
    },
  })
}

export function useUpsertRepositoryRule() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: (body: UpsertRepositoryRuleRequest) =>
      apiPut<UpsertRepositoryRuleResponse>("/rules/", body),
    onSuccess: (_data, variables) => {
      void queryClient.invalidateQueries({
        queryKey: ["repository-rule", variables.repository_id],
      })
    },
  })
}
```

- [ ] **Step 3: Type-check the frontend**

Run: `npm --prefix web run build`
Expected: PASS (or use the project's existing typecheck script — check `web/package.json` for `tsc`/`build`).

- [ ] **Step 4: Commit**

```bash
git add web/src/lib/types.ts web/src/lib/queries/rules.ts
git commit -m "feat(web): add repository rule types + query hooks"
```

---

## Task 16: Wire the Rules screen to the backend

**Files:**
- Modify: `web/src/screens/rules-screen.tsx`
- Modify: `web/src/App.tsx`

- [ ] **Step 1: Replace the screen with a live data flow**

Overwrite `web/src/screens/rules-screen.tsx` with:

```tsx
import { useEffect, useMemo, useState } from "react"

import { Button } from "@/components/ui/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Label } from "@/components/ui/label"
import { Switch } from "@/components/ui/switch"
import { Textarea } from "@/components/ui/textarea"
import {
  ToggleGroup,
  ToggleGroupItem,
} from "@/components/ui/toggle-group"
import {
  useRepositoryRule,
  useUpsertRepositoryRule,
} from "@/lib/queries/rules"
import { useRepos } from "@/lib/queries/repos"

export function RulesScreen() {
  const reposQuery = useRepos()
  const repos = reposQuery.data?.repositories ?? []
  const [selectedRepoId, setSelectedRepoId] = useState<number | null>(null)

  useEffect(() => {
    if (selectedRepoId === null && repos.length > 0) {
      setSelectedRepoId(repos[0].id)
    }
  }, [repos, selectedRepoId])

  const ruleQuery = useRepositoryRule(selectedRepoId)
  const upsertRule = useUpsertRepositoryRule()

  const existingRule = ruleQuery.data?.rule ?? null

  const [content, setContent] = useState("")
  const [isEnabled, setIsEnabled] = useState(true)

  useEffect(() => {
    setContent(existingRule?.content ?? "")
    setIsEnabled(existingRule?.is_enabled ?? true)
  }, [existingRule])

  const selectedRepo = useMemo(
    () => repos.find((repo) => repo.id === selectedRepoId) ?? null,
    [repos, selectedRepoId],
  )

  const canSave =
    selectedRepoId !== null &&
    content.trim().length > 0 &&
    !upsertRule.isPending

  return (
    <div className="grid gap-6 xl:grid-cols-[1.15fr_0.95fr]">
      <Card>
        <CardHeader>
          <CardTitle>Repository</CardTitle>
          <CardDescription>
            Pick a repository to view or edit its review rule
          </CardDescription>
        </CardHeader>
        <CardContent>
          {repos.length === 0 ? (
            <p className="text-sm text-muted-foreground">
              No connected repositories yet.
            </p>
          ) : (
            <ToggleGroup
              type="single"
              variant="outline"
              value={selectedRepoId ? String(selectedRepoId) : ""}
              onValueChange={(value) => {
                if (value) setSelectedRepoId(Number(value))
              }}
            >
              {repos.map((repo) => (
                <ToggleGroupItem key={repo.id} value={String(repo.id)}>
                  {repo.full_name || repo.name}
                </ToggleGroupItem>
              ))}
            </ToggleGroup>
          )}
        </CardContent>
      </Card>

      <Card>
        <CardHeader>
          <CardTitle>Review rule</CardTitle>
          <CardDescription>
            Appended to the default LLM review prompt for this repository
          </CardDescription>
        </CardHeader>
        <CardContent>
          <div className="space-y-4">
            <div className="space-y-1.5">
              <Label htmlFor="rule-content">
                Custom instructions {selectedRepo && `for ${selectedRepo.full_name}`}
              </Label>
              <Textarea
                id="rule-content"
                rows={10}
                value={content}
                onChange={(event) => setContent(event.target.value)}
                placeholder="e.g. Always use Fiber status constants (fiber.StatusOK), never net/http."
                disabled={selectedRepoId === null || ruleQuery.isLoading}
              />
            </div>

            <div className="flex items-center gap-3">
              <Switch
                id="rule-enabled"
                checked={isEnabled}
                onCheckedChange={setIsEnabled}
                disabled={selectedRepoId === null}
              />
              <Label htmlFor="rule-enabled">Enabled</Label>
            </div>

            <div className="flex items-center gap-3">
              <Button
                disabled={!canSave}
                onClick={() => {
                  if (selectedRepoId === null) return
                  upsertRule.mutate({
                    repository_id: selectedRepoId,
                    content,
                    is_enabled: isEnabled,
                  })
                }}
              >
                {upsertRule.isPending ? "Saving..." : "Save rule"}
              </Button>
              {upsertRule.isError && (
                <span className="text-sm text-destructive">
                  Failed to save rule
                </span>
              )}
              {upsertRule.isSuccess && !upsertRule.isPending && (
                <span className="text-sm text-muted-foreground">
                  Saved
                </span>
              )}
            </div>
          </div>
        </CardContent>
      </Card>
    </div>
  )
}
```

If `Textarea` or `Switch` are not yet present in `web/src/components/ui`, install them first:

```bash
npx --prefix web shadcn@latest add textarea switch
```

- [ ] **Step 2: Update App.tsx to drop the unused modal**

In `web/src/App.tsx`:

1. Replace the `<RulesScreen onOpenFlow={setRuleModal} />` element with `<RulesScreen />`.
2. Remove the `ruleModal` state and the `Dialog` block bound to it.
3. Remove `const [ruleModal, setRuleModal] = useState<...>(...)`.
4. If `OverlayBody` becomes unused after removing the dialog, remove it too.

- [ ] **Step 3: Type-check + build the frontend**

Run: `npm --prefix web run build`
Expected: PASS.

- [ ] **Step 4: Commit**

```bash
git add web/src/screens/rules-screen.tsx web/src/App.tsx
git commit -m "feat(web): wire rules screen to /api/v1/rules"
```

---

## Task 17: Final verification

- [ ] **Step 1: Lint**

Run: `make lint`
Expected: PASS.

- [ ] **Step 2: Tests with coverage**

Run: `make cover`
Expected: PASS. Pre-existing failures unrelated to this change should be reported but not fixed here.

- [ ] **Step 3: Manual smoke test (optional but recommended)**

```bash
make run
```

Then from another shell:

```bash
curl -s "http://localhost:8080/api/v1/rules/?repository_id=1" | jq
curl -s -X PUT "http://localhost:8080/api/v1/rules/" \
     -H 'Content-Type: application/json' \
     -d '{"repository_id":1,"content":"Always use Fiber status constants","is_enabled":true}' | jq
curl -s "http://localhost:8080/api/v1/rules/?repository_id=1" | jq
```

Expected: first GET returns `{"rule":null}`, PUT returns the saved rule, second GET returns it.

- [ ] **Step 4: No commit if nothing changed; otherwise commit the verification output**

If any minor doc tweaks resulted from verification:

```bash
git add -A
git commit -m "chore: post-verification adjustments"
```

---

## Self-Review

**Spec coverage:**
- "One active text rule per repository" → Task 1 (unique `repository_id` index) + Task 6 (`Upsert`).
- "Disable without delete" → `IsEnabled` field (Task 1) honoured in Task 10 Step 6 and surfaced in Task 16.
- `/web/rules` is the SPA route, backend at `/api/v1/rules` → Task 8 + Task 16.
- Rule loaded once in `AnalyzeSourceCode` and forwarded via payload → Task 10 Step 6 + Step 1.
- All review methods append the rule; triage prompt untouched → Task 10 Steps 3–5, verified by Tasks 11 and 12.
- GORM `AutoMigrate` registration → Task 3.
- Wire registration via `make wire` → Task 9 and Task 10 Step 7.
- `errors.IError` (`errs`) vs `error` (`err`) discipline → followed throughout Task 6.
- Repository-not-found reuses `errors.ErrRepositoryNotFound`; new `ErrRepositoryRuleEmpty` added → Task 4.
- Frontend types/hooks plus screen wiring → Tasks 15 and 16.
- Tests: composer (Task 11), service-layer integration (Task 12), usecase table-driven (Task 13).
- Final `make lint` + `make cover` → Task 17.

**Placeholder scan:** No "TBD", "TODO", "fill in", or "similar to" references. Every code step contains complete, copy-pasteable code.

**Type consistency:** `IRepositoryRuleRepository`, `IRepositoryRuleUsecase`, `RepositoryRule`, `FindByPayload`, `RepositoryRuleItem`, `composeSystemPrompt`, and the new `RepositoryRule` payload field are spelled identically everywhere they appear (Tasks 1, 2, 5, 6, 7, 10–13).
