package implementation

import (
	"context"

	reviewsv "github.com/miqdadyyy/reviewly/internal/services/review"
	reviewsvm "github.com/miqdadyyy/reviewly/internal/services/review/models"
)

type TwoPassReviewMethodService struct {
}

func (r *TwoPassReviewMethodService) StartReviewPullRequest(
	ctx context.Context,
	payload reviewsvm.StartReviewPullRequestPayload,
) (result reviewsvm.StartReviewPullRequestResult, err error) {
	//TODO implement me
	panic("implement me")
}

func NewTwoPassReviewMethodService() reviewsv.IReviewMethodService {
	return &TwoPassReviewMethodService{}
}
