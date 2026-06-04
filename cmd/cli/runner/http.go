package runner

import (
	"context"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/gofiber/fiber/v3"
	corsmiddleware "github.com/gofiber/fiber/v3/middleware/cors"
	fiberlogger "github.com/gofiber/fiber/v3/middleware/logger"
	recovermiddleware "github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/gofiber/fiber/v3/middleware/static"

	"github.com/miqdadyyy/reviewly/cmd/http/routes"
	httpmiddleware "github.com/miqdadyyy/reviewly/internal/middleware/http"
	"github.com/miqdadyyy/reviewly/internal/pkg/log"
	"github.com/miqdadyyy/reviewly/internal/pkg/response"
)

// @title           Go Project API
// @version         1.0
// @description     This is the API documentation for the Monogo service.
// @termsOfService  http://swagger.io/terms/
// @contact.name    API Support
// @contact.url     http://www.swagger.io/support
// @contact.email   support@swagger.io
// @license.name    Apache 2.0
// @license.url     http://www.apache.org/licenses/LICENSE-2.0.html
// @BasePath        /
func RunHTTP(ctx context.Context, app *App) error {
	environment := os.Getenv("APP_ENV")
	if environment == "" {
		environment = "local"
	}

	fiberApp := fiber.New(fiber.Config{
		AppName:   "Default Example Go Project App",
		BodyLimit: 10 * 1024 * 1024,
		ErrorHandler: func(c fiber.Ctx, err error) error {
			if environment != "production" {
				return response.New(fiber.StatusInternalServerError, err.Error(), nil).Render(c)
			}
			return response.New(fiber.StatusInternalServerError, "Internal Server Error", nil).Render(c)
		},
	})

	fiberApp.Use(recovermiddleware.New())
	fiberApp.Use(httpmiddleware.RequestMetaMiddleware())
	fiberApp.Use(corsmiddleware.New())
	fiberApp.Use(fiberlogger.New(fiberlogger.Config{
		Format:        "${ip} ${status} - ${method} - ${path}\n",
		TimeFormat:    time.RFC3339,
		TimeZone:      "Asia/Jakarta",
		DisableColors: true,
		Stream:        io.Discard,
		Done: func(c fiber.Ctx, logString []byte) {
			log.WithContext(c.Context()).Info(string(logString))
		},
	}))

	fiberApp.Get("/web/*", static.New("./web/dist", static.Config{
		NotFoundHandler: func(c fiber.Ctx) error {
			return c.SendFile("./web/dist/index.html")
		},
	}))

	app.HTTPHandler.ConfigureHttpUtility(fiberApp.Group("/utility"))
	exampleRouter := fiberApp.Group("/example")
	routes.InitExampleRouter(exampleRouter, app.HTTPHandler)

	apiV1 := fiberApp.Group("/api/v1")
	reposRouter := apiV1.Group("/repos")
	routes.InitRepoRouter(reposRouter, app.HTTPHandler)
	routes.InitPRFetcherRouter(reposRouter, app.HTTPHandler)

	connectorsRouter := apiV1.Group("/connectors")
	routes.InitAIConnectorRouter(connectorsRouter, app.HTTPHandler)

	reviewsRouter := apiV1.Group("/reviews")
	routes.InitReviewRouter(reviewsRouter, app.HTTPHandler)

	addr := fmt.Sprintf("%s:%d", app.Config.HttpApp.Host, app.Config.HttpApp.Port)
	errCh := make(chan error, 1)
	go func() {
		errCh <- fiberApp.Listen(addr)
	}()

	select {
	case <-ctx.Done():
		return fiberApp.ShutdownWithTimeout(10 * time.Second)
	case err := <-errCh:
		return err
	}
}
