package implementation

import (
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/miqdadyyy/reviewly/internal/constant"
	providerrpm "github.com/miqdadyyy/reviewly/internal/repository/provider/models"
)

func aiProvider(t *testing.T, providerType constant.ProviderType) *providerrpm.Provider {
	t.Helper()
	provider := &providerrpm.Provider{
		Category: constant.ProviderCategoryAI,
		Type:     providerType,
		Name:     string(providerType),
	}
	require.NoError(t, provider.SetMetadata(providerrpm.ProviderAIMetadata{
		AuthMode: constant.ProviderAuthModeAPIKey,
		APIKey:   "sk-key",
		Model:    "some-model",
	}))
	return provider
}

func TestLLMFactory_ForProvider(t *testing.T) {
	factory := NewLLMFactory()

	tests := []struct {
		name         string
		provider     *providerrpm.Provider
		wantErr      bool
		wantHttpCode int
	}{
		{name: "openai", provider: aiProvider(t, constant.ProviderTypeOpenAI)},
		{name: "anthropic", provider: aiProvider(t, constant.ProviderTypeAnthropic)},
		{name: "custom", provider: aiProvider(t, constant.ProviderTypeCustom)},
		{
			name:         "non-ai provider rejected",
			provider:     &providerrpm.Provider{Type: constant.ProviderTypeGitHub},
			wantErr:      true,
			wantHttpCode: fiber.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc, errs := factory.ForProvider(tt.provider)
			if tt.wantErr {
				assert.Nil(t, svc)
				require.NotNil(t, errs)
				assert.Equal(t, tt.wantHttpCode, errs.GetHttpCode())
				return
			}
			require.Nil(t, errs)
			assert.NotNil(t, svc)
		})
	}
}
