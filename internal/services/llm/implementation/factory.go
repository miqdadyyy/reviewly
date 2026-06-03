package implementation

import (
	"github.com/gofiber/fiber/v3"

	"github.com/miqdadyyy/reviewly/internal/constant"
	"github.com/miqdadyyy/reviewly/internal/pkg/errors"
	providerrpm "github.com/miqdadyyy/reviewly/internal/repository/provider/models"
	llm "github.com/miqdadyyy/reviewly/internal/services/llm"
)

type LLMFactory struct{}

func NewLLMFactory() llm.ILLMFactory {
	return &LLMFactory{}
}

func (f *LLMFactory) ForProvider(
	provider *providerrpm.Provider,
) (llm.ILLMService, errors.IError) {
	meta, err := provider.AIMetadata()
	if err != nil {
		return nil, errors.New(fiber.StatusBadRequest, err)
	}

	switch provider.Type {
	case constant.ProviderTypeOpenAI:
		return NewOpenAIService(meta.BaseURL, meta.APIKey, meta.Model), nil
	case constant.ProviderTypeAnthropic:
		return NewAnthropicService(meta.BaseURL, meta.APIKey, meta.Model), nil
	case constant.ProviderTypeCustom:
		return NewCustomService(meta.BaseURL, meta.APIKey, meta.Model), nil
	default:
		return nil, errors.New(fiber.StatusBadRequest, errors.ErrUnsupportedLLMProvider)
	}
}
