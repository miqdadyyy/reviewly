//go:build wireinject
// +build wireinject

package main

import (
	"github.com/Aincrads/go-project-template/cmd/cli/runner"
	"github.com/google/wire"

	clihandler "github.com/Aincrads/go-project-template/internal/handler/cli"
	cronhandler "github.com/Aincrads/go-project-template/internal/handler/cron"
	httphandler "github.com/Aincrads/go-project-template/internal/handler/http"
	workerhandler "github.com/Aincrads/go-project-template/internal/handler/worker"
	httpmiddleware "github.com/Aincrads/go-project-template/internal/middleware/http"
	"github.com/Aincrads/go-project-template/internal/pkg/provider"
	"github.com/Aincrads/go-project-template/internal/pkg/repository"
	examplerpi "github.com/Aincrads/go-project-template/internal/repository/example/implementation"
	exampleuci "github.com/Aincrads/go-project-template/internal/usecase/example/implementation"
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

	RepoSet = wire.NewSet(
		examplerpi.NewExampleRepository,
	)

	UsecaseSet = wire.NewSet(
		exampleuci.NewExampleUsecase,
	)

	AllSet = wire.NewSet(
		PkgSet,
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
