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

func newFileByFilePayload(
	gitSvc *gitmocks.MockIGitService,
	llmSvc *llmmocks.MockILLMService,
) reviewsvm.StartReviewPullRequestPayload {
	return reviewsvm.StartReviewPullRequestPayload{
		PullRequest:    &gitsm.PullRequest{Number: 7, HeadSHA: "head"},
		PullRequestRef: gitsm.PullRequestRef{Owner: "o", Repo: "r", Number: 7},
		GitService:     gitSvc,
		LLMService:     llmSvc,
	}
}

func TestFileByFile_Happy(t *testing.T) {
	ctx := context.Background()
	repo := settingmocks.NewMockISettingRepository(t)
	gitSvc := gitmocks.NewMockIGitService(t)
	llmSvc := llmmocks.NewMockILLMService(t)

	repo.On("First", ctx, mock.Anything).Return(nil, gorm.ErrRecordNotFound)
	gitSvc.On("GetChangedFiles", ctx, mock.Anything).Return([]*gitsm.ChangedFile{
		{Path: "a.go", Patch: null.StringFrom("p")},
	}, pkgerr.IError(nil))
	gitSvc.On("GetFileContent", ctx, mock.MatchedBy(func(ref gitsm.FileContentRef) bool {
		return ref.Path == "a.go" && ref.Ref == "head"
	})).Return(&gitsm.FileContent{Path: "a.go", Content: []byte("package main\n")}, pkgerr.IError(nil))
	llmSvc.On("Complete", ctx, mock.Anything).Return(
		&llmsm.CompletionResult{
			Content: `{"comments":[{"file_path":"a.go","line":2,"severity":"error","title":"t","body":"b"}]}`,
		},
		pkgerr.IError(nil),
	)

	svc := NewFileByFileReviewMethodService(repo)
	out, err := svc.StartReviewPullRequest(ctx, newFileByFilePayload(gitSvc, llmSvc))
	assert.NoError(t, err)
	assert.Len(t, out.Items, 1)
	assert.Equal(t, "a.go", out.Items[0].FilePath)
}

func TestFileByFile_SkipBinary(t *testing.T) {
	ctx := context.Background()
	repo := settingmocks.NewMockISettingRepository(t)
	gitSvc := gitmocks.NewMockIGitService(t)
	llmSvc := llmmocks.NewMockILLMService(t)

	repo.On("First", ctx, mock.Anything).Return(nil, gorm.ErrRecordNotFound)
	gitSvc.On("GetChangedFiles", ctx, mock.Anything).Return([]*gitsm.ChangedFile{
		{Path: "img.png", Patch: null.StringFrom("p")},
	}, pkgerr.IError(nil))
	gitSvc.On("GetFileContent", ctx, mock.Anything).Return(
		&gitsm.FileContent{Path: "img.png", Content: []byte{0x00, 0x01, 0x02}},
		pkgerr.IError(nil),
	)

	svc := NewFileByFileReviewMethodService(repo)
	out, err := svc.StartReviewPullRequest(ctx, newFileByFilePayload(gitSvc, llmSvc))
	assert.NoError(t, err)
	assert.Len(t, out.Items, 0)
	llmSvc.AssertNotCalled(t, "Complete", mock.Anything, mock.Anything)
}

func TestFileByFile_AllFilesFailReturnsError(t *testing.T) {
	ctx := context.Background()
	repo := settingmocks.NewMockISettingRepository(t)
	gitSvc := gitmocks.NewMockIGitService(t)
	llmSvc := llmmocks.NewMockILLMService(t)

	repo.On("First", ctx, mock.Anything).Return(nil, gorm.ErrRecordNotFound)
	gitSvc.On("GetChangedFiles", ctx, mock.Anything).Return([]*gitsm.ChangedFile{
		{Path: "a.go", Patch: null.StringFrom("p")},
	}, pkgerr.IError(nil))
	gitSvc.On("GetFileContent", ctx, mock.Anything).
		Return(nil, pkgerr.New(500, errors.New("boom")))

	svc := NewFileByFileReviewMethodService(repo)
	_, err := svc.StartReviewPullRequest(ctx, newFileByFilePayload(gitSvc, llmSvc))
	assert.Error(t, err)
}
