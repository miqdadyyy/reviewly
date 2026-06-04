package prfetcher

import (
	"context"

	"github.com/miqdadyyy/reviewly/internal/pkg/errors"
	prfetcherucm "github.com/miqdadyyy/reviewly/internal/usecase/prfetcher/models"
)

type IPRFetcherUsecase interface {
	FetchPRDiff(ctx context.Context, req prfetcherucm.FetchPRDiffRequest) (resp *prfetcherucm.FetchPRDiffResponse, err errors.IError)
}
