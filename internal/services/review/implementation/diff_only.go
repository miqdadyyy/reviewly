package implementation

import (
	"context"
	"fmt"
	"strings"

	"github.com/miqdadyyy/reviewly/internal/constant"
	"github.com/miqdadyyy/reviewly/internal/pkg/log"
	settingrp "github.com/miqdadyyy/reviewly/internal/repository/setting"
	gitsm "github.com/miqdadyyy/reviewly/internal/services/git/models"
	llmsm "github.com/miqdadyyy/reviewly/internal/services/llm/models"
	reviewsv "github.com/miqdadyyy/reviewly/internal/services/review"
	reviewsvm "github.com/miqdadyyy/reviewly/internal/services/review/models"
)

type diffOnlyConfig struct {
	Model            string  `json:"model"`
	MaxTokens        int     `json:"max_tokens"`
	Temperature      float64 `json:"temperature"`
	MaxParallelFiles int     `json:"max_parallel_files"`
}

type DiffOnlyReviewMethodService struct {
	settingRepository settingrp.ISettingRepository
}

func NewDiffOnlyReviewMethodService(
	settingRepository settingrp.ISettingRepository,
) reviewsv.IReviewMethodService {
	return &DiffOnlyReviewMethodService{settingRepository: settingRepository}
}

func (r *DiffOnlyReviewMethodService) StartReviewPullRequest(
	ctx context.Context,
	payload reviewsvm.StartReviewPullRequestPayload,
) (reviewsvm.StartReviewPullRequestResult, error) {
	logger := log.WithContext(ctx)

	cfg, err := loadMethodConfig[diffOnlyConfig](
		ctx,
		r.settingRepository,
		constant.ReviewMethodDiffOnly,
	)
	if err != nil {
		logger.Errorf("review diff_only: load config: %s", err.Error())
		return reviewsvm.StartReviewPullRequestResult{}, err
	}

	files, errs := payload.GitService.GetChangedFiles(ctx, payload.PullRequestRef)
	if errs != nil {
		logger.Errorf("review diff_only: get changed files: %s", errs.Error())
		return reviewsvm.StartReviewPullRequestResult{}, fmt.Errorf("get changed files: %w", errs)
	}
	logger.Infof(
		"review diff_only: start pr=%d files=%d",
		payload.PullRequestRef.Number,
		len(files),
	)

	results, perInputErrs := runBoundedParallel(
		ctx,
		files,
		normalizeParallelLimit(cfg.MaxParallelFiles),
		func(ctx context.Context, f *gitsm.ChangedFile) (reviewChunk, error) {
			if shouldIgnoreFile(f.Path, payload.IgnoredFileTypes) {
				log.WithContext(ctx).Warnf("review diff_only: skip %s (ignored file type)", f.Path)
				return reviewChunk{}, nil
			}
			if !f.Patch.Valid || strings.TrimSpace(f.Patch.String) == "" {
				log.WithContext(ctx).Warnf("review diff_only: skip %s (no patch)", f.Path)
				return reviewChunk{}, nil
			}
			if f.ChangeType == constant.GitFileChangeRemoved {
				return reviewChunk{}, nil
			}

			req := llmsm.CompletionRequest{
				System: composeSystemPrompt(
					constant.ReviewDefaultSystemPrompt,
					payload.RepositoryRule,
					payload.Severities,
				),
				Messages: []llmsm.Message{{
					Role: "user",
					Content: fmt.Sprintf(
						"%s\n\nFile: %s\n\nDiff:\n```diff\n%s\n```",
						constant.ReviewDefaultUserPromptHeader,
						f.Path,
						f.Patch.String,
					),
				}},
				Model:       cfg.Model,
				MaxTokens:   cfg.MaxTokens,
				Temperature: cfg.Temperature,
			}

			res, llmErr := payload.LLMService.Complete(ctx, req)
			if llmErr != nil {
				log.WithContext(ctx).
					Warnf("review diff_only: llm error on %s: %s", f.Path, llmErr.Error())
				return reviewChunk{}, llmErr
			}
			if res == nil || strings.TrimSpace(res.Content) == "" {
				log.WithContext(ctx).Warnf("review diff_only: empty llm response on %s", f.Path)
				return reviewChunk{}, nil
			}

			parsed, parseErr := parseLLMReviewJSON(res.Content)
			if parseErr != nil {
				log.WithContext(ctx).
					Warnf("review diff_only: parse json on %s: %s", f.Path, parseErr.Error())
				return reviewChunk{}, parseErr
			}
			for i := range parsed.Comments {
				parsed.Comments[i].FilePath = f.Path
			}
			items := filterItemsBySeverity(toReviewItems(parsed), payload.Severities)
			return reviewChunk{
				Items:   items,
				Summary: parsed.Summary,
				Usage:   res.Usage,
			}, nil
		},
	)

	var items []reviewsvm.ReviewPullRequestItem
	var summaries []string
	var usages []llmsm.TokenUsage
	for _, result := range results {
		items = append(items, result.Items...)
		summaries = append(summaries, result.Summary)
		usages = append(usages, result.Usage)
	}
	items = limitReviewItems(items)

	attempted := 0
	for _, f := range files {
		if shouldIgnoreFile(f.Path, payload.IgnoredFileTypes) {
			continue
		}
		if f.Patch.Valid && strings.TrimSpace(f.Patch.String) != "" &&
			f.ChangeType != constant.GitFileChangeRemoved {
			attempted++
		}
	}
	if attempted > 0 && len(perInputErrs) == attempted {
		return reviewsvm.StartReviewPullRequestResult{}, fmt.Errorf(
			"review diff_only: all %d files failed",
			attempted,
		)
	}

	logger.Infof("review diff_only: done items=%d failures=%d", len(items), len(perInputErrs))
	return reviewsvm.StartReviewPullRequestResult{
		Summary: buildSummaryTemplate(items, summaries...),
		Items:   items,
		Usage:   aggregateTokenUsage(usages...),
	}, nil
}
