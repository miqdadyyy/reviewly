package http

import (
	monitormiddleware "github.com/gofiber/contrib/monitor"
	"github.com/gofiber/fiber/v3"
	"github.com/miqdadyyy/flaggo"
	"github.com/miqdadyyy/flaggo/web"
	"github.com/yokeTH/gofiber-scalar/scalar/v3"

	_ "github.com/miqdadyyy/reviewly/docs/http"
	"github.com/miqdadyyy/reviewly/internal/pkg/config"
	"github.com/miqdadyyy/reviewly/internal/pkg/log"
	"github.com/miqdadyyy/reviewly/internal/pkg/validator"
	"github.com/miqdadyyy/reviewly/internal/usecase/aiconnector"
	"github.com/miqdadyyy/reviewly/internal/usecase/example"
	"github.com/miqdadyyy/reviewly/internal/usecase/prfetcher"
	"github.com/miqdadyyy/reviewly/internal/usecase/repo"
	"github.com/miqdadyyy/reviewly/internal/usecase/review"
)

type Handler struct {
	logger             *log.Logger
	httpConfig         config.HttpAppConfig
	flaggo             *flaggo.Flaggo
	validator          *validator.Validator
	exampleUsecase     example.IExampleUsecase
	repoUsecase        repo.IRepoUsecase
	aiConnectorUsecase aiconnector.IAIConnectorUsecase
	prFetcherUsecase prfetcher.IPRFetcherUsecase
	reviewUsecase      review.IReviewUsecase
}

func (h *Handler) ConfigureHttpUtility(app fiber.Router) {
	if h.httpConfig.Debug {
		app.Get("/debug-metrics", monitormiddleware.New())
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
	exampleUsecase example.IExampleUsecase,
	repoUsecase repo.IRepoUsecase,
	prFetcherUsecase prfetcher.IPRFetcherUsecase,
	aiConnectorUsecase aiconnector.IAIConnectorUsecase,
	reviewUsecase review.IReviewUsecase,
) *Handler {
	return &Handler{
		httpConfig:         cfg.HttpApp,
		logger:             logger,
		flaggo:             flaggo,
		validator:          validator,
		exampleUsecase:     exampleUsecase,
		repoUsecase:        repoUsecase,
		aiConnectorUsecase: aiConnectorUsecase,
		reviewUsecase:      reviewUsecase,
		prFetcherUsecase: prFetcherUsecase,
	}
}
