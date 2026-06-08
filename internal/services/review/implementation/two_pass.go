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

type twoPassConfig struct {
	TriageModel       string  `json:"triage_model"`
	AdvancedModel     string  `json:"advanced_model"`
	TriageMaxTokens   int     `json:"triage_max_tokens"`
	AdvancedMaxTokens int     `json:"advanced_max_tokens"`
	Temperature       float64 `json:"temperature"`
	MaxParallelFiles  int     `json:"max_parallel_files"`
	MaxFileBytes      int     `json:"max_file_bytes"`
}

type triageOutcome struct {
	File    *gitsm.ChangedFile
	Verdict string
	Usage   llmsm.TokenUsage
}

type TwoPassReviewMethodService struct {
	settingRepository settingrp.ISettingRepository
}

func NewTwoPassReviewMethodService(
	settingRepository settingrp.ISettingRepository,
) reviewsv.IReviewMethodService {
	return &TwoPassReviewMethodService{settingRepository: settingRepository}
}

func (r *TwoPassReviewMethodService) StartReviewPullRequest(
	ctx context.Context,
	payload reviewsvm.StartReviewPullRequestPayload,
) (reviewsvm.StartReviewPullRequestResult, error) {
	logger := log.WithContext(ctx)

	cfg, err := loadMethodConfig[twoPassConfig](
		ctx,
		r.settingRepository,
		constant.ReviewMethodTwoPass,
	)
	if err != nil {
		logger.Errorf("review two_pass: load config: %s", err.Error())
		return reviewsvm.StartReviewPullRequestResult{}, err
	}
	limit := normalizeParallelLimit(cfg.MaxParallelFiles)
	maxBytes := normalizeMaxFileBytes(cfg.MaxFileBytes)

	files, errs := payload.GitService.GetChangedFiles(ctx, payload.PullRequestRef)
	if errs != nil {
		logger.Errorf("review two_pass: get changed files: %s", errs.Error())
		return reviewsvm.StartReviewPullRequestResult{}, fmt.Errorf("get changed files: %w", errs)
	}
	logger.Infof("review two_pass: start pr=%d files=%d", payload.PullRequestRef.Number, len(files))

	triageResults, _ := runBoundedParallel(
		ctx,
		files,
		limit,
		func(ctx context.Context, f *gitsm.ChangedFile) (triageOutcome, error) {
			if shouldIgnoreFile(f.Path, payload.IgnoredFileTypes) {
				log.WithContext(ctx).Warnf("review two_pass: skip %s (ignored file type)", f.Path)
				return triageOutcome{File: f, Verdict: constant.ReviewTriageVerdictSkip}, nil
			}
			if !f.Patch.Valid || strings.TrimSpace(f.Patch.String) == "" ||
				f.ChangeType == constant.GitFileChangeRemoved {
				return triageOutcome{File: f, Verdict: constant.ReviewTriageVerdictSkip}, nil
			}
			req := llmsm.CompletionRequest{
				System: constant.ReviewTwoPassTriageSystemPrompt,
				Messages: []llmsm.Message{
					{
						Role: "user",
						Content: fmt.Sprintf(
							constant.ReviewTwoPassTriageUserPromptTemplate,
							f.Path,
							f.Patch.String,
						),
					},
				},
				Model:       cfg.TriageModel,
				MaxTokens:   cfg.TriageMaxTokens,
				Temperature: cfg.Temperature,
			}
			res, llmErr := payload.LLMService.Complete(ctx, req)
			if llmErr != nil {
				log.WithContext(ctx).
					Warnf("review two_pass: triage llm error on %s: %s", f.Path, llmErr.Error())
				return triageOutcome{}, llmErr
			}
			verdict := normalizeTriageVerdict("")
			if res != nil {
				verdict = normalizeTriageVerdict(res.Content)
			}
			outcome := triageOutcome{File: f, Verdict: verdict}
			if res != nil {
				outcome.Usage = res.Usage
			}
			return outcome, nil
		},
	)

	var flagged []triageOutcome
	var usages []llmsm.TokenUsage
	for _, result := range triageResults {
		usages = append(usages, result.Usage)
		if result.Verdict == constant.ReviewTriageVerdictFlag ||
			result.Verdict == constant.ReviewTriageVerdictCritical {
			flagged = append(flagged, result)
		}
	}
	logger.Infof("review two_pass: flagged %d/%d", len(flagged), len(files))
	if len(flagged) == 0 {
		return reviewsvm.StartReviewPullRequestResult{
			Summary: buildSummaryTemplate(nil),
			Usage:   aggregateTokenUsage(usages...),
		}, nil
	}

	deepResults, perInputErrs := runBoundedParallel(
		ctx,
		flagged,
		limit,
		func(ctx context.Context, outcome triageOutcome) (reviewChunk, error) {
			l := log.WithContext(ctx)
			f := outcome.File
			content, fileErr := payload.GitService.GetFileContent(
				ctx,
				fileContentRef(payload, f.Path),
			)
			if fileErr != nil {
				l.Warnf("review two_pass: fetch %s: %s", f.Path, fileErr.Error())
				return reviewChunk{}, fileErr
			}
			if content == nil {
				return reviewChunk{}, nil
			}
			if len(content.Content) > maxBytes || bytes.IndexByte(content.Content, 0) >= 0 {
				l.Warnf("review two_pass: skip %s (oversized/binary)", f.Path)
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
						"%s\n\nTriage verdict: %s\n\nFile: %s\n\nDiff:\n```diff\n%s\n```\n\nFull file:\n```\n%s\n```",
						constant.ReviewDefaultUserPromptHeader,
						outcome.Verdict,
						f.Path,
						f.Patch.String,
						string(content.Content),
					),
				}},
				Model:       cfg.AdvancedModel,
				MaxTokens:   cfg.AdvancedMaxTokens,
				Temperature: cfg.Temperature,
			}
			res, llmErr := payload.LLMService.Complete(ctx, req)
			if llmErr != nil {
				l.Warnf("review two_pass: deep llm error on %s: %s", f.Path, llmErr.Error())
				return reviewChunk{}, llmErr
			}
			if res == nil || strings.TrimSpace(res.Content) == "" {
				return reviewChunk{}, nil
			}
			parsed, parseErr := parseLLMReviewJSON(res.Content)
			if parseErr != nil {
				l.Warnf("review two_pass: parse json on %s: %s", f.Path, parseErr.Error())
				return reviewChunk{}, parseErr
			}
			items := toReviewItems(parsed)
			for i := range items {
				items[i].FilePath = f.Path
				if outcome.Verdict == constant.ReviewTriageVerdictCritical {
					items[i].Level = constant.ReviewIssueLevelCritical
				}
			}
			items = filterItemsBySeverity(items, payload.Severities)
			return reviewChunk{Items: items, Summary: parsed.Summary, Usage: res.Usage}, nil
		},
	)

	var items []reviewsvm.ReviewPullRequestItem
	var summaries []string
	for _, result := range deepResults {
		items = append(items, result.Items...)
		summaries = append(summaries, result.Summary)
		usages = append(usages, result.Usage)
	}
	items = limitReviewItems(items)
	if len(flagged) > 0 && len(perInputErrs) == len(flagged) {
		return reviewsvm.StartReviewPullRequestResult{}, fmt.Errorf(
			"review two_pass: all %d flagged files failed in pass 2",
			len(flagged),
		)
	}

	logger.Infof("review two_pass: done items=%d failures=%d", len(items), len(perInputErrs))
	return reviewsvm.StartReviewPullRequestResult{
		Summary: buildSummaryTemplate(items, summaries...),
		Items:   items,
		Usage:   aggregateTokenUsage(usages...),
	}, nil
}

func normalizeTriageVerdict(raw string) string {
	verdict := strings.ToUpper(strings.TrimSpace(raw))
	switch {
	case strings.HasPrefix(verdict, constant.ReviewTriageVerdictCritical):
		return constant.ReviewTriageVerdictCritical
	case strings.HasPrefix(verdict, constant.ReviewTriageVerdictSkip):
		return constant.ReviewTriageVerdictSkip
	case strings.HasPrefix(verdict, constant.ReviewTriageVerdictFlag):
		return constant.ReviewTriageVerdictFlag
	default:
		return constant.ReviewTriageVerdictFlag
	}
}
