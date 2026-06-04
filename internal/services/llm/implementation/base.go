package implementation

import (
	"context"
	"fmt"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/client"

	"github.com/miqdadyyy/reviewly/internal/constant"
	"github.com/miqdadyyy/reviewly/internal/pkg/errors"
	llm "github.com/miqdadyyy/reviewly/internal/services/llm"
	llmsm "github.com/miqdadyyy/reviewly/internal/services/llm/models"
)

func newHTTPClient(baseURL string) *client.Client {
	c := client.New()
	if baseURL != "" {
		c.SetBaseURL(baseURL)
	}
	return c
}

type jsonCall func() (*client.Response, error)

func doJSONWithRetry(
	ctx context.Context,
	call jsonCall,
	out any,
) errors.IError {
	var lastErr errors.IError

	for attempt := 0; attempt <= constant.LLMDefaultMaxRetries; attempt++ {
		if attempt > 0 {
			if waitErr := backoffWait(ctx, attempt); waitErr != nil {
				return waitErr
			}
		}

		resp, err := call()
		if err != nil {
			lastErr = errors.New(fiber.StatusBadGateway, fmt.Errorf("%w: %v", errors.ErrLLMRequestFailed, err))
			continue
		}

		status := resp.StatusCode()
		if status >= fiber.StatusOK && status < fiber.StatusMultipleChoices {
			if out != nil {
				if decodeErr := resp.JSON(out); decodeErr != nil {
					resp.Close()
					return errors.New(fiber.StatusBadGateway, fmt.Errorf("decode llm response: %w", decodeErr))
				}
			}
			resp.Close()
			return nil
		}

		body := resp.String()
		resp.Close()

		if !isRetryableStatus(status) {
			return errors.New(mapUpstreamStatus(status), fmt.Errorf("llm api returned %d: %s", status, body))
		}
		lastErr = errors.New(mapUpstreamStatus(status), fmt.Errorf("llm api returned %d: %s", status, body))
	}

	if lastErr != nil {
		return lastErr
	}
	return errors.New(fiber.StatusBadGateway, errors.ErrLLMRequestFailed)
}

// backoffWait sleeps for an exponentially increasing delay (base * 2^(attempt-1))
// capped at LLMDefaultMaxBackoff, returning early if the context is cancelled.
func backoffWait(ctx context.Context, attempt int) errors.IError {
	delay := constant.LLMDefaultBaseBackoff << (attempt - 1)
	if delay > constant.LLMDefaultMaxBackoff {
		delay = constant.LLMDefaultMaxBackoff
	}

	timer := time.NewTimer(delay)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return errors.New(fiber.StatusGatewayTimeout, ctx.Err())
	case <-timer.C:
		return nil
	}
}

func isRetryableStatus(code int) bool {
	switch code {
	case fiber.StatusTooManyRequests,
		fiber.StatusBadGateway,
		fiber.StatusServiceUnavailable,
		fiber.StatusGatewayTimeout:
		return true
	default:
		return code >= fiber.StatusInternalServerError
	}
}

func mapUpstreamStatus(code int) int {
	switch code {
	case fiber.StatusUnauthorized, fiber.StatusForbidden:
		return fiber.StatusForbidden
	case fiber.StatusNotFound:
		return fiber.StatusNotFound
	case fiber.StatusTooManyRequests:
		return fiber.StatusTooManyRequests
	default:
		return fiber.StatusBadGateway
	}
}

func firstNonEmptyStr(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

func firstAnthropicText(blocks []llmsm.AnthropicContentBlock) string {
	for _, b := range blocks {
		if b.Text != "" {
			return b.Text
		}
	}
	return ""
}

func emitStream(onChunk llm.StreamHandler, result *llmsm.CompletionResult) errors.IError {
	if onChunk == nil {
		return nil
	}
	if err := onChunk(llmsm.StreamChunk{Content: result.Content, Done: false}); err != nil {
		return errors.New(fiber.StatusInternalServerError, err)
	}
	if err := onChunk(llmsm.StreamChunk{Done: true, Usage: &result.Usage}); err != nil {
		return errors.New(fiber.StatusInternalServerError, err)
	}
	return nil
}
