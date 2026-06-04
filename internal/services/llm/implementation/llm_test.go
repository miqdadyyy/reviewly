package implementation

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	llmsm "github.com/miqdadyyy/reviewly/internal/services/llm/models"
)

func writeJSON(t *testing.T, w http.ResponseWriter, status int, body any) {
	t.Helper()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	require.NoError(t, json.NewEncoder(w).Encode(body))
}

func TestOpenAIService_Complete(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/chat/completions", r.URL.Path)
		assert.Equal(t, "Bearer sk-test", r.Header.Get("Authorization"))
		writeJSON(t, w, http.StatusOK, llmsm.OpenAIChatResponse{
			Model: "gpt-4o-mini",
			Choices: []llmsm.OpenAIChatChoice{
				{Message: llmsm.OpenAIChatMessage{Role: "assistant", Content: "hello"}, FinishReason: "stop"},
			},
			Usage: llmsm.OpenAIUsage{PromptTokens: 5, CompletionTokens: 3, TotalTokens: 8},
		})
	}))
	defer srv.Close()

	svc := NewOpenAIService(srv.URL, "sk-test", "gpt-4o-mini")
	result, errs := svc.Complete(context.Background(), llmsm.CompletionRequest{
		System:   "be brief",
		Messages: []llmsm.Message{{Role: "user", Content: "hi"}},
	})

	require.Nil(t, errs)
	assert.Equal(t, "hello", result.Content)
	assert.Equal(t, "stop", result.FinishReason)
	assert.Equal(t, 8, result.Usage.TotalTokens)
}

func TestOpenAIService_EmptyChoices(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(t, w, http.StatusOK, llmsm.OpenAIChatResponse{Model: "gpt-4o-mini"})
	}))
	defer srv.Close()

	svc := NewOpenAIService(srv.URL, "sk-test", "gpt-4o-mini")
	result, errs := svc.Complete(context.Background(), llmsm.CompletionRequest{
		Messages: []llmsm.Message{{Role: "user", Content: "hi"}},
	})

	assert.Nil(t, result)
	require.NotNil(t, errs)
	assert.Equal(t, fiber.StatusBadGateway, errs.GetHttpCode())
}

func TestOpenAIService_UpstreamErrorMapped(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "nope", http.StatusUnauthorized)
	}))
	defer srv.Close()

	svc := NewOpenAIService(srv.URL, "sk-test", "gpt-4o-mini")
	result, errs := svc.Complete(context.Background(), llmsm.CompletionRequest{
		Messages: []llmsm.Message{{Role: "user", Content: "hi"}},
	})

	assert.Nil(t, result)
	require.NotNil(t, errs)
	assert.Equal(t, fiber.StatusForbidden, errs.GetHttpCode())
}

func TestAnthropicService_Complete(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/messages", r.URL.Path)
		assert.Equal(t, "sk-ant", r.Header.Get("x-api-key"))
		writeJSON(t, w, http.StatusOK, llmsm.AnthropicResponse{
			Model:      "claude-3-5-sonnet-latest",
			StopReason: "end_turn",
			Content:    []llmsm.AnthropicContentBlock{{Type: "text", Text: "reviewed"}},
			Usage:      llmsm.AnthropicUsage{InputTokens: 10, OutputTokens: 4},
		})
	}))
	defer srv.Close()

	svc := NewAnthropicService(srv.URL, "sk-ant", "claude-3-5-sonnet-latest")
	result, errs := svc.Complete(context.Background(), llmsm.CompletionRequest{
		System:   "be brief",
		Messages: []llmsm.Message{{Role: "user", Content: "hi"}},
	})

	require.Nil(t, errs)
	assert.Equal(t, "reviewed", result.Content)
	assert.Equal(t, "end_turn", result.FinishReason)
	assert.Equal(t, 14, result.Usage.TotalTokens)
}

func TestStreamComplete_EmitsChunks(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writeJSON(t, w, http.StatusOK, llmsm.OpenAIChatResponse{
			Model:   "gpt-4o-mini",
			Choices: []llmsm.OpenAIChatChoice{{Message: llmsm.OpenAIChatMessage{Content: "streamed"}}},
		})
	}))
	defer srv.Close()

	svc := NewOpenAIService(srv.URL, "sk-test", "gpt-4o-mini")

	var chunks []llmsm.StreamChunk
	result, errs := svc.StreamComplete(context.Background(),
		llmsm.CompletionRequest{Messages: []llmsm.Message{{Role: "user", Content: "hi"}}},
		func(chunk llmsm.StreamChunk) error {
			chunks = append(chunks, chunk)
			return nil
		})

	require.Nil(t, errs)
	assert.Equal(t, "streamed", result.Content)
	require.Len(t, chunks, 2)
	assert.Equal(t, "streamed", chunks[0].Content)
	assert.True(t, chunks[1].Done)
}
