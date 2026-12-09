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

// DiffOnlyReviewMethodService reviews each changed file from its diff alone.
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
	method := constant.ReviewMethodDiffOnly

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

	return runReviews(ctx, method, payload, files, cfg.MaxParallelFiles,
		func(ctx context.Context, f *gitsm.ChangedFile) (reviewChunk, error) {
			chunk, err := requestReview(ctx, payload, cfg.llm(), f.Path, diffPrompt(f))
			if err != nil {
				return chunk, fileError(f.Path, err)
			}
			return chunk, nil
		},
	)
}
