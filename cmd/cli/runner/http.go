package runner

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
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

func RunHTTP(ctx context.Context, app *App) error {
	environment := os.Getenv("APP_ENV")
	if environment == "" {
		environment = "local"
	}

	if environment == "production" && slices.ContainsFunc(
		[]string{app.Config.Encryption.DatabaseIVKey, app.Config.JWT.SecretKey},
		func(v string) bool { return v == "verysecretkey" || v == "test-secret-key" || v == "CHANGE_ME" },
	) {
		log.WithContext(ctx).Warn(
			"running with the sample encryption/JWT keys; set ENCRYPTION__DATABASE_IV_KEY and JWT__SECRET_KEY",
		)
	}

	fiberApp := fiber.New(fiber.Config{
		AppName:   "Reviewly",
		BodyLimit: 10 * 1024 * 1024,
		ErrorHandler: func(c fiber.Ctx, err error) error {
			// Routing errors (404, 405, ...) carry their own status; only the rest are 500s.
			var fiberErr *fiber.Error
			if errors.As(err, &fiberErr) {
				return response.New(fiberErr.Code, fiberErr.Message, nil).Render(c)
			}
			if environment != "production" {
				return response.New(fiber.StatusInternalServerError, err.Error(), nil).Render(c)
			}
			return response.New(fiber.StatusInternalServerError, "Internal Server Error", nil).
				Render(c)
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

	// index.html must be revalidated on every load, or browsers keep serving
	// the previous dashboard after an upgrade. Hashed assets stay cacheable.
	noCacheHTML := func(c fiber.Ctx) error {
		if strings.HasPrefix(string(c.Response().Header.ContentType()), fiber.MIMETextHTML) {
			c.Set(fiber.HeaderCacheControl, "no-cache")
		}
		return nil
	}
	fiberApp.Get("/web/*", static.New("./web/dist", static.Config{
		ModifyResponse: noCacheHTML,
		NotFoundHandler: func(c fiber.Ctx) error {
			// Client-side routes (e.g. /web/git after an OAuth redirect) must load the app with a 200.
			if err := c.Status(fiber.StatusOK).SendFile("./web/dist/index.html"); err != nil {
				return err
			}
			return noCacheHTML(c)
		},
	}))
	fiberApp.Get("/", func(c fiber.Ctx) error {
		return c.Redirect().To("/web/")
	})
	fiberApp.Get("/healthz", func(c fiber.Ctx) error {
		return response.New(fiber.StatusOK, "OK", nil).Render(c)
	})

	app.HTTPHandler.ConfigureHttpUtility(fiberApp.Group("/utility"))
	exampleRouter := fiberApp.Group("/example")
	routes.InitExampleRouter(exampleRouter, app.HTTPHandler)

	apiV1 := fiberApp.Group("/api/v1")
	gitRouter := apiV1.Group("/git")
	routes.InitGitRouter(gitRouter, app.HTTPHandler)
	llmRouter := apiV1.Group("/llm-provider")
	routes.InitLLMRouter(llmRouter, app.HTTPHandler)

	settingRouter := apiV1.Group("/setting")
	routes.InitSettingRouter(settingRouter, app.HTTPHandler)

	reviewRouter := apiV1.Group("/reviews")
	routes.InitReviewRouter(reviewRouter, app.HTTPHandler)

	ruleRouter := apiV1.Group("/rules")
	routes.InitRuleRouter(ruleRouter, app.HTTPHandler)

	overviewRouter := apiV1.Group("/overview")
	routes.InitOverviewRouter(overviewRouter, app.HTTPHandler)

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
