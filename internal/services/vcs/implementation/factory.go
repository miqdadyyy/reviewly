package implementation

import (
	"fmt"

	"github.com/gofiber/fiber/v3"
	"github.com/miqdadyyy/reviewly/internal/constant"
	"github.com/miqdadyyy/reviewly/internal/pkg/errors"
	providerrpm "github.com/miqdadyyy/reviewly/internal/repository/provider/models"
	vcs "github.com/miqdadyyy/reviewly/internal/services/vcs"
)

type VCSFactory struct{}

func NewVCSFactory() vcs.IVCSFactory {
	return &VCSFactory{}
}

func (f *VCSFactory) ForProvider(
	provider *providerrpm.Provider,
	persist vcs.TokenPersister,
) (vcs.IVCSService, errors.IError) {
	switch provider.Type {
	case constant.ProviderTypeGitHub:
		var meta providerrpm.ProviderGithubMetadata
		if err := provider.GetMetadata(&meta); err != nil {
			return nil, errors.New(fiber.StatusInternalServerError, err)
		}
		return NewGithubVCSService(meta, persist), nil
	case constant.ProviderTypeGitLab:
		var meta providerrpm.ProviderGitlabMetadata
		if err := provider.GetMetadata(&meta); err != nil {
			return nil, errors.New(fiber.StatusInternalServerError, err)
		}
		return NewGitlabVCSService(meta, persist), nil
	case constant.ProviderTypeBitbucket:
		var meta providerrpm.ProviderBitbucketMetadata
		if err := provider.GetMetadata(&meta); err != nil {
			return nil, errors.New(fiber.StatusInternalServerError, err)
		}
		return NewBitbucketVCSService(meta, persist), nil
	default:
		return nil, errors.New(fiber.StatusBadRequest, fmt.Errorf("unsupported vcs provider type: %q", provider.Type))
	}
}
