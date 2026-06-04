//go:build wireinject
// +build wireinject

package main

import (
	"github.com/google/wire"
	"github.com/miqdadyyy/reviewly/cmd/cli/runner"

	clihandler "github.com/miqdadyyy/reviewly/internal/handler/cli"
	cronhandler "github.com/miqdadyyy/reviewly/internal/handler/cron"
	httphandler "github.com/miqdadyyy/reviewly/internal/handler/http"
	workerhandler "github.com/miqdadyyy/reviewly/internal/handler/worker"
	httpmiddleware "github.com/miqdadyyy/reviewly/internal/middleware/http"
	"github.com/miqdadyyy/reviewly/internal/pkg/provider"
	"github.com/miqdadyyy/reviewly/internal/pkg/repository"
	aiprompttemplaterpi "github.com/miqdadyyy/reviewly/internal/repository/aiprompttemplate/implementation"
	connectedreporpi "github.com/miqdadyyy/reviewly/internal/repository/connectedrepo/implementation"
	examplerpi "github.com/miqdadyyy/reviewly/internal/repository/example/implementation"
	providerrpi "github.com/miqdadyyy/reviewly/internal/repository/provider/implementation"
	llmsi "github.com/miqdadyyy/reviewly/internal/services/llm/implementation"
	vcssi "github.com/miqdadyyy/reviewly/internal/services/vcs/implementation"
	aiconnectoruci "github.com/miqdadyyy/reviewly/internal/usecase/aiconnector/implementation"
	exampleuci "github.com/miqdadyyy/reviewly/internal/usecase/example/implementation"
	prfetcheruci "github.com/miqdadyyy/reviewly/internal/usecase/prfetcher/implementation"
	repouci "github.com/miqdadyyy/reviewly/internal/usecase/repo/implementation"
	reviewuci "github.com/miqdadyyy/reviewly/internal/usecase/review/implementation"
)

var (
	PkgSet = wire.NewSet(
		provider.ProvideConfig,
		provider.ProvideValidator,
		provider.ProvideDatabase,
		provider.ProvidePubSub,
		provider.ProvideAppLogger,
		provider.ProvideEncryptionProvider,
		provider.ProvideJWTClient,
		provider.ProvideFlaggo,
		provider.ProvideCache,
		repository.NewBaseRepository,
	)

	ServiceSet = wire.NewSet(
		vcssi.NewVCSFactory,
		llmsi.NewLLMFactory,
	)

	RepoSet = wire.NewSet(
		examplerpi.NewExampleRepository,
		providerrpi.NewProviderRepository,
		connectedreporpi.NewConnectedRepoRepository,
		aiprompttemplaterpi.NewPromptTemplateRepository,
	)

	UsecaseSet = wire.NewSet(
		exampleuci.NewExampleUsecase,
		repouci.NewRepoUsecase,
		aiconnectoruci.NewAIConnectorUsecase,
		reviewuci.NewReviewUsecase,
		prfetcheruci.NewPRFetcherUsecase,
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
