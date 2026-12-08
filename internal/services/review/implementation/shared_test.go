package implementation

import (
	"context"
	"encoding/json"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/miqdadyyy/reviewly/internal/constant"
	settingmocks "github.com/miqdadyyy/reviewly/internal/repository/setting/mocks"
	settingrpm "github.com/miqdadyyy/reviewly/internal/repository/setting/models"
	reviewsvm "github.com/miqdadyyy/reviewly/internal/services/review/models"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"gorm.io/gorm"
)

type fakeReviewMethodConfig struct {
	Model     string `json:"model"`
	MaxTokens int    `json:"max_tokens"`
}

func TestLoadMethodConfig_MissingRowReturnsZero(t *testing.T) {
	ctx := context.Background()
	repo := settingmocks.NewMockISettingRepository(t)
	repo.On("First", ctx, mock.Anything).Return(nil, gorm.ErrRecordNotFound)

	got, err := loadMethodConfig[fakeReviewMethodConfig](ctx, repo, constant.ReviewMethodDiffOnly)
	assert.NoError(t, err)
	assert.Equal(t, fakeReviewMethodConfig{}, got)
}

func TestLoadMethodConfig_HappyPath(t *testing.T) {
	ctx := context.Background()
	repo := settingmocks.NewMockISettingRepository(t)
	raw, _ := json.Marshal(fakeReviewMethodConfig{Model: "gpt-4o", MaxTokens: 1234})
	repo.On("First", ctx, mock.Anything).Return(&settingrpm.Setting{Value: string(raw)}, nil)

	got, err := loadMethodConfig[fakeReviewMethodConfig](ctx, repo, constant.ReviewMethodDiffOnly)
	assert.NoError(t, err)
	assert.Equal(t, "gpt-4o", got.Model)
	assert.Equal(t, 1234, got.MaxTokens)
}

func TestLoadMethodConfig_BadJSONIsFatal(t *testing.T) {
	ctx := context.Background()
	repo := settingmocks.NewMockISettingRepository(t)
	repo.On("First", ctx, mock.Anything).Return(&settingrpm.Setting{Value: "{not json"}, nil)

	_, err := loadMethodConfig[fakeReviewMethodConfig](ctx, repo, constant.ReviewMethodDiffOnly)
	assert.Error(t, err)
}

func TestLoadMethodConfig_UnexpectedRepoErrorPropagates(t *testing.T) {
	ctx := context.Background()
	repo := settingmocks.NewMockISettingRepository(t)
	repo.On("First", ctx, mock.Anything).Return(nil, errors.New("boom"))

	_, err := loadMethodConfig[fakeReviewMethodConfig](ctx, repo, constant.ReviewMethodDiffOnly)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "boom")
}

func TestParseLLMReviewJSON_Clean(t *testing.T) {
	raw := `{"comments":[{"file_path":"a.go","line":3,"severity":"warning","title":"t","body":"b","suggestion":"s"}]}`
	got, err := parseLLMReviewJSON(raw)
	assert.NoError(t, err)
	assert.Len(t, got.Comments, 1)
	assert.Equal(t, "a.go", got.Comments[0].FilePath)
}

func TestParseLLMReviewJSON_FencedJSON(t *testing.T) {
	raw := "```json\n{\"comments\":[]}\n```"
	got, err := parseLLMReviewJSON(raw)
	assert.NoError(t, err)
	assert.Len(t, got.Comments, 0)
}

func TestParseLLMReviewJSON_LeadingProse(t *testing.T) {
	raw := "Here you go:\n{\"comments\":[{\"file_path\":\"x\",\"line\":1,\"severity\":\"info\"}]}\n"
	got, err := parseLLMReviewJSON(raw)
	assert.NoError(t, err)
	assert.Len(t, got.Comments, 1)
}

func TestParseLLMReviewJSON_Malformed(t *testing.T) {
	_, err := parseLLMReviewJSON("not json at all")
	assert.Error(t, err)
}

func TestComposeSystemPrompt_EmptyRuleReturnsBase(t *testing.T) {
	assert.Equal(t, "BASE", composeSystemPrompt("BASE", ""))
}

func TestComposeSystemPrompt_WhitespaceRuleReturnsBase(t *testing.T) {
	assert.Equal(t, "BASE", composeSystemPrompt("BASE", "   \n\t  "))
}

func TestComposeSystemPrompt_AppendsRule(t *testing.T) {
	got := composeSystemPrompt("BASE", "no direct sql")
	assert.Contains(t, got, "BASE")
	assert.Contains(t, got, "Repository-Specific Review Rules")
	assert.Contains(t, got, "no direct sql")
}

func TestComposeSystemPrompt_AppendsSeverityFilterForSubset(t *testing.T) {
	got := composeSystemPrompt(
		"BASE",
		"",
		[]constant.ReviewIssueLevel{
			constant.ReviewIssueLevelHigh,
			constant.ReviewIssueLevelCritical,
		},
	)
	assert.Contains(t, got, "Repository Severity Filter")
	assert.Contains(t, got, "high, critical")
	assert.NotContains(t, got, "Repository-Specific Review Rules")
}

func TestFilterItemsBySeverity(t *testing.T) {
	items := []reviewsvm.ReviewPullRequestItem{
		{Level: constant.ReviewIssueLevelLow, Content: "low"},
		{Level: constant.ReviewIssueLevelMedium, Content: "medium"},
		{Level: constant.ReviewIssueLevelHigh, Content: "high"},
		{Level: constant.ReviewIssueLevelCritical, Content: "critical"},
	}
	got := filterItemsBySeverity(items, []constant.ReviewIssueLevel{
		constant.ReviewIssueLevelHigh,
		constant.ReviewIssueLevelCritical,
	})
	assert.Equal(t, []reviewsvm.ReviewPullRequestItem{
		{Level: constant.ReviewIssueLevelHigh, Content: "high"},
		{Level: constant.ReviewIssueLevelCritical, Content: "critical"},
	}, got)
}

func TestShouldIgnoreFile(t *testing.T) {
	tests := []struct {
		name     string
		filePath string
		patterns []string
		want     bool
	}{
		{name: "extension", filePath: "docs/readme.md", patterns: []string{".md"}, want: true},
		{name: "basename glob", filePath: "web/bun.lock", patterns: []string{"*.lock"}, want: true},
		{
			name:     "recursive path glob",
			filePath: "vendor/pkg/file.go",
			patterns: []string{"vendor/**"},
			want:     true,
		},
		{
			name:     "path glob",
			filePath: "internal/generated/client.go",
			patterns: []string{"internal/generated/*"},
			want:     true,
		},
		{
			name:     "non match",
			filePath: "internal/review.go",
			patterns: []string{".md", "vendor/**"},
			want:     false,
		},
		{
			name:     "empty patterns",
			filePath: "internal/review.go",
			patterns: []string{"", "   "},
			want:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, shouldIgnoreFile(tt.filePath, tt.patterns))
		})
	}
}

func TestReviewIssueLevelMeetsThreshold(t *testing.T) {
	assert.True(t, constant.ReviewIssueLevelMeetsThreshold(
		constant.ReviewIssueLevelCritical,
		constant.ReviewIssueLevelHigh,
	))
	assert.True(t, constant.ReviewIssueLevelMeetsThreshold(
		constant.ReviewIssueLevelHigh,
		constant.ReviewIssueLevelHigh,
	))
	assert.False(t, constant.ReviewIssueLevelMeetsThreshold(
		constant.ReviewIssueLevelMedium,
		constant.ReviewIssueLevelHigh,
	))
	assert.False(t, constant.ReviewIssueLevelMeetsThreshold(
		constant.ReviewIssueLevelCritical,
		constant.ReviewIssueLevelNone,
	))
}

func TestMapSeverityToLevel(t *testing.T) {
	cases := map[string]constant.ReviewIssueLevel{
		"info":    constant.ReviewIssueLevelLow,
		"warning": constant.ReviewIssueLevelMedium,
		"error":   constant.ReviewIssueLevelHigh,
		"":        constant.ReviewIssueLevelLow,
		"weird":   constant.ReviewIssueLevelLow,
	}
	for in, want := range cases {
		assert.Equal(t, want, mapSeverityToLevel(in), "severity=%q", in)
	}
}

func TestBuildItemContent_AllFields(t *testing.T) {
	got := buildItemContent(rawReviewComment{Title: "t", Body: "b", Suggestion: "s"})
	assert.Contains(t, got, "**t**")
	assert.Contains(t, got, "b")
	assert.Contains(t, got, "```suggestion")
	assert.Contains(t, got, "s")
}

func TestBuildItemContent_NoSuggestion(t *testing.T) {
	got := buildItemContent(rawReviewComment{Title: "t", Body: "b"})
	assert.Contains(t, got, "**t**")
	assert.NotContains(t, got, "suggestion")
}

func TestBuildSummaryTemplate(t *testing.T) {
	items := []reviewsvm.ReviewPullRequestItem{
		{Level: constant.ReviewIssueLevelCritical},
		{Level: constant.ReviewIssueLevelHigh},
		{Level: constant.ReviewIssueLevelHigh},
		{Level: constant.ReviewIssueLevelMedium},
		{Level: constant.ReviewIssueLevelLow},
	}
	got := buildSummaryTemplate(items)
	assert.Contains(t, got, "5 issue")
	assert.Contains(t, got, "1 critical")
	assert.Contains(t, got, "2 high")
	assert.Contains(t, got, "1 medium")
	assert.Contains(t, got, "1 low")
}

func TestBuildSummaryTemplate_NoIssues(t *testing.T) {
	got := buildSummaryTemplate(nil)
	assert.Contains(t, got, "No issues")
}

func TestRunBoundedParallel_AllSuccess(t *testing.T) {
	ctx := context.Background()
	got, errs := runBoundedParallel(
		ctx,
		[]int{1, 2, 3, 4, 5},
		2,
		func(_ context.Context, n int) (int, error) {
			return n * 10, nil
		},
	)
	assert.Len(t, errs, 0)
	assert.ElementsMatch(t, []int{10, 20, 30, 40, 50}, got)
}

func TestRunBoundedParallel_PartialFailure(t *testing.T) {
	ctx := context.Background()
	got, errs := runBoundedParallel(
		ctx,
		[]int{1, 2, 3},
		0,
		func(_ context.Context, n int) (int, error) {
			if n == 2 {
				return 0, errors.New("nope")
			}
			return n, nil
		},
	)
	assert.Len(t, errs, 1)
	assert.ElementsMatch(t, []int{1, 3}, got)
}

func TestRunBoundedParallel_RespectsLimit(t *testing.T) {
	ctx := context.Background()
	var inFlight, peak int64
	inputs := make([]int, 20)
	got, _ := runBoundedParallel(ctx, inputs, 3, func(_ context.Context, _ int) (int, error) {
		cur := atomic.AddInt64(&inFlight, 1)
		for {
			p := atomic.LoadInt64(&peak)
			if cur <= p || atomic.CompareAndSwapInt64(&peak, p, cur) {
				break
			}
		}
		time.Sleep(5 * time.Millisecond)
		atomic.AddInt64(&inFlight, -1)
		return 1, nil
	})
	assert.Len(t, got, 20)
	assert.LessOrEqual(t, peak, int64(3))
}

func TestRunBoundedParallel_ContextCancelledBeforeStart(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	got, errs := runBoundedParallel(
		ctx,
		[]int{1, 2, 3},
		2,
		func(_ context.Context, n int) (int, error) {
			return n, nil
		},
	)
	assert.Len(t, got, 0)
	assert.Len(t, errs, 0)
}

func TestLimitReviewItems_KeepsMostSevere(t *testing.T) {
	items := make([]reviewsvm.ReviewPullRequestItem, 0, constant.ReviewDefaultMaxResultItems+1)
	for i := 0; i < constant.ReviewDefaultMaxResultItems; i++ {
		items = append(items, reviewsvm.ReviewPullRequestItem{Level: constant.ReviewIssueLevelLow})
	}
	items = append(items, reviewsvm.ReviewPullRequestItem{Level: constant.ReviewIssueLevelHigh})

	got := limitReviewItems(items)

	assert.Len(t, got, constant.ReviewDefaultMaxResultItems)
	assert.Equal(t, constant.ReviewIssueLevelHigh, got[0].Level)
}
