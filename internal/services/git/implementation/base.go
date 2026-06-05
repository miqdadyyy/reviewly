package implementation

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/client"
	"github.com/miqdadyyy/reviewly/internal/constant"
	"github.com/miqdadyyy/reviewly/internal/pkg/errors"
)

func newHTTPClient(baseURL string) *client.Client {
	c := client.New()
	if baseURL != "" {
		c.SetBaseURL(baseURL)
	}
	return c
}

func doJSON(
	ctx context.Context,
	req *client.Request,
	method, url string,
	out any,
) errors.IError {
	req.SetContext(ctx).SetTimeout(constant.GitRequestTimeout)

	resp, err := req.Custom(url, method)
	if err != nil {
		return errors.New(fiber.StatusBadGateway, fmt.Errorf("vcs request failed: %w", err))
	}
	defer resp.Close()

	if ierr := checkStatus(resp); ierr != nil {
		return ierr
	}

	if out != nil {
		if err := resp.JSON(out); err != nil {
			return errors.New(fiber.StatusBadGateway, fmt.Errorf("decode vcs response: %w", err))
		}
	}
	return nil
}

func doRaw(
	ctx context.Context,
	req *client.Request,
	method, url string,
) ([]byte, errors.IError) {
	req.SetContext(ctx).SetTimeout(constant.GitRequestTimeout)

	resp, err := req.Custom(url, method)
	if err != nil {
		return nil, errors.New(fiber.StatusBadGateway, fmt.Errorf("vcs request failed: %w", err))
	}
	defer resp.Close()

	if ierr := checkStatus(resp); ierr != nil {
		return nil, ierr
	}

	body := resp.Body()
	out := make([]byte, len(body))
	copy(out, body)
	return out, nil
}

func checkStatus(resp *client.Response) errors.IError {
	code := resp.StatusCode()
	if code >= fiber.StatusOK && code < fiber.StatusMultipleChoices {
		return nil
	}
	return errors.New(
		mapUpstreamStatus(code),
		fmt.Errorf("vcs api returned %d: %s", code, resp.String()),
	)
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

func verifyHMACSHA256(secret, signature string, body []byte) bool {
	if secret == "" || signature == "" {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	expected := hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(expected), []byte(signature))
}

func header(headers map[string]string, key string) string {
	return headers[key]
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}
