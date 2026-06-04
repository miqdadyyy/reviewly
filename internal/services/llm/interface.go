package llm

import (
	"context"

	"github.com/miqdadyyy/reviewly/internal/pkg/errors"
	providerrpm "github.com/miqdadyyy/reviewly/internal/repository/provider/models"
	llmsm "github.com/miqdadyyy/reviewly/internal/services/llm/models"
)

type StreamHandler func(chunk llmsm.StreamChunk) error

type ILLMFactory interface {
	ForProvider(provider *providerrpm.Provider) (service ILLMService, err errors.IError)
}

type ILLMService interface {
	Complete(ctx context.Context, req llmsm.CompletionRequest) (result *llmsm.CompletionResult, err errors.IError)
	StreamComplete(ctx context.Context, req llmsm.CompletionRequest, onChunk StreamHandler) (result *llmsm.CompletionResult, err errors.IError)
	ListModels(ctx context.Context) (models []string, err errors.IError)
}
