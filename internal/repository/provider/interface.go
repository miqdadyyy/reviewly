package provider

import (
	"context"

	"github.com/miqdadyyy/reviewly/internal/pkg/repository"
	providerrpm "github.com/miqdadyyy/reviewly/internal/repository/provider/models"
)

type IProviderRepository interface {
	First(
		ctx context.Context,
		payload providerrpm.FindByPayload,
		opts ...repository.Options,
	) (item *providerrpm.Provider, err error)
	FindByPayload(
		ctx context.Context,
		payload providerrpm.FindByPayload,
		opts ...repository.Options,
	) (items []*providerrpm.Provider, err error)
	CountByPayload(
		ctx context.Context,
		payload providerrpm.FindByPayload,
		opts ...repository.Options,
	) (count int64, err error)
	Create(
		ctx context.Context,
		data *providerrpm.Provider,
		opts ...repository.Options,
	) (err error)
	Update(
		ctx context.Context,
		data *providerrpm.Provider,
		opts ...repository.Options,
	) (err error)
	UpdateOAuthTokens(
		ctx context.Context,
		id int64,
		tokens providerrpm.OAuthTokens,
		opts ...repository.Options,
	) (err error)
	Delete(
		ctx context.Context,
		id int64,
		opts ...repository.Options,
	) (err error)
}
