package implementation

import (
	"context"
	"strings"
	"testing"

	"github.com/miqdadyyy/reviewly/internal/constant"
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

func newTwoPassPayload(
	gitSvc *gitmocks.MockIGitService,
	llmSvc *llmmocks.MockILLMService,
) reviewsvm.StartReviewPullRequestPayload {
	return reviewsvm.StartReviewPullRequestPayload{
		PullRequest:    &gitsm.PullRequest{Number: 9, HeadSHA: "sha"},
		PullRequestRef: gitsm.PullRequestRef{Owner: "o", Repo: "r", Number: 9},
		GitService:     gitSvc,
		LLMService:     llmSvc,
	}
}

func TestTwoPass_TriageSkipAllSkipsPass2(t *testing.T) {
	ctx := context.Background()
	repo := settingmocks.NewMockISettingRepository(t)
	gitSvc := gitmocks.NewMockIGitService(t)
	llmSvc := llmmocks.NewMockILLMService(t)

	repo.On("First", ctx, mock.Anything).Return(nil, gorm.ErrRecordNotFound)
	gitSvc.On("GetChangedFiles", ctx, mock.Anything).Return([]*gitsm.ChangedFile{
		{Path: "a.go", Patch: null.StringFrom("p")},
		{Path: "b.go", Patch: null.StringFrom("p")},
	}, pkgerr.IError(nil))
	llmSvc.On("Complete", ctx, mock.Anything).Return(
		&llmsm.CompletionResult{Content: "SKIP"},
		pkgerr.IError(nil),
	).Twice()

	svc := NewTwoPassReviewMethodService(repo)
	out, err := svc.StartReviewPullRequest(ctx, newTwoPassPayload(gitSvc, llmSvc))
	assert.NoError(t, err)
	assert.Len(t, out.Items, 0)
}

func TestTwoPass_CriticalUpgradesLevel(t *testing.T) {
	ctx := context.Background()
	repo := settingmocks.NewMockISettingRepository(t)
	gitSvc := gitmocks.NewMockIGitService(t)
	llmSvc := llmmocks.NewMockILLMService(t)

	repo.On("First", ctx, mock.Anything).Return(nil, gorm.ErrRecordNotFound)
	gitSvc.On("GetChangedFiles", ctx, mock.Anything).Return([]*gitsm.ChangedFile{
		{Path: "x.go", Patch: null.StringFrom("p")},
	}, pkgerr.IError(nil))
	gitSvc.On("GetFileContent", ctx, mock.Anything).Return(
		&gitsm.FileContent{Path: "x.go", Content: []byte("package x")},
		pkgerr.IError(nil),
	)
	llmSvc.On("Complete", ctx, mock.MatchedBy(func(req llmsm.CompletionRequest) bool {
		for _, m := range req.Messages {
			if strings.Contains(m.Content, "SKIP|FLAG|CRITICAL") {
				return true
			}
		}
		return false
	})).Return(&llmsm.CompletionResult{Content: "CRITICAL"}, pkgerr.IError(nil)).Once()
	llmSvc.On("Complete", ctx, mock.MatchedBy(func(req llmsm.CompletionRequest) bool {
		for _, m := range req.Messages {
			if strings.Contains(m.Content, "Full file:") {
				return true
			}
		}
		return false
	})).Return(&llmsm.CompletionResult{
		Content: `{"comments":[{"file_path":"x.go","line":3,"severity":"error","title":"t","body":"b"}]}`,
	}, pkgerr.IError(nil)).Once()

	svc := NewTwoPassReviewMethodService(repo)
	out, err := svc.StartReviewPullRequest(ctx, newTwoPassPayload(gitSvc, llmSvc))
	assert.NoError(t, err)
	assert.Len(t, out.Items, 1)
	assert.Equal(t, constant.ReviewIssueLevelCritical, out.Items[0].Level)
}
