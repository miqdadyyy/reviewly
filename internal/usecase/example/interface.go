package example

import (
	"context"

	"github.com/miqdadyyy/reviewly/internal/pkg/errors"
)

type IExampleUsecase interface {
	TestExample(ctx context.Context)
	TestHttpSuccess(ctx context.Context) (data interface{}, err errors.IError)
	TestHttpBadRequest(ctx context.Context) (err errors.IError)
}
