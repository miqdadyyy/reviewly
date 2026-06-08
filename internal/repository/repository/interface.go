package repository

import (
	"context"

	pkgrepository "github.com/miqdadyyy/reviewly/internal/pkg/repository"
	repositoryrpm "github.com/miqdadyyy/reviewly/internal/repository/repository/models"
	"gopkg.in/guregu/null.v4"
)

type IRepository interface {
	FindByPayload(
		ctx context.Context,
		payload repositoryrpm.FindByPayload,
		opts ...pkgrepository.Options,
	) (items []*repositoryrpm.Repository, err error)
	First(
		ctx context.Context,
		payload repositoryrpm.FindByPayload,
		opts ...pkgrepository.Options,
	) (item *repositoryrpm.Repository, err error)
	BulkUpsert(
		ctx context.Context,
		items []*repositoryrpm.Repository,
		opts ...pkgrepository.Options,
	) (err error)
	UpdateStatus(
		ctx context.Context,
		id int64,
		status int,
		opts ...pkgrepository.Options,
	) (err error)
	UpdateAIConnector(
		ctx context.Context,
		id int64,
		aiConnectorID null.Int,
		opts ...pkgrepository.Options,
	) (err error)
	Delete(
		ctx context.Context,
		id int64,
		opts ...pkgrepository.Options,
	) (err error)
	DeleteByProvider(
		ctx context.Context,
		providerID int64,
		opts ...pkgrepository.Options,
	) (err error)
}
