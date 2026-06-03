package http

import (
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/miqdadyyy/reviewly/internal/constant"
)

func TestRequestMetaMiddleware(t *testing.T) {
	tests := []struct {
		name string
	}{
		{name: "[success-1] injects request uuid and start time into context"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := fiber.New()

			var (
				gotUUID  string
				gotStart time.Time
			)

			app.Use(RequestMetaMiddleware())
			app.Get("/probe", func(c fiber.Ctx) error {
				ctx := c.Context()
				gotUUID, _ = ctx.Value(constant.ContextRequestUUID).(string)
				gotStart, _ = ctx.Value(constant.ContextRequestStartTime).(time.Time)
				return c.SendStatus(fiber.StatusOK)
			})

			resp, err := app.Test(httptest.NewRequest("GET", "/probe", nil))
			require.NoError(t, err)
			assert.Equal(t, fiber.StatusOK, resp.StatusCode)

			assert.NotEmpty(t, gotUUID, "expected request uuid to be populated")
			assert.False(t, gotStart.IsZero(), "expected start time to be populated")
		})
	}
}

func TestRequestMetaMiddleware_GeneratesUniqueUUIDsPerRequest(t *testing.T) {
	app := fiber.New()

	uuids := make([]string, 0, 3)
	app.Use(RequestMetaMiddleware())
	app.Get("/probe", func(c fiber.Ctx) error {
		uid, _ := c.Context().Value(constant.ContextRequestUUID).(string)
		uuids = append(uuids, uid)
		return c.SendStatus(fiber.StatusOK)
	})

	for i := 0; i < 3; i++ {
		_, err := app.Test(httptest.NewRequest("GET", "/probe", nil))
		require.NoError(t, err)
	}

	require.Len(t, uuids, 3)
	assert.NotEqual(t, uuids[0], uuids[1])
	assert.NotEqual(t, uuids[1], uuids[2])
	assert.NotEqual(t, uuids[0], uuids[2])
}

func TestHttpMiddleware_MetaMiddleware(t *testing.T) {
	tests := []struct {
		name string
	}{
		{name: "[success-1] injects request uuid and start time into context"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := NewHttpMiddleware(nil)
			app := fiber.New()

			var (
				gotUUID  string
				gotStart time.Time
			)

			app.Use(m.MetaMiddleware())
			app.Get("/probe", func(c fiber.Ctx) error {
				ctx := c.Context()
				gotUUID, _ = ctx.Value(constant.ContextRequestUUID).(string)
				gotStart, _ = ctx.Value(constant.ContextRequestStartTime).(time.Time)
				return c.SendStatus(fiber.StatusOK)
			})

			resp, err := app.Test(httptest.NewRequest("GET", "/probe", nil))
			require.NoError(t, err)
			assert.Equal(t, fiber.StatusOK, resp.StatusCode)

			assert.NotEmpty(t, gotUUID, "expected request uuid to be populated")
			assert.False(t, gotStart.IsZero(), "expected start time to be populated")
		})
	}
}

func TestHttpMiddleware_MetaMiddleware_GeneratesUniqueUUIDsPerRequest(t *testing.T) {
	m := NewHttpMiddleware(nil)
	app := fiber.New()

	uuids := make([]string, 0, 3)
	app.Use(m.MetaMiddleware())
	app.Get("/probe", func(c fiber.Ctx) error {
		uid, _ := c.Context().Value(constant.ContextRequestUUID).(string)
		uuids = append(uuids, uid)
		return c.SendStatus(fiber.StatusOK)
	})

	for i := 0; i < 3; i++ {
		_, err := app.Test(httptest.NewRequest("GET", "/probe", nil))
		require.NoError(t, err)
	}

	require.Len(t, uuids, 3)
	assert.NotEqual(t, uuids[0], uuids[1])
	assert.NotEqual(t, uuids[1], uuids[2])
	assert.NotEqual(t, uuids[0], uuids[2])
}
