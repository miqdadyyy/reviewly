package implementation

import (
	"context"

	"github.com/miqdadyyy/reviewly/internal/constant"
	"github.com/miqdadyyy/reviewly/internal/pkg/log"
	settingrp "github.com/miqdadyyy/reviewly/internal/repository/setting"
	gitsm "github.com/miqdadyyy/reviewly/internal/services/git/models"
	reviewsv "github.com/miqdadyyy/reviewly/internal/services/review"
	reviewsvm "github.com/miqdadyyy/reviewly/internal/services/review/models"
)

// FileByFileReviewMethodService reviews each changed file with its diff and
// the full file at the PR head.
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
	method := constant.ReviewMethodFileByFile

	cfg, err := loadMethodConfig[methodConfig](ctx, r.settingRepository, method)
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

	return runReviews(ctx, method, payload, files, cfg.MaxParallelFiles,
		func(ctx context.Context, f *gitsm.ChangedFile) (reviewChunk, error) {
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
				ctx, payload, cfg.llm(), f.Path, diffPrompt(f)+fullFilePrompt(text),
			)
			if err != nil {
				return chunk, fileError(f.Path, err)
			}
			return chunk, nil
		},
	)
}
