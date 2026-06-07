package overview

import (
	"context"

	"github.com/miqdadyyy/reviewly/internal/pkg/errors"
	overviewucm "github.com/miqdadyyy/reviewly/internal/usecase/overview/models"
)

type IOverviewUsecase interface {
	GetOverview(
		ctx context.Context,
	) (response overviewucm.GetOverviewResponse, errs errors.IError)
}
