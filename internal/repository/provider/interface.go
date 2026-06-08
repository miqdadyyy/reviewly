package provider

import (
	"context"

	pkgrepository "github.com/miqdadyyy/reviewly/internal/pkg/repository"
	providerrpm "github.com/miqdadyyy/reviewly/internal/repository/provider/models"
)

type IProviderRepository interface {
	First(
		ctx context.Context,
		payload providerrpm.FindByPayload,
		opts ...pkgrepository.Options,
	) (provider *providerrpm.Provider, err error)
	FindByPayload(
		ctx context.Context,
		payload providerrpm.FindByPayload,
		opts ...pkgrepository.Options,
	) (providers []*providerrpm.Provider, err error)
	CountByPayload(
		ctx context.Context,
		payload providerrpm.FindByPayload,
		opts ...pkgrepository.Options,
	) (count int64, err error)
	Create(
		ctx context.Context,
		provider *providerrpm.Provider,
		opts ...pkgrepository.Options,
	) (err error)
	Update(
		ctx context.Context,
		provider *providerrpm.Provider,
		opts ...pkgrepository.Options,
	) (err error)
	UpdateOAuthTokens(
		ctx context.Context,
		id int64,
		tokens providerrpm.OAuthTokens,
		opts ...pkgrepository.Options,
	) (err error)
	Delete(
		ctx context.Context,
		id int64,
		opts ...pkgrepository.Options,
	) (err error)
}
