package implementation

import (
	"bytes"
	"context"
	"fmt"
	"strings"

	"github.com/miqdadyyy/reviewly/internal/constant"
	"github.com/miqdadyyy/reviewly/internal/pkg/log"
	gitsm "github.com/miqdadyyy/reviewly/internal/services/git/models"
	llmsm "github.com/miqdadyyy/reviewly/internal/services/llm/models"
	reviewsvm "github.com/miqdadyyy/reviewly/internal/services/review/models"
)

// methodConfig is the stored settings shape shared by the single-pass methods.
// Each method reads only the fields it exposes in its settings definition.
type methodConfig struct {
	Model            string  `json:"model"`
	MaxTokens        int     `json:"max_tokens"`
	Temperature      float64 `json:"temperature"`
	MaxParallelFiles int     `json:"max_parallel_files"`
	MaxFileBytes     int     `json:"max_file_bytes"`
	MaxContextBytes  int     `json:"max_context_bytes"`
	ContextLines     int     `json:"context_lines"`
}

type llmParams struct {
	Model       string
	MaxTokens   int
	Temperature float64
}

func (c methodConfig) llm() llmParams {
	return llmParams{Model: c.Model, MaxTokens: c.MaxTokens, Temperature: c.Temperature}
}

// loadReviewableFiles fetches the PR's changed files and drops the ones no
// method can review: ignored types, removed files and files without a patch.
func loadReviewableFiles(
	ctx context.Context,
	payload reviewsvm.StartReviewPullRequestPayload,
) ([]*gitsm.ChangedFile, error) {
	files, errs := payload.GitService.GetChangedFiles(ctx, payload.PullRequestRef)
	if errs != nil {
		return nil, fmt.Errorf("get changed files: %w", errs)
	}
	reviewable := make([]*gitsm.ChangedFile, 0, len(files))
	for _, f := range files {
		if shouldIgnoreFile(f.Path, payload.IgnoredFileTypes) ||
			f.ChangeType == constant.GitFileChangeRemoved ||
			!f.Patch.Valid || strings.TrimSpace(f.Patch.String) == "" {
			continue
		}
		reviewable = append(reviewable, f)
	}
	return reviewable, nil
}

// loadFileText returns the file at the PR head. ok is false when the file is
// missing, binary, or larger than maxBytes (maxBytes <= 0 disables the limit).
func loadFileText(
	ctx context.Context,
	payload reviewsvm.StartReviewPullRequestPayload,
	path string,
	maxBytes int,
) (text string, ok bool, err error) {
	content, errs := payload.GitService.GetFileContent(ctx, gitsm.FileContentRef{
		Owner:     payload.PullRequestRef.Owner,
		Repo:      payload.PullRequestRef.Repo,
		ProjectID: payload.PullRequestRef.ProjectID,
		Workspace: payload.PullRequestRef.Workspace,
		Path:      path,
		Ref:       payload.PullRequest.HeadSHA,
	})
	if errs != nil {
		return "", false, errs
	}
	if content == nil ||
		(maxBytes > 0 && len(content.Content) > maxBytes) ||
		bytes.IndexByte(content.Content, 0) >= 0 {
		return "", false, nil
	}
	return string(content.Content), true, nil
}

func diffPrompt(f *gitsm.ChangedFile) string {
	return fmt.Sprintf("File: %s\n\nDiff:\n```diff\n%s\n```", f.Path, f.Patch.String)
}

func fullFilePrompt(text string) string {
	return "\n\nFull file:\n```\n" + text + "\n```"
}

// requestReview runs one review completion for filePath and parses the result.
func requestReview(
	ctx context.Context,
	payload reviewsvm.StartReviewPullRequestPayload,
	params llmParams,
	filePath string,
	userContent string,
) (reviewChunk, error) {
	res, errs := payload.LLMService.Complete(ctx, llmsm.CompletionRequest{
		System: composeSystemPrompt(
			constant.ReviewDefaultSystemPrompt,
			payload.RepositoryRule,
			payload.Severities,
		),
		Messages: []llmsm.Message{{
			Role:    "user",
			Content: constant.ReviewDefaultUserPromptHeader + "\n\n" + userContent,
		}},
		Model:       params.Model,
		MaxTokens:   params.MaxTokens,
		Temperature: params.Temperature,
	})
	if errs != nil {
		return reviewChunk{}, errs
	}
	if res == nil || strings.TrimSpace(res.Content) == "" {
		return reviewChunk{}, nil
	}
	parsed, err := parseLLMReviewJSON(res.Content)
	if err != nil {
		return reviewChunk{}, err
	}
	// The model reviews one file per call; never trust the path it echoes back.
	for i := range parsed.Comments {
		parsed.Comments[i].FilePath = filePath
	}
	return reviewChunk{Items: toReviewItems(parsed), Summary: parsed.Summary, Usage: res.Usage}, nil
}

// runReviews fans work out over inputs and merges the chunks into one result.
// It fails only when every input failed, so one bad file cannot sink a review.
func runReviews[I any](
	ctx context.Context,
	method constant.ReviewMethod,
	payload reviewsvm.StartReviewPullRequestPayload,
	inputs []I,
	limit int,
	work func(ctx context.Context, in I) (reviewChunk, error),
) (reviewsvm.StartReviewPullRequestResult, error) {
	logger := log.WithContext(ctx)
	chunks, perInputErrs := runBoundedParallel(ctx, inputs, normalizeParallelLimit(limit), work)
	for _, err := range perInputErrs {
		logger.Warnf("review %s: %s", method, err.Error())
	}
	if len(inputs) > 0 && len(perInputErrs) == len(inputs) {
		return reviewsvm.StartReviewPullRequestResult{}, fmt.Errorf(
			"review %s: all %d review calls failed",
			method,
			len(inputs),
		)
	}

	var items []reviewsvm.ReviewPullRequestItem
	var summaries []string
	var usages []llmsm.TokenUsage
	for _, chunk := range chunks {
		items = append(items, chunk.Items...)
		summaries = append(summaries, chunk.Summary)
		usages = append(usages, chunk.Usage)
	}
	items = limitReviewItems(filterItemsBySeverity(items, payload.Severities))

	logger.Infof(
		"review %s: done pr=%d calls=%d items=%d failures=%d",
		method,
		payload.PullRequestRef.Number,
		len(inputs),
		len(items),
		len(perInputErrs),
	)
	return reviewsvm.StartReviewPullRequestResult{
		Summary: buildSummaryTemplate(items, summaries...),
		Items:   items,
		Usage:   aggregateTokenUsage(usages...),
	}, nil
}

// fileError keeps the failing path in the per-input error that runReviews logs.
func fileError(path string, err error) error {
	return fmt.Errorf("%s: %w", path, err)
}
