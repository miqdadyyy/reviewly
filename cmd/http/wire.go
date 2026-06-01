//go:build wireinject
// +build wireinject

package main

import (
	"github.com/google/wire"

	"github.com/Aincrads/go-project-template/internal/pkg/repository"

	httphandler "github.com/Aincrads/go-project-template/internal/handler/http"
	httpmiddleware "github.com/Aincrads/go-project-template/internal/middleware/http"
	"github.com/Aincrads/go-project-template/internal/pkg/provider"
	examplerpi "github.com/Aincrads/go-project-template/internal/repository/example/implementation"
	exampleuci "github.com/Aincrads/go-project-template/internal/usecase/example/implementation"
)

var (
	PkgSet = wire.NewSet(
		provider.ProvideConfig,
		provider.ProvidePubSub,
		provider.ProvideHttpLogger,
		provider.ProvideDatabase,
		provider.ProvideEncryptionProvider,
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
		httpmiddleware.NewHttpMiddleware,
		httphandler.NewHandler,
	)
)

func InitHandler() *httphandler.Handler {
	wire.Build(AllSet)
	return nil
}
