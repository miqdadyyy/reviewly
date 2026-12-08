package implementation

import (
	"context"
	"strings"
	"sync"
	"testing"

	pkgerr "github.com/miqdadyyy/reviewly/internal/pkg/errors"
	settingmocks "github.com/miqdadyyy/reviewly/internal/repository/setting/mocks"
	gitmocks "github.com/miqdadyyy/reviewly/internal/services/git/mocks"
	gitsm "github.com/miqdadyyy/reviewly/internal/services/git/models"
	llmmocks "github.com/miqdadyyy/reviewly/internal/services/llm/mocks"
	llmsm "github.com/miqdadyyy/reviewly/internal/services/llm/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"gopkg.in/guregu/null.v4"
	"gorm.io/gorm"
)

// capturePrompts records every user prompt sent to the LLM mock.
func capturePrompts(llmSvc *llmmocks.MockILLMService, ctx context.Context, reply string) *[]string {
	var mu sync.Mutex
	prompts := &[]string{}
	llmSvc.On("Complete", ctx, mock.MatchedBy(func(req llmsm.CompletionRequest) bool {
		mu.Lock()
		defer mu.Unlock()
		*prompts = append(*prompts, req.Messages[0].Content)
		return true
	})).Return(&llmsm.CompletionResult{Content: reply}, pkgerr.IError(nil))
	return prompts
}

func promptFor(prompts []string, marker string) string {
	for _, p := range prompts {
		if strings.Contains(p, marker) {
			return p
		}
	}
	return ""
}

func TestDependencyAware_AttachesRelatedDiffsOnly(t *testing.T) {
	ctx := context.Background()
	repo := settingmocks.NewMockISettingRepository(t)
	gitSvc := gitmocks.NewMockIGitService(t)
	llmSvc := llmmocks.NewMockILLMService(t)

	repo.On("First", ctx, mock.Anything).Return(nil, gorm.ErrRecordNotFound)
	gitSvc.On("GetChangedFiles", ctx, mock.Anything).Return([]*gitsm.ChangedFile{
		{Path: "api/handler.go", Patch: null.StringFrom("+billing.Charge(ctx, 1)")},
		{Path: "billing/charge.go", Patch: null.StringFrom("+func Charge(ctx, amount, currency)")},
		{Path: "docs/readme.md", Patch: null.StringFrom("+unrelated words")},
	}, pkgerr.IError(nil))
	gitSvc.On("GetFileContent", ctx, mock.Anything).
		Return(&gitsm.FileContent{Content: []byte("full")}, pkgerr.IError(nil))
	prompts := capturePrompts(
		llmSvc, ctx,
		`{"comments":[{"file_path":"wrong.go","line":1,"severity":"error","title":"t","body":"b"}]}`,
	)

	svc := NewDependencyAwareReviewMethodService(repo)
	out, err := svc.StartReviewPullRequest(ctx, newFileByFilePayload(gitSvc, llmSvc))
	assert.NoError(t, err)
	assert.Len(t, out.Items, 3)
	assert.Len(t, *prompts, 3)

	handler := promptFor(*prompts, "File: api/handler.go\n\nDiff:\n```diff\n+billing.Charge")
	assert.Contains(t, handler, "File: billing/charge.go")
	assert.NotContains(t, handler, "docs/readme.md")

	readme := promptFor(*prompts, "File: docs/readme.md\n\nDiff:\n```diff\n+unrelated")
	assert.NotContains(t, readme, "Related changes")
	for _, item := range out.Items {
		assert.NotEqual(t, "wrong.go", item.FilePath)
	}
}

func TestRelatedDiffs_RespectsBudget(t *testing.T) {
	target := &gitsm.ChangedFile{Path: "pkg/a.go", Patch: null.StringFrom("+x")}
	other := &gitsm.ChangedFile{Path: "pkg/b.go", Patch: null.StringFrom(strings.Repeat("y", 500))}
	got := relatedDiffs(target, []*gitsm.ChangedFile{target, other}, 100)
	assert.Contains(t, got, "truncated")
	assert.Less(t, len(got), 200)
}

func TestBuildChunks(t *testing.T) {
	lines := make([]string, 300)
	for i := range lines {
		lines[i] = "code"
	}
	patch := "@@ -10,2 +10,3 @@ func a()\n+a\n@@ -20,1 +21,2 @@\n+b\n@@ -200 +202 @@\n+c"
	f := &gitsm.ChangedFile{Path: "big.go", Patch: null.StringFrom(patch)}

	chunks := buildChunks(f, lines, 10)

	// The first two hunks sit within each other's context and merge; the third is far away.
	assert.Len(t, chunks, 2)
	assert.Equal(t, 1, chunks[0].From)
	assert.Equal(t, 32, chunks[0].To)
	assert.Contains(t, chunks[0].Diff, "+a")
	assert.Contains(t, chunks[0].Diff, "+b")
	assert.Equal(t, 192, chunks[1].From)
	assert.Equal(t, 212, chunks[1].To)
	assert.True(t, strings.HasPrefix(chunks[1].Excerpt, "192: code"))
	assert.True(t, strings.HasSuffix(chunks[1].Excerpt, "212: code"))
}

func TestBuildChunks_NoHunkHeaders(t *testing.T) {
	f := &gitsm.ChangedFile{Path: "a.go", Patch: null.StringFrom("+raw")}
	chunks := buildChunks(f, []string{"x"}, 10)
	assert.Len(t, chunks, 1)
	assert.Equal(t, "+raw", chunks[0].Diff)
	assert.Empty(t, chunks[0].Excerpt)
}

func TestSemanticChunk_ReviewsEachChunkOfLargeFile(t *testing.T) {
	ctx := context.Background()
	repo := settingmocks.NewMockISettingRepository(t)
	gitSvc := gitmocks.NewMockIGitService(t)
	llmSvc := llmmocks.NewMockILLMService(t)

	// Larger than the file_by_file size limit, which would skip it.
	big := strings.Repeat("line\n", 100000)
	repo.On("First", ctx, mock.Anything).Return(nil, gorm.ErrRecordNotFound)
	gitSvc.On("GetChangedFiles", ctx, mock.Anything).Return([]*gitsm.ChangedFile{
		{Path: "big.go", Patch: null.StringFrom("@@ -5 +5 @@\n+a\n@@ -9000 +9000 @@\n+b")},
	}, pkgerr.IError(nil))
	gitSvc.On("GetFileContent", ctx, mock.Anything).
		Return(&gitsm.FileContent{Content: []byte(big)}, pkgerr.IError(nil))
	prompts := capturePrompts(
		llmSvc, ctx,
		`{"comments":[{"line":5,"severity":"warning","title":"t","body":"b"}]}`,
	)

	svc := NewSemanticChunkReviewMethodService(repo)
	out, err := svc.StartReviewPullRequest(ctx, newFileByFilePayload(gitSvc, llmSvc))
	assert.NoError(t, err)
	assert.Len(t, *prompts, 2)
	assert.Len(t, out.Items, 2)
	assert.Equal(t, "big.go", out.Items[0].FilePath)
	for _, p := range *prompts {
		assert.Contains(t, p, "Surrounding code")
		assert.Less(t, len(p), 5000)
	}
}

func TestSemanticChunk_FallsBackToDiffWhenFileUnavailable(t *testing.T) {
	ctx := context.Background()
	repo := settingmocks.NewMockISettingRepository(t)
	gitSvc := gitmocks.NewMockIGitService(t)
	llmSvc := llmmocks.NewMockILLMService(t)

	repo.On("First", ctx, mock.Anything).Return(nil, gorm.ErrRecordNotFound)
	gitSvc.On("GetChangedFiles", ctx, mock.Anything).Return([]*gitsm.ChangedFile{
		{Path: "a.go", Patch: null.StringFrom("@@ -1 +1 @@\n+a")},
	}, pkgerr.IError(nil))
	gitSvc.On("GetFileContent", ctx, mock.Anything).
		Return(nil, pkgerr.New(500, assert.AnError))
	prompts := capturePrompts(llmSvc, ctx, `{"comments":[]}`)

	svc := NewSemanticChunkReviewMethodService(repo)
	out, err := svc.StartReviewPullRequest(ctx, newFileByFilePayload(gitSvc, llmSvc))
	assert.NoError(t, err)
	assert.Empty(t, out.Items)
	assert.Len(t, *prompts, 1)
	assert.NotContains(t, (*prompts)[0], "Surrounding code")
}
