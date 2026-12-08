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

// TwoPassReviewMethodService triages every changed file with a cheap call,
// then deep-reviews only the flagged files with their full content.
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
	method := constant.ReviewMethodTwoPass

	cfg, err := loadMethodConfig[twoPassConfig](ctx, r.settingRepository, method)
	if err != nil {
		logger.Errorf("review %s: load config: %s", method, err.Error())
		return reviewsvm.StartReviewPullRequestResult{}, err
	}
	files, err := loadReviewableFiles(ctx, payload)
	if err != nil {
		logger.Errorf("review %s: %s", method, err.Error())
		return reviewsvm.StartReviewPullRequestResult{}, err
	}
	maxBytes := normalizeMaxFileBytes(cfg.MaxFileBytes)

	// A file whose triage call fails is dropped rather than failing the review.
	triaged, triageErrs := runBoundedParallel(
		ctx,
		files,
		normalizeParallelLimit(cfg.MaxParallelFiles),
		func(ctx context.Context, f *gitsm.ChangedFile) (triageOutcome, error) {
			res, errs := payload.LLMService.Complete(ctx, llmsm.CompletionRequest{
				System: constant.ReviewTwoPassTriageSystemPrompt,
				Messages: []llmsm.Message{{
					Role: "user",
					Content: fmt.Sprintf(
						constant.ReviewTwoPassTriageUserPromptTemplate,
						f.Path,
						f.Patch.String,
					),
				}},
				Model:       cfg.TriageModel,
				MaxTokens:   cfg.TriageMaxTokens,
				Temperature: cfg.Temperature,
			})
			if errs != nil {
				return triageOutcome{}, fileError(f.Path, errs)
			}
			outcome := triageOutcome{File: f, Verdict: normalizeTriageVerdict("")}
			if res != nil {
				outcome.Verdict = normalizeTriageVerdict(res.Content)
				outcome.Usage = res.Usage
			}
			return outcome, nil
		},
	)
	for _, triageErr := range triageErrs {
		logger.Warnf("review %s: triage: %s", method, triageErr.Error())
	}

	var flagged []triageOutcome
	var triageUsages []llmsm.TokenUsage
	for _, outcome := range triaged {
		triageUsages = append(triageUsages, outcome.Usage)
		if outcome.Verdict != constant.ReviewTriageVerdictSkip {
			flagged = append(flagged, outcome)
		}
	}
	logger.Infof("review %s: flagged %d/%d", method, len(flagged), len(files))

	result, err := runReviews(ctx, method, payload, flagged, cfg.MaxParallelFiles,
		func(ctx context.Context, outcome triageOutcome) (reviewChunk, error) {
			f := outcome.File
			text, ok, err := loadFileText(ctx, payload, f.Path, maxBytes)
			if err != nil {
				return reviewChunk{}, fileError(f.Path, err)
			}
			if !ok {
				log.WithContext(ctx).
					Warnf("review %s: skip %s (missing, oversized or binary)", method, f.Path)
				return reviewChunk{}, nil
			}
			chunk, err := requestReview(
				ctx,
				payload,
				llmParams{
					Model:       cfg.AdvancedModel,
					MaxTokens:   cfg.AdvancedMaxTokens,
					Temperature: cfg.Temperature,
				},
				f.Path,
				"Triage verdict: "+outcome.Verdict+"\n\n"+diffPrompt(f)+fullFilePrompt(text),
			)
			if err != nil {
				return chunk, fileError(f.Path, err)
			}
			if outcome.Verdict == constant.ReviewTriageVerdictCritical {
				for i := range chunk.Items {
					chunk.Items[i].Level = constant.ReviewIssueLevelCritical
				}
			}
			return chunk, nil
		},
	)
	if err != nil {
		return result, err
	}
	result.Usage = aggregateTokenUsage(append(triageUsages, result.Usage)...)
	return result, nil
}

func normalizeTriageVerdict(raw string) string {
	verdict := strings.ToUpper(strings.TrimSpace(raw))
	switch {
	case strings.HasPrefix(verdict, constant.ReviewTriageVerdictCritical):
		return constant.ReviewTriageVerdictCritical
	case strings.HasPrefix(verdict, constant.ReviewTriageVerdictSkip):
		return constant.ReviewTriageVerdictSkip
	default:
		return constant.ReviewTriageVerdictFlag
	}
}
