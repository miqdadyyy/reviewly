package http

import (
	"github.com/gofiber/contrib/monitor"
	"github.com/gofiber/fiber/v3"
	"github.com/miqdadyyy/flaggo"
	"github.com/miqdadyyy/flaggo/web"
	"github.com/miqdadyyy/reviewly/internal/pkg/config"
	"github.com/miqdadyyy/reviewly/internal/pkg/log"
	"github.com/miqdadyyy/reviewly/internal/pkg/validator"
	gitsvc "github.com/miqdadyyy/reviewly/internal/services/git"
	exampleuc "github.com/miqdadyyy/reviewly/internal/usecase/example"
	gituc "github.com/miqdadyyy/reviewly/internal/usecase/git"
	llm_provideruc "github.com/miqdadyyy/reviewly/internal/usecase/llm_provider"
	overviewuc "github.com/miqdadyyy/reviewly/internal/usecase/overview"
	reviewuc "github.com/miqdadyyy/reviewly/internal/usecase/review"
	settinguc "github.com/miqdadyyy/reviewly/internal/usecase/setting"
)

type Handler struct {
	logger              *log.Logger
	httpConfig          config.HttpAppConfig
	flaggo              *flaggo.Flaggo
	validator           *validator.Validator
	exampleUsecase      exampleuc.IExampleUsecase
	gitUsecase          gituc.IGitUsecase
	llmConnectorUsecase llm_provideruc.ILLMProviderUsecase
	reviewUsecase       reviewuc.IReviewUsecase
	settingUsecase      settinguc.ISettingUsecase
	overviewUsecase     overviewuc.IOverviewUsecase
}

func (h *Handler) ConfigureHttpUtility(app fiber.Router) {
	if h.httpConfig.Debug {
		app.Get("/debug-metrics", monitor.New())
	}

	if h.httpConfig.Flaggo {
		app.Use("/flaggo", web.Handler(h.flaggo))
	}
}

func NewHandler(
	cfg config.Config,
	logger *log.Logger,
	flaggo *flaggo.Flaggo,
	validator *validator.Validator,
	exampleUsecase exampleuc.IExampleUsecase,
	gitUsecase gituc.IGitUsecase,
	llmConnectorUsecase llm_provideruc.ILLMProviderUsecase,
	reviewUsecase reviewuc.IReviewUsecase,
	settingUsecase settinguc.ISettingUsecase,
	overviewUsecase overviewuc.IOverviewUsecase,
	gitFactory gitsvc.IGitFactory,
) *Handler {
	return &Handler{
		httpConfig:          cfg.HttpApp,
		logger:              logger,
		flaggo:              flaggo,
		validator:           validator,
		exampleUsecase:      exampleUsecase,
		gitUsecase:          gitUsecase,
		llmConnectorUsecase: llmConnectorUsecase,
		reviewUsecase:       reviewUsecase,
		settingUsecase:      settingUsecase,
		overviewUsecase:     overviewUsecase,
	}
}
