package http

import (
	monitormiddleware "github.com/gofiber/contrib/monitor"
	"github.com/gofiber/fiber/v3"
	"github.com/miqdadyyy/flaggo"
	"github.com/miqdadyyy/flaggo/web"
	"github.com/yokeTH/gofiber-scalar/scalar/v3"

	_ "github.com/Aincrads/go-project-template/docs/http"
	"github.com/Aincrads/go-project-template/internal/pkg/config"
	"github.com/Aincrads/go-project-template/internal/pkg/log"
	"github.com/Aincrads/go-project-template/internal/usecase/example"
)

type Handler struct {
	logger         *log.Logger
	httpConfig     config.HttpAppConfig
	flaggo         *flaggo.Flaggo
	exampleUsecase example.IExampleUsecase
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
	exampleUsecase example.IExampleUsecase,
) *Handler {
	return &Handler{
		httpConfig:     cfg.HttpApp,
		logger:         logger,
		flaggo:         flaggo,
		exampleUsecase: exampleUsecase,
	}
}
