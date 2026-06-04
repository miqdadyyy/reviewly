package http

import (
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/miqdadyyy/reviewly/internal/pkg/config"
	"github.com/miqdadyyy/reviewly/internal/pkg/log"
	"github.com/miqdadyyy/reviewly/internal/pkg/validator"
	aiconnectorucmocks "github.com/miqdadyyy/reviewly/internal/usecase/aiconnector/mocks"
	exampleucmocks "github.com/miqdadyyy/reviewly/internal/usecase/example/mocks"
	prfetcherucmocks "github.com/miqdadyyy/reviewly/internal/usecase/prfetcher/mocks"
	repoucmocks "github.com/miqdadyyy/reviewly/internal/usecase/repo/mocks"
	reviewucmocks "github.com/miqdadyyy/reviewly/internal/usecase/review/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewHandler(t *testing.T) {
	exampleUsecase := exampleucmocks.NewMockIExampleUsecase(t)
	repoUsecase := repoucmocks.NewMockIRepoUsecase(t)
	aiConnectorUsecase := aiconnectorucmocks.NewMockIAIConnectorUsecase(t)
	reviewUsecase := reviewucmocks.NewMockIReviewUsecase(t)
	cfg := config.Config{HttpApp: config.HttpAppConfig{Debug: true}}

	handler := NewHandler(cfg, &log.Logger{}, nil, validator.NewValidator(), exampleUsecase, repoUsecase,
		prfetcherucmocks.NewMockIPRFetcherUsecase(t), aiConnectorUsecase, reviewUsecase)

	require.NotNil(t, handler)
	assert.Equal(t, cfg.HttpApp, handler.httpConfig)
	assert.NotNil(t, handler.validator)
}

func TestConfigureHttpUtility(t *testing.T) {
	tests := []struct {
		name        string
		cfg         config.HttpAppConfig
		probePath   string
		expectMatch bool
	}{
		{name: "debug enabled exposes metrics", cfg: config.HttpAppConfig{Debug: true}, probePath: "/utility/debug-metrics", expectMatch: true},
		{name: "debug disabled hides metrics", cfg: config.HttpAppConfig{}, probePath: "/utility/debug-metrics", expectMatch: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := NewHandler(config.Config{HttpApp: tt.cfg}, &log.Logger{}, nil, validator.NewValidator(),
				exampleucmocks.NewMockIExampleUsecase(t), repoucmocks.NewMockIRepoUsecase(t),
				prfetcherucmocks.NewMockIPRFetcherUsecase(t), aiconnectorucmocks.NewMockIAIConnectorUsecase(t),
				reviewucmocks.NewMockIReviewUsecase(t))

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
