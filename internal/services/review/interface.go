package review

import (
	"context"

	"github.com/miqdadyyy/reviewly/internal/constant"
	reviewsvm "github.com/miqdadyyy/reviewly/internal/services/review/models"
)

type IReviewMethodServiceFactory interface {
	ForMethod(method constant.ReviewMethod) IReviewMethodService
}

type IReviewMethodService interface {
	StartReviewPullRequest(
		ctx context.Context,
		payload reviewsvm.StartReviewPullRequestPayload,
	) (result reviewsvm.StartReviewPullRequestResult, err error)
}
