package implementation

import (
	"context"
	"fmt"

	settingrp "github.com/miqdadyyy/reviewly/internal/repository/setting"
	reviewsv "github.com/miqdadyyy/reviewly/internal/services/review"
	reviewsvm "github.com/miqdadyyy/reviewly/internal/services/review/models"
)

// DependencyAwareReviewMethodService is a placeholder.
//
// TODO(reviewly): implement language-agnostic dependency-aware review.
// See review-method-design.md §Method 3 and the design spec
// docs/superpowers/specs/2026-06-05-review-method-services-design.md.
// A full implementation will require building a call-graph / import-graph
// across arbitrary PR repo languages and will get its own future spec.
type DependencyAwareReviewMethodService struct {
	settingRepository settingrp.ISettingRepository
}

func NewDependencyAwareReviewMethodService(
	settingRepository settingrp.ISettingRepository,
) reviewsv.IReviewMethodService {
	return &DependencyAwareReviewMethodService{settingRepository: settingRepository}
}

func (r *DependencyAwareReviewMethodService) StartReviewPullRequest(
	_ context.Context,
	_ reviewsvm.StartReviewPullRequestPayload,
) (reviewsvm.StartReviewPullRequestResult, error) {
	return reviewsvm.StartReviewPullRequestResult{}, fmt.Errorf(
		"review method dependency_aware: not implemented",
	)
}
