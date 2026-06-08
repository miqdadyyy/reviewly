package implementation

import (
	"bytes"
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

type fileByFileConfig struct {
	Model            string  `json:"model"`
	MaxTokens        int     `json:"max_tokens"`
	Temperature      float64 `json:"temperature"`
	MaxParallelFiles int     `json:"max_parallel_files"`
	MaxFileBytes     int     `json:"max_file_bytes"`
}

type FileByFileReviewMethodService struct {
	settingRepository settingrp.ISettingRepository
}

func NewFileByFileReviewMethodService(
	settingRepository settingrp.ISettingRepository,
) reviewsv.IReviewMethodService {
	return &FileByFileReviewMethodService{settingRepository: settingRepository}
}

func (r *FileByFileReviewMethodService) StartReviewPullRequest(
	ctx context.Context,
	payload reviewsvm.StartReviewPullRequestPayload,
) (reviewsvm.StartReviewPullRequestResult, error) {
	logger := log.WithContext(ctx)

	cfg, err := loadMethodConfig[fileByFileConfig](
		ctx,
		r.settingRepository,
		constant.ReviewMethodFileByFile,
	)
	if err != nil {
		logger.Errorf("review file_by_file: load config: %s", err.Error())
		return reviewsvm.StartReviewPullRequestResult{}, err
	}
	maxBytes := normalizeMaxFileBytes(cfg.MaxFileBytes)

	files, errs := payload.GitService.GetChangedFiles(ctx, payload.PullRequestRef)
	if errs != nil {
		logger.Errorf("review file_by_file: get changed files: %s", errs.Error())
		return reviewsvm.StartReviewPullRequestResult{}, fmt.Errorf("get changed files: %w", errs)
	}
	logger.Infof(
		"review file_by_file: start pr=%d files=%d",
		payload.PullRequestRef.Number,
		len(files),
	)

	results, perInputErrs := runBoundedParallel(
		ctx,
		files,
		normalizeParallelLimit(cfg.MaxParallelFiles),
		func(ctx context.Context, f *gitsm.ChangedFile) (reviewChunk, error) {
			l := log.WithContext(ctx)
			if shouldIgnoreFile(f.Path, payload.IgnoredFileTypes) {
				l.Warnf("review file_by_file: skip %s (ignored file type)", f.Path)
				return reviewChunk{}, nil
			}
			if !f.Patch.Valid || strings.TrimSpace(f.Patch.String) == "" {
				l.Warnf("review file_by_file: skip %s (no patch)", f.Path)
				return reviewChunk{}, nil
			}
			if f.ChangeType == constant.GitFileChangeRemoved {
				return reviewChunk{}, nil
			}

			content, fileErr := payload.GitService.GetFileContent(
				ctx,
				fileContentRef(payload, f.Path),
			)
			if fileErr != nil {
				l.Warnf("review file_by_file: fetch %s: %s", f.Path, fileErr.Error())
				return reviewChunk{}, fileErr
			}
			if content == nil {
				l.Warnf("review file_by_file: nil content %s", f.Path)
				return reviewChunk{}, nil
			}
			if len(content.Content) > maxBytes {
				l.Warnf(
					"review file_by_file: skip %s (oversized %d > %d)",
					f.Path,
					len(content.Content),
					maxBytes,
				)
				return reviewChunk{}, nil
			}
			if bytes.IndexByte(content.Content, 0) >= 0 {
				l.Warnf("review file_by_file: skip %s (binary)", f.Path)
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
						"%s\n\nFile: %s\n\nDiff:\n```diff\n%s\n```\n\nFull file:\n```\n%s\n```",
						constant.ReviewDefaultUserPromptHeader,
						f.Path,
						f.Patch.String,
						string(content.Content),
					),
				}},
				Model:       cfg.Model,
				MaxTokens:   cfg.MaxTokens,
				Temperature: cfg.Temperature,
			}
			res, llmErr := payload.LLMService.Complete(ctx, req)
			if llmErr != nil {
				l.Warnf("review file_by_file: llm error on %s: %s", f.Path, llmErr.Error())
				return reviewChunk{}, llmErr
			}
			if res == nil || strings.TrimSpace(res.Content) == "" {
				l.Warnf("review file_by_file: empty llm response on %s", f.Path)
				return reviewChunk{}, nil
			}

			parsed, parseErr := parseLLMReviewJSON(res.Content)
			if parseErr != nil {
				l.Warnf("review file_by_file: parse json on %s: %s", f.Path, parseErr.Error())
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
			"review file_by_file: all %d files failed",
			attempted,
		)
	}

	logger.Infof("review file_by_file: done items=%d failures=%d", len(items), len(perInputErrs))
	return reviewsvm.StartReviewPullRequestResult{
		Summary: buildSummaryTemplate(items, summaries...),
		Items:   items,
		Usage:   aggregateTokenUsage(usages...),
	}, nil
}

func fileContentRef(
	payload reviewsvm.StartReviewPullRequestPayload,
	path string,
) gitsm.FileContentRef {
	return gitsm.FileContentRef{
		Owner:     payload.PullRequestRef.Owner,
		Repo:      payload.PullRequestRef.Repo,
		ProjectID: payload.PullRequestRef.ProjectID,
		Workspace: payload.PullRequestRef.Workspace,
		Path:      path,
		Ref:       payload.PullRequest.HeadSHA,
	}
}
