package connectedrepo

import (
	"context"

	"github.com/miqdadyyy/reviewly/internal/pkg/repository"
	connectedreporpm "github.com/miqdadyyy/reviewly/internal/repository/connectedrepo/models"
)

type IConnectedRepoRepository interface {
	FindByPayload(
		ctx context.Context,
		payload connectedreporpm.FindByPayload,
		opts ...repository.Options,
	) (items []*connectedreporpm.ConnectedRepo, err error)
	First(
		ctx context.Context,
		payload connectedreporpm.FindByPayload,
		opts ...repository.Options,
	) (item *connectedreporpm.ConnectedRepo, err error)
	BulkUpsert(
		ctx context.Context,
		items []*connectedreporpm.ConnectedRepo,
		opts ...repository.Options,
	) (err error)
	UpdateStatus(
		ctx context.Context,
		id int64,
		status int,
		opts ...repository.Options,
	) (err error)
	Delete(
		ctx context.Context,
		id int64,
		opts ...repository.Options,
	) (err error)
	DeleteByProvider(
		ctx context.Context,
		providerID int64,
		opts ...repository.Options,
	) (err error)
}
