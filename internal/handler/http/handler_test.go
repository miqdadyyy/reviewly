package http

import (
	"context"
	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
	"github.com/miqdadyyy/reviewly/internal/constant"
	"github.com/miqdadyyy/reviewly/internal/pkg/config"
	"github.com/miqdadyyy/reviewly/internal/pkg/log"
	"github.com/miqdadyyy/reviewly/internal/pkg/validator"
	gitsmocks "github.com/miqdadyyy/reviewly/internal/services/git/mocks"
	exampleucmocks "github.com/miqdadyyy/reviewly/internal/usecase/example/mocks"
	gitucmocks "github.com/miqdadyyy/reviewly/internal/usecase/git/mocks"
	llmprovucmocks "github.com/miqdadyyy/reviewly/internal/usecase/llm_provider/mocks"
	overviewucmocks "github.com/miqdadyyy/reviewly/internal/usecase/overview/mocks"
	reviewucmocks "github.com/miqdadyyy/reviewly/internal/usecase/review/mocks"
	settingucmocks "github.com/miqdadyyy/reviewly/internal/usecase/setting/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

type testApp struct {
	app                *fiber.App
	handler            *Handler
	exampleUsecase     *exampleucmocks.MockIExampleUsecase
	gitUsecase         *gitucmocks.MockIGitUsecase
	reviewUsecase      *reviewucmocks.MockIReviewUsecase
	settingUsecase     *settingucmocks.MockISettingUsecase
	overviewUsecase    *overviewucmocks.MockIOverviewUsecase
	llmProviderUsecase *llmprovucmocks.MockILLMProviderUsecase
}

func newTestApp(t *testing.T) testApp {
	t.Helper()

	exampleUsecase := exampleucmocks.NewMockIExampleUsecase(t)
	gitUsecase := gitucmocks.NewMockIGitUsecase(t)
	reviewUsecase := reviewucmocks.NewMockIReviewUsecase(t)
	settingUsecase := settingucmocks.NewMockISettingUsecase(t)
	overviewUsecase := overviewucmocks.NewMockIOverviewUsecase(t)
	llmProviderUsecase := llmprovucmocks.NewMockILLMProviderUsecase(t)

	handler := NewHandler(
		config.Config{},
		&log.Logger{},
		nil,
		validator.NewValidator(),
		exampleUsecase,
		gitUsecase,
		llmProviderUsecase,
		reviewUsecase,
		settingUsecase,
		overviewUsecase,
		gitsmocks.NewMockIGitFactory(t),
	)

	app := fiber.New()
	app.Use(func(ctx fiber.Ctx) error {
		userContext := context.Background()
		userContext = context.WithValue(userContext, constant.ContextRequestUUID, uuid.NewString())
		userContext = context.WithValue(userContext, constant.ContextRequestStartTime, time.Now())
		ctx.SetContext(userContext)
		return ctx.Next()
	})

	return testApp{
		app:                app,
		handler:            handler,
		exampleUsecase:     exampleUsecase,
		gitUsecase:         gitUsecase,
		reviewUsecase:      reviewUsecase,
		settingUsecase:     settingUsecase,
		overviewUsecase:    overviewUsecase,
		llmProviderUsecase: llmProviderUsecase,
	}
}

func performRequest(
	t *testing.T,
	app *fiber.App,
	method, target string,
	body io.Reader,
	contentType string,
) *http.Response {
	t.Helper()

	req := httptest.NewRequest(method, target, body)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}

	resp, err := app.Test(req)
	require.NoError(t, err)
	return resp
}

func TestNewHandler(t *testing.T) {
	exampleUsecase := exampleucmocks.NewMockIExampleUsecase(t)
	gitUsecase := gitucmocks.NewMockIGitUsecase(t)
	llmProviderUsecase := llmprovucmocks.NewMockILLMProviderUsecase(t)
	reviewUsecase := reviewucmocks.NewMockIReviewUsecase(t)
	settingUsecase := settingucmocks.NewMockISettingUsecase(t)
	gitFactory := gitsmocks.NewMockIGitFactory(t)
	cfg := config.Config{HttpApp: config.HttpAppConfig{Debug: true}}

	handler := NewHandler(
		cfg,
		&log.Logger{},
		nil,
		validator.NewValidator(),
		exampleUsecase,
		gitUsecase,
		llmProviderUsecase,
		reviewUsecase,
		settingUsecase,
		overviewucmocks.NewMockIOverviewUsecase(t),
		gitFactory,
	)

	require.NotNil(t, handler)
	assert.Equal(t, cfg.HttpApp, handler.httpConfig)
	assert.NotNil(t, handler.validator)
	assert.Same(t, exampleUsecase, handler.exampleUsecase)
	assert.Same(t, gitUsecase, handler.gitUsecase)
	assert.Same(t, llmProviderUsecase, handler.llmConnectorUsecase)
	assert.Same(t, reviewUsecase, handler.reviewUsecase)
	assert.Same(t, settingUsecase, handler.settingUsecase)
}

func TestConfigureHttpUtility(t *testing.T) {
	tests := []struct {
		name        string
		cfg         config.HttpAppConfig
		probePath   string
		expectMatch bool
	}{
		{
			name:        "debug enabled exposes metrics",
			cfg:         config.HttpAppConfig{Debug: true},
			probePath:   "/utility/debug-metrics",
			expectMatch: true,
		},
		{
			name:        "debug disabled hides metrics",
			cfg:         config.HttpAppConfig{},
			probePath:   "/utility/debug-metrics",
			expectMatch: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := NewHandler(
				config.Config{HttpApp: tt.cfg},
				&log.Logger{},
				nil,
				validator.NewValidator(),
				exampleucmocks.NewMockIExampleUsecase(t),
				gitucmocks.NewMockIGitUsecase(t),
				llmprovucmocks.NewMockILLMProviderUsecase(t),
				reviewucmocks.NewMockIReviewUsecase(t),
				settingucmocks.NewMockISettingUsecase(t),
				overviewucmocks.NewMockIOverviewUsecase(t),
				gitsmocks.NewMockIGitFactory(t),
			)

			app := fiber.New()
			handler.ConfigureHttpUtility(app.Group("/utility"))

			req := httptest.NewRequest("GET", tt.probePath, nil)
			resp, err := app.Test(req)
			require.NoError(t, err)

			if tt.expectMatch {
				assert.NotEqual(t, fiber.StatusNotFound, resp.StatusCode)
			} else {
				assert.Equal(t, fiber.StatusNotFound, resp.StatusCode)
			}
		})
	}
}
