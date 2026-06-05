package implementation

import (
	"context"
	"fmt"

	"github.com/gofiber/fiber/v3"
	"github.com/miqdadyyy/reviewly/internal/constant"
	"github.com/miqdadyyy/reviewly/internal/pkg/errors"
	providerrp "github.com/miqdadyyy/reviewly/internal/repository/provider"
	providerrpm "github.com/miqdadyyy/reviewly/internal/repository/provider/models"
	gitsvc "github.com/miqdadyyy/reviewly/internal/services/git"
)

type GitFactory struct {
	providerRepository providerrp.IProviderRepository
}

func NewGitFactory(
	providerRepository providerrp.IProviderRepository,
) gitsvc.IGitFactory {
	return &GitFactory{
		providerRepository: providerRepository,
	}
}

func (f *GitFactory) WithUpdateOAuthTokenPersist(
	provider *providerrpm.Provider,
) gitsvc.TokenPersister {
	return func(ctx context.Context, tokens providerrpm.OAuthTokens) errors.IError {
		if err := f.providerRepository.UpdateOAuthTokens(ctx, provider.ID, tokens); err != nil {
			return errors.New(fiber.StatusInternalServerError, err)
		}
		return nil
	}
}

func (f *GitFactory) ForProvider(
	provider *providerrpm.Provider,
	persist gitsvc.TokenPersister,
) (gitsvc.IGitService, errors.IError) {
	switch provider.Type {
	case constant.ProviderTypeGitHub:
		var meta providerrpm.ProviderGithubMetadata
		if err := provider.GetMetadata(&meta); err != nil {
			return nil, errors.New(fiber.StatusInternalServerError, err)
		}
		return NewGithubGitService(meta, persist), nil
	case constant.ProviderTypeGitLab:
		var meta providerrpm.ProviderGitlabMetadata
		if err := provider.GetMetadata(&meta); err != nil {
			return nil, errors.New(fiber.StatusInternalServerError, err)
		}
		return NewGitlabGitService(meta, persist), nil
	case constant.ProviderTypeBitbucket:
		var meta providerrpm.ProviderBitbucketMetadata
		if err := provider.GetMetadata(&meta); err != nil {
			return nil, errors.New(fiber.StatusInternalServerError, err)
		}
		return NewBitbucketGitService(meta, persist), nil
	default:
		return nil, errors.New(
			fiber.StatusBadRequest,
			fmt.Errorf("unsupported git provider type: %q", provider.Type),
		)
	}
}
