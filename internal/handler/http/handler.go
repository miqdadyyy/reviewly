package http

import (
	"github.com/gofiber/contrib/monitor"
	"github.com/gofiber/fiber/v3"
	"github.com/miqdadyyy/flaggo"
	"github.com/miqdadyyy/flaggo/web"
	"github.com/yokeTH/gofiber-scalar/scalar/v3"

	"github.com/miqdadyyy/reviewly/internal/pkg/config"
	"github.com/miqdadyyy/reviewly/internal/pkg/log"
	"github.com/miqdadyyy/reviewly/internal/pkg/validator"
	gitsvc "github.com/miqdadyyy/reviewly/internal/services/git"
	exampleuc "github.com/miqdadyyy/reviewly/internal/usecase/example"
	gituc "github.com/miqdadyyy/reviewly/internal/usecase/git"
	llm_provideruc "github.com/miqdadyyy/reviewly/internal/usecase/llm_provider"
	reviewuc "github.com/miqdadyyy/reviewly/internal/usecase/review"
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
}

func (h *Handler) ConfigureHttpUtility(app fiber.Router) {
	if h.httpConfig.Debug {
		app.Get("/debug-metrics", monitor.New())
	}

	if h.httpConfig.Flaggo {
		app.Use("/flaggo", web.Handler(h.flaggo))
	}

	if h.httpConfig.Docs {
		app.Get("/docs/*", scalar.New(scalar.Config{Path: "/utility/docs"}))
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
	}
}
