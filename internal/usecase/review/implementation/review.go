package implementation

import (
	"context"

	"github.com/miqdadyyy/reviewly/internal/pkg/errors"
	"github.com/miqdadyyy/reviewly/internal/pkg/pubsub"
	review_methodsv "github.com/miqdadyyy/reviewly/internal/services/review"
	reviewuc "github.com/miqdadyyy/reviewly/internal/usecase/review"
	reviewucm "github.com/miqdadyyy/reviewly/internal/usecase/review/models"
)

type ReviewUsecase struct {
	pubSubClient               pubsub.IPubSub
	reviewMethodServiceFactory review_methodsv.IReviewMethodServiceFactory
}

func (u *ReviewUsecase) ProcessReview(
	ctx context.Context,
	request reviewucm.ProcessReviewRequest,
) (response reviewucm.ProcessReviewResponse, errs errors.IError) {
	//TODO implement me
	panic("implement me")
}

func (u *ReviewUsecase) UpdateCheckStatus(
	ctx context.Context,
	request reviewucm.UpdateCheckStatusRequest,
) (response reviewucm.UpdateCheckStatusResponse, err error) {
	//TODO implement me
	panic("implement me")
}

func (u *ReviewUsecase) AnalyzeSourceCode(
	ctx context.Context,
	request reviewucm.AnalyzeSourceCodeRequest,
) (response reviewucm.AnalyzeSourceCodeResponse, errs errors.IError) {
	panic("implement me")
}

func (u *ReviewUsecase) PostAnalyzedSourceCodeResult(
	ctx context.Context,
	request reviewucm.PostAnalyzedSourceCodeResultRequest,
) (response reviewucm.PostAnalyzedSourceCodeResultResponse, errs errors.IError) {
	//TODO implement me
	panic("implement me")
}

func (u *ReviewUsecase) GetReviewList(
	ctx context.Context,
	request reviewucm.GetReviewListRequest,
) (response reviewucm.GetReviewListResponse, errs errors.IError) {
	//TODO implement me
	panic("implement me")
}

func (u *ReviewUsecase) GetReviewDetail(
	ctx context.Context,
	request reviewucm.GetReviewDetailRequest,
) (response reviewucm.GetReviewDetailResponse, errs errors.IError) {
	//TODO implement me
	panic("implement me")
}

func NewReviewUsecase(
	pubSubClient pubsub.IPubSub,
	reviewMethodServiceFactory review_methodsv.IReviewMethodServiceFactory,
) reviewuc.IReviewUsecase {
	return &ReviewUsecase{
		pubSubClient:               pubSubClient,
		reviewMethodServiceFactory: reviewMethodServiceFactory,
	}
}
