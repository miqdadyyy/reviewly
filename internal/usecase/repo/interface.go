package repo

import (
	"context"

	"github.com/miqdadyyy/reviewly/internal/pkg/errors"
	repoucm "github.com/miqdadyyy/reviewly/internal/usecase/repo/models"
)

type IRepoUsecase interface {
	Connect(ctx context.Context, req repoucm.ConnectRequest) (resp *repoucm.ConnectResponse, err errors.IError)
	HandleCallback(ctx context.Context, req repoucm.CallbackRequest) (resp *repoucm.CallbackResponse, err errors.IError)
	List(ctx context.Context) (repos []*repoucm.RepoResponse, err errors.IError)
	Disconnect(ctx context.Context, id int64) (err errors.IError)
}
