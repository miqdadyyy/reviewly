//go:build wireinject
// +build wireinject

package main

import (
	"github.com/Aincrads/go-project-template/internal/pkg/repository"
	"github.com/google/wire"

	workerhandler "github.com/Aincrads/go-project-template/internal/handler/worker"
	"github.com/Aincrads/go-project-template/internal/pkg/provider"
	examplerpi "github.com/Aincrads/go-project-template/internal/repository/example/implementation"
	exampleuci "github.com/Aincrads/go-project-template/internal/usecase/example/implementation"
)

var (
	PkgSet = wire.NewSet(
		provider.ProvideConfig,
		provider.ProvidePubSub,
		provider.ProvideWorkerLogger,
		provider.ProvideDatabase,
		provider.ProvideEncryptionProvider,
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
		workerhandler.NewHandler,
	)
)

func InitHandler() *workerhandler.Handler {
	wire.Build(AllSet)
	return nil
}
