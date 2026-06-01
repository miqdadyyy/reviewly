package response

import (
	"fmt"
	"time"

	"github.com/gofiber/fiber/v3"

	"github.com/Aincrads/go-project-template/internal/constant"
)

type HTTPResponse struct {
	code    int
	message string
	data    interface{}
}

func New(code int, message string, data interface{}) *HTTPResponse {
	return &HTTPResponse{
		code:    code,
		message: message,
		data:    data,
	}
}

func (r *HTTPResponse) Render(ctx fiber.Ctx) error {
	ctx.Status(r.code)
	userContext := ctx.Context()
	requestUid := userContext.Value(constant.ContextRequestUUID).(string)
	requestStartTime := userContext.Value(constant.ContextRequestStartTime).(time.Time)
	latency := time.Since(requestStartTime).Seconds() * 1000

	return ctx.JSON(fiber.Map{
		"metadata": map[string]string{
			"request_uuid": requestUid,
			"latency":      fmt.Sprintf("%.2fms", latency),
		},
		"data":    r.data,
		"message": r.message,
	})
}
