//go:build wireinject
// +build wireinject

package main

import (
	"github.com/google/wire"
	"github.com/miqdadyyy/reviewly/cmd/cli/runner"
	gituci "github.com/miqdadyyy/reviewly/internal/usecase/git/implementation"

	clihandler "github.com/miqdadyyy/reviewly/internal/handler/cli"
	cronhandler "github.com/miqdadyyy/reviewly/internal/handler/cron"
	httphandler "github.com/miqdadyyy/reviewly/internal/handler/http"
	workerhandler "github.com/miqdadyyy/reviewly/internal/handler/worker"
	httpmiddleware "github.com/miqdadyyy/reviewly/internal/middleware/http"
	"github.com/miqdadyyy/reviewly/internal/pkg/provider"
	pkgrepository "github.com/miqdadyyy/reviewly/internal/pkg/repository"
	examplerpi "github.com/miqdadyyy/reviewly/internal/repository/example/implementation"
	overviewrpi "github.com/miqdadyyy/reviewly/internal/repository/overview/implementation"
	providerrpi "github.com/miqdadyyy/reviewly/internal/repository/provider/implementation"
	repositoryrpi "github.com/miqdadyyy/reviewly/internal/repository/repository/implementation"
	reviewrpi "github.com/miqdadyyy/reviewly/internal/repository/review/implementation"
	settingrpi "github.com/miqdadyyy/reviewly/internal/repository/setting/implementation"
	gitsvi "github.com/miqdadyyy/reviewly/internal/services/git/implementation"
	llmsvi "github.com/miqdadyyy/reviewly/internal/services/llm/implementation"
	reviewsvi "github.com/miqdadyyy/reviewly/internal/services/review/implementation"
	exampleuci "github.com/miqdadyyy/reviewly/internal/usecase/example/implementation"
	llm_provideruci "github.com/miqdadyyy/reviewly/internal/usecase/llm_provider/implementation"
	overviewuci "github.com/miqdadyyy/reviewly/internal/usecase/overview/implementation"
	reviewuci "github.com/miqdadyyy/reviewly/internal/usecase/review/implementation"
	settinguci "github.com/miqdadyyy/reviewly/internal/usecase/setting/implementation"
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
		pkgrepository.NewBaseRepository,
	)

	ServiceSet = wire.NewSet(
		gitsvi.NewGitFactory,
		llmsvi.NewLLMFactory,
		reviewsvi.NewReviewMethodFactory,
	)

	RepoSet = wire.NewSet(
		examplerpi.NewExampleRepository,
		overviewrpi.NewOverviewRepository,
		providerrpi.NewProviderRepository,
		repositoryrpi.NewRepository,
		reviewrpi.NewReviewRepository,
		reviewrpi.NewReviewResultItemRepository,
		settingrpi.NewSettingRepository,
	)

	UsecaseSet = wire.NewSet(
		exampleuci.NewExampleUsecase,
		gituci.NewGitUsecase,
		llm_provideruci.NewLLMProviderUsecase,
		overviewuci.NewOverviewUsecase,
		reviewuci.NewReviewUsecase,
		settinguci.NewSettingUsecase,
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
