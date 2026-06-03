package review

import (
	"context"

	"github.com/miqdadyyy/reviewly/internal/pkg/errors"
	reviewucm "github.com/miqdadyyy/reviewly/internal/usecase/review/models"
)

type IReviewUsecase interface {
	ReviewDiff(ctx context.Context, req reviewucm.ReviewDiffRequest) (resp *reviewucm.ReviewDiffResponse, err errors.IError)
}
