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
	aiprompttemplaterpi "github.com/miqdadyyy/reviewly/internal/repository/aiprompttemplate/implementation"
	examplerpi "github.com/miqdadyyy/reviewly/internal/repository/example/implementation"
	providerrpi "github.com/miqdadyyy/reviewly/internal/repository/provider/implementation"
	prreviewrpi "github.com/miqdadyyy/reviewly/internal/repository/prreview/implementation"
	repositoryrpi "github.com/miqdadyyy/reviewly/internal/repository/repository/implementation"
	settingrpi "github.com/miqdadyyy/reviewly/internal/repository/setting/implementation"
	gitsvi "github.com/miqdadyyy/reviewly/internal/services/git/implementation"
	llmsvi "github.com/miqdadyyy/reviewly/internal/services/llm/implementation"
	reviewsvi "github.com/miqdadyyy/reviewly/internal/services/review/implementation"
	exampleuci "github.com/miqdadyyy/reviewly/internal/usecase/example/implementation"
	llm_provideruci "github.com/miqdadyyy/reviewly/internal/usecase/llm_provider/implementation"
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
		providerrpi.NewProviderRepository,
		repositoryrpi.NewRepository,
		aiprompttemplaterpi.NewPromptTemplateRepository,
		prreviewrpi.NewPRReviewRepository,
		settingrpi.NewSettingRepository,
	)

	UsecaseSet = wire.NewSet(
		exampleuci.NewExampleUsecase,
		gituci.NewGitUsecase,
		llm_provideruci.NewLLMProviderUsecase,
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
