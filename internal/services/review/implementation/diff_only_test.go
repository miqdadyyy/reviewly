package implementation

import (
	"context"
	"errors"
	"testing"

	pkgerr "github.com/miqdadyyy/reviewly/internal/pkg/errors"
	settingmocks "github.com/miqdadyyy/reviewly/internal/repository/setting/mocks"
	gitmocks "github.com/miqdadyyy/reviewly/internal/services/git/mocks"
	gitsm "github.com/miqdadyyy/reviewly/internal/services/git/models"
	llmmocks "github.com/miqdadyyy/reviewly/internal/services/llm/mocks"
	llmsm "github.com/miqdadyyy/reviewly/internal/services/llm/models"
	reviewsvm "github.com/miqdadyyy/reviewly/internal/services/review/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"gopkg.in/guregu/null.v4"
	"gorm.io/gorm"
)

func newDiffOnlyPayload(
	gitSvc *gitmocks.MockIGitService,
	llmSvc *llmmocks.MockILLMService,
) reviewsvm.StartReviewPullRequestPayload {
	return reviewsvm.StartReviewPullRequestPayload{
		PullRequest:    &gitsm.PullRequest{Number: 42, HeadSHA: "deadbeef"},
		PullRequestRef: gitsm.PullRequestRef{Number: 42},
		GitService:     gitSvc,
		LLMService:     llmSvc,
	}
}

func TestDiffOnly_Happy(t *testing.T) {
	ctx := context.Background()
	repo := settingmocks.NewMockISettingRepository(t)
	gitSvc := gitmocks.NewMockIGitService(t)
	llmSvc := llmmocks.NewMockILLMService(t)

	repo.On("First", ctx, mock.Anything).Return(nil, gorm.ErrRecordNotFound)
	gitSvc.On("GetChangedFiles", ctx, mock.Anything).Return([]*gitsm.ChangedFile{
		{Path: "a.go", Patch: null.StringFrom("@@ -1 +1 @@\n-foo\n+bar")},
		{Path: "b.go", Patch: null.StringFrom("@@ -1 +1 @@\n-x\n+y")},
	}, pkgerr.IError(nil))
	llmSvc.On("Complete", ctx, mock.Anything).Return(
		&llmsm.CompletionResult{
			Content: `{"comments":[{"file_path":"ignored.go","line":1,"severity":"warning","title":"t","body":"b"}]}`,
		},
		pkgerr.IError(nil),
	).
		Twice()

	svc := NewDiffOnlyReviewMethodService(repo)
	out, err := svc.StartReviewPullRequest(ctx, newDiffOnlyPayload(gitSvc, llmSvc))
	assert.NoError(t, err)
	assert.Len(t, out.Items, 2)
	assert.Contains(t, out.Summary, "2 issue")
}

func TestDiffOnly_GetChangedFilesError(t *testing.T) {
	ctx := context.Background()
	repo := settingmocks.NewMockISettingRepository(t)
	gitSvc := gitmocks.NewMockIGitService(t)
	llmSvc := llmmocks.NewMockILLMService(t)

	repo.On("First", ctx, mock.Anything).Return(nil, gorm.ErrRecordNotFound)
	gitSvc.On("GetChangedFiles", ctx, mock.Anything).
		Return(nil, pkgerr.New(500, errors.New("boom")))

	svc := NewDiffOnlyReviewMethodService(repo)
	_, err := svc.StartReviewPullRequest(ctx, newDiffOnlyPayload(gitSvc, llmSvc))
	assert.Error(t, err)
}

func TestDiffOnly_NoPatchSkipped(t *testing.T) {
	ctx := context.Background()
	repo := settingmocks.NewMockISettingRepository(t)
	gitSvc := gitmocks.NewMockIGitService(t)
	llmSvc := llmmocks.NewMockILLMService(t)

	repo.On("First", ctx, mock.Anything).Return(nil, gorm.ErrRecordNotFound)
	gitSvc.On("GetChangedFiles", ctx, mock.Anything).Return([]*gitsm.ChangedFile{
		{Path: "no-patch.go"},
	}, pkgerr.IError(nil))

	svc := NewDiffOnlyReviewMethodService(repo)
	out, err := svc.StartReviewPullRequest(ctx, newDiffOnlyPayload(gitSvc, llmSvc))
	assert.NoError(t, err)
	assert.Len(t, out.Items, 0)
	llmSvc.AssertNotCalled(t, "Complete", mock.Anything, mock.Anything)
}

func TestDiffOnly_AppendsRepositoryRule(t *testing.T) {
	ctx := context.Background()
	repo := settingmocks.NewMockISettingRepository(t)
	gitSvc := gitmocks.NewMockIGitService(t)
	llmSvc := llmmocks.NewMockILLMService(t)

	repo.On("First", ctx, mock.Anything).Return(nil, gorm.ErrRecordNotFound)
	gitSvc.On("GetChangedFiles", ctx, mock.Anything).Return([]*gitsm.ChangedFile{
		{Path: "a.go", Patch: null.StringFrom("@@ -1 +1 @@\n-foo\n+bar")},
	}, pkgerr.IError(nil))

	captured := ""
	llmSvc.On("Complete", ctx, mock.MatchedBy(func(req llmsm.CompletionRequest) bool {
		captured = req.System
		return true
	})).Return(
		&llmsm.CompletionResult{Content: `{"comments":[]}`},
		pkgerr.IError(nil),
	)

	payload := newDiffOnlyPayload(gitSvc, llmSvc)
	payload.RepositoryRule = "ALWAYS prefer fiber status constants"

	svc := NewDiffOnlyReviewMethodService(repo)
	_, err := svc.StartReviewPullRequest(ctx, payload)
	assert.NoError(t, err)
	assert.Contains(t, captured, "Repository-Specific Review Rules")
	assert.Contains(t, captured, "ALWAYS prefer fiber status constants")
}

func TestDiffOnly_AllFilesFailReturnsError(t *testing.T) {
	ctx := context.Background()
	repo := settingmocks.NewMockISettingRepository(t)
	gitSvc := gitmocks.NewMockIGitService(t)
	llmSvc := llmmocks.NewMockILLMService(t)

	repo.On("First", ctx, mock.Anything).Return(nil, gorm.ErrRecordNotFound)
	gitSvc.On("GetChangedFiles", ctx, mock.Anything).Return([]*gitsm.ChangedFile{
		{Path: "a.go", Patch: null.StringFrom("p")},
		{Path: "b.go", Patch: null.StringFrom("p")},
	}, pkgerr.IError(nil))
	llmSvc.On("Complete", ctx, mock.Anything).
		Return(nil, pkgerr.New(500, errors.New("llm down"))).Twice()

	svc := NewDiffOnlyReviewMethodService(repo)
	_, err := svc.StartReviewPullRequest(ctx, newDiffOnlyPayload(gitSvc, llmSvc))
	assert.Error(t, err)
}
