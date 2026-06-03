//go:build wireinject
// +build wireinject

package main

import (
	"github.com/miqdadyyy/reviewly/cmd/cli/runner"
	"github.com/google/wire"

	clihandler "github.com/miqdadyyy/reviewly/internal/handler/cli"
	cronhandler "github.com/miqdadyyy/reviewly/internal/handler/cron"
	httphandler "github.com/miqdadyyy/reviewly/internal/handler/http"
	workerhandler "github.com/miqdadyyy/reviewly/internal/handler/worker"
	httpmiddleware "github.com/miqdadyyy/reviewly/internal/middleware/http"
	"github.com/miqdadyyy/reviewly/internal/pkg/provider"
	"github.com/miqdadyyy/reviewly/internal/pkg/repository"
	connectedreporpi "github.com/miqdadyyy/reviewly/internal/repository/connectedrepo/implementation"
	examplerpi "github.com/miqdadyyy/reviewly/internal/repository/example/implementation"
	providerrpi "github.com/miqdadyyy/reviewly/internal/repository/provider/implementation"
	oauthsi "github.com/miqdadyyy/reviewly/internal/services/oauth/implementation"
	vcssi "github.com/miqdadyyy/reviewly/internal/services/vcs/implementation"
	exampleuci "github.com/miqdadyyy/reviewly/internal/usecase/example/implementation"
	repouci "github.com/miqdadyyy/reviewly/internal/usecase/repo/implementation"
)

var (
	PkgSet = wire.NewSet(
		provider.ProvideConfig,
		provider.ProvideDatabase,
		provider.ProvidePubSub,
		provider.ProvideAppLogger,
		provider.ProvideEncryptionProvider,
		provider.ProvideJWTClient,
		provider.ProvideFlaggo,
		repository.NewBaseRepository,
	)

	ServiceSet = wire.NewSet(
		oauthsi.NewOAuthFactory,
		vcssi.NewVCSFactory,
	)

	RepoSet = wire.NewSet(
		examplerpi.NewExampleRepository,
		providerrpi.NewProviderRepository,
		connectedreporpi.NewConnectedRepoRepository,
	)

	UsecaseSet = wire.NewSet(
		exampleuci.NewExampleUsecase,
		repouci.NewRepoUsecase,
	)

	AllSet = wire.NewSet(
		PkgSet,
		ServiceSet,
		RepoSet,
		UsecaseSet,
		httphandler.NewHandler,
		workerhandler.NewHandler,
		cronhandler.NewHandler,
		clihandler.NewHandler,
		httpmiddleware.NewHttpMiddleware,
		wire.Struct(new(runner.App), "*"),
	)
)

func InitApp() *runner.App {
	wire.Build(AllSet)
	return nil
}
