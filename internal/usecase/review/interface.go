package review

import (
	"context"

	"github.com/miqdadyyy/reviewly/internal/pkg/errors"
	reviewucm "github.com/miqdadyyy/reviewly/internal/usecase/review/models"
)

type IReviewUsecase interface {
	ProcessReview(
		ctx context.Context,
		request reviewucm.ProcessReviewRequest,
	) (response reviewucm.ProcessReviewResponse, errs errors.IError)
	UpdateCheckStatus(
		ctx context.Context,
		request reviewucm.UpdateCheckStatusRequest,
	) (response reviewucm.UpdateCheckStatusResponse, errs errors.IError)
	AnalyzeSourceCode(
		ctx context.Context,
		request reviewucm.AnalyzeSourceCodeRequest,
	) (response reviewucm.AnalyzeSourceCodeResponse, errs errors.IError)
	PostAnalyzedSourceCodeResult(
		ctx context.Context,
		request reviewucm.PostAnalyzedSourceCodeResultRequest,
	) (response reviewucm.PostAnalyzedSourceCodeResultResponse, errs errors.IError)
	GetReviewList(
		ctx context.Context,
		request reviewucm.GetReviewListRequest,
	) (response reviewucm.GetReviewListResponse, errs errors.IError)
	GetReviewDetail(
		ctx context.Context,
		request reviewucm.GetReviewDetailRequest,
	) (response reviewucm.GetReviewDetailResponse, errs errors.IError)
}
