package main

import (
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v3"
	corsmiddleware "github.com/gofiber/fiber/v3/middleware/cors"
	fiberlogger "github.com/gofiber/fiber/v3/middleware/logger"
	recovermiddleware "github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/google/logger"

	httpmiddleware "github.com/Aincrads/go-project-template/internal/middleware/http"
	"github.com/Aincrads/go-project-template/internal/pkg/config"
	"github.com/Aincrads/go-project-template/internal/pkg/log"
	"github.com/Aincrads/go-project-template/internal/pkg/response"
)

// @title           Go Project API
// @version         1.0
// @description     This is the API documentation for the Monogo service.
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.url    http://www.swagger.io/support
// @contact.email  support@swagger.io

// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html

// @BasePath  /
func main() {
	fatalChan := make(chan error)
	environment := os.Getenv("APP_ENV")
	if environment == "" {
		environment = "local"
	}
	cfg := config.GetConfig(environment)

	app := fiber.New(fiber.Config{
		AppName:   "Default Example Go Project App",
		BodyLimit: 10 * 1024 * 1024,
		ErrorHandler: func(ctx fiber.Ctx, err error) error {
			if environment != "production" {
				return response.New(fiber.StatusInternalServerError, err.Error(), nil).
					Render(ctx)
			}
			return response.New(fiber.StatusInternalServerError, "Internal Server Error", nil).
				Render(ctx)
		}})
	app.Use(recovermiddleware.New())
	app.Use(httpmiddleware.RequestMetaMiddleware())
	app.Use(corsmiddleware.New())
	app.Use(fiberlogger.New(fiberlogger.Config{
		Format:        "${ip} ${status} - ${method} - ${path}\n",
		TimeFormat:    time.RFC3339,
		TimeZone:      "Asia/Jakarta",
		DisableColors: true,
		Stream:        io.Discard,
		Done: func(c fiber.Ctx, logString []byte) {
			httpLogger := log.WithContext(c.Context())
			httpLogger.Info(string(logString))
		},
	}))

	// Initialize all routes
	InitializeRoutes(app)

	// Listen for application
	err := app.Listen(fmt.Sprintf("%s:%d", cfg.HttpApp.Host, cfg.HttpApp.Port))
	if err != nil {
		fatalChan <- err
	}

	// Graceful shutdown
	term := make(chan os.Signal, 1)
	signal.Notify(term, os.Interrupt, syscall.SIGTERM)
	select {
	case <-term:
		logger.Error("SigTerm Detected")
	case err := <-fatalChan:
		logger.Error("Failed to run application", err.Error())
	}
}
