package implementation

import (
	"context"
	"fmt"

	settingrp "github.com/miqdadyyy/reviewly/internal/repository/setting"
	reviewsv "github.com/miqdadyyy/reviewly/internal/services/review"
	reviewsvm "github.com/miqdadyyy/reviewly/internal/services/review/models"
)

// SemanticChunkReviewMethodService is a placeholder.
//
// TODO(reviewly): implement semantic chunking + RAG review.
// See review-method-design.md §Method 5 and the design spec
// docs/superpowers/specs/2026-06-05-review-method-services-design.md.
// A full implementation will require an embedding service and a vector store,
// neither of which exists in this repo yet, and will get its own future spec.
type SemanticChunkReviewMethodService struct {
	settingRepository settingrp.ISettingRepository
}

func NewSemanticChunkReviewMethodService(
	settingRepository settingrp.ISettingRepository,
) reviewsv.IReviewMethodService {
	return &SemanticChunkReviewMethodService{settingRepository: settingRepository}
}

func (r *SemanticChunkReviewMethodService) StartReviewPullRequest(
	_ context.Context,
	_ reviewsvm.StartReviewPullRequestPayload,
) (reviewsvm.StartReviewPullRequestResult, error) {
	return reviewsvm.StartReviewPullRequestResult{}, fmt.Errorf(
		"review method semantic_chunk: not implemented",
	)
}
