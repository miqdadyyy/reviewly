package implementation

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/client"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var mockCtx = context.Background()

func TestMapUpstreamStatus(t *testing.T) {
	tests := []struct {
		name string
		code int
		want int
	}{
		{
			name: "unauthorized maps to forbidden",
			code: fiber.StatusUnauthorized,
			want: fiber.StatusForbidden,
		},
		{
			name: "forbidden stays forbidden",
			code: fiber.StatusForbidden,
			want: fiber.StatusForbidden,
		},
		{name: "not found stays not found", code: fiber.StatusNotFound, want: fiber.StatusNotFound},
		{
			name: "rate limit stays too many requests",
			code: fiber.StatusTooManyRequests,
			want: fiber.StatusTooManyRequests,
		},
		{
			name: "other status maps to bad gateway",
			code: fiber.StatusInternalServerError,
			want: fiber.StatusBadGateway,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, mapUpstreamStatus(tt.code))
		})
	}
}

func TestDoJSON(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		body       string
		wantOut    map[string]string
		wantCode   int
	}{
		{
			name:       "success decodes json",
			statusCode: fiber.StatusOK,
			body:       `{"name":"reviewly"}`,
			wantOut:    map[string]string{"name": "reviewly"},
		},
		{
			name:       "upstream error maps status",
			statusCode: fiber.StatusUnauthorized,
			body:       `{"message":"bad token"}`,
			wantCode:   fiber.StatusForbidden,
		},
		{
			name:       "invalid json maps bad gateway",
			statusCode: fiber.StatusOK,
			body:       `{`,
			wantCode:   fiber.StatusBadGateway,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(
				http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					assert.Equal(t, http.MethodGet, r.Method)
					assert.Equal(t, "/resource", r.URL.Path)
					w.WriteHeader(tt.statusCode)
					_, err := w.Write([]byte(tt.body))
					require.NoError(t, err)
				}),
			)
			t.Cleanup(server.Close)

			var got map[string]string
			err := doJSON(mockCtx, client.New().R(), http.MethodGet, server.URL+"/resource", &got)

			if tt.wantCode > 0 {
				require.NotNil(t, err)
				assert.Equal(t, tt.wantCode, err.GetHttpCode())
				return
			}
			require.Nil(t, err)
			assert.Equal(t, tt.wantOut, got)
		})
	}
}

func TestDoRaw(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		body       string
		wantBody   []byte
		wantCode   int
	}{
		{
			name:       "success copies response body",
			statusCode: fiber.StatusOK,
			body:       "raw body",
			wantBody:   []byte("raw body"),
		},
		{
			name:       "upstream error maps status",
			statusCode: fiber.StatusNotFound,
			body:       "missing",
			wantCode:   fiber.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(
				http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
					w.WriteHeader(tt.statusCode)
					_, err := w.Write([]byte(tt.body))
					require.NoError(t, err)
				}),
			)
			t.Cleanup(server.Close)

			got, err := doRaw(mockCtx, client.New().R(), http.MethodGet, server.URL)

			if tt.wantCode > 0 {
				require.NotNil(t, err)
				assert.Equal(t, tt.wantCode, err.GetHttpCode())
				assert.Nil(t, got)
				return
			}
			require.Nil(t, err)
			assert.Equal(t, tt.wantBody, got)
		})
	}
}

func TestVerifyHMACSHA256(t *testing.T) {
	body := []byte(`{"action":"opened"}`)
	mac := hmac.New(sha256.New, []byte("secret"))
	mac.Write(body)
	signature := hex.EncodeToString(mac.Sum(nil))

	tests := []struct {
		name      string
		secret    string
		signature string
		body      []byte
		want      bool
	}{
		{name: "valid signature", secret: "secret", signature: signature, body: body, want: true},
		{name: "missing secret", secret: "", signature: signature, body: body, want: false},
		{name: "missing signature", secret: "secret", signature: "", body: body, want: false},
		{name: "invalid signature", secret: "secret", signature: "bad", body: body, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, verifyHMACSHA256(tt.secret, tt.signature, tt.body))
		})
	}
}

func TestHeaderAndFirstNonEmpty(t *testing.T) {
	assert.Equal(t, "value", header(map[string]string{"key": "value"}, "key"))
	assert.Empty(t, header(map[string]string{}, "key"))
	assert.Equal(t, "fallback", firstNonEmpty("", "fallback", "ignored"))
	assert.Empty(t, firstNonEmpty("", ""))
}
