package implementation

import (
	"fmt"
	"net/http"

	"github.com/miqdadyyy/reviewly/internal/constant"
	"github.com/miqdadyyy/reviewly/internal/pkg/errors"
	providerrpm "github.com/miqdadyyy/reviewly/internal/repository/provider/models"
	oauth "github.com/miqdadyyy/reviewly/internal/services/oauth"
	vcs "github.com/miqdadyyy/reviewly/internal/services/vcs"
)

type VCSFactory struct {
	oauthFactory oauth.IOAuthFactory
}

func NewVCSFactory(oauthFactory oauth.IOAuthFactory) vcs.IVCSFactory {
	return &VCSFactory{oauthFactory: oauthFactory}
}

func (f *VCSFactory) ForProvider(
	provider *providerrpm.Provider,
	persist vcs.TokenPersister,
) (vcs.IVCSService, errors.IError) {
	switch provider.Type {
	case constant.ProviderTypeGitHub:
		var meta providerrpm.ProviderGithubMetadata
		if err := provider.GetMetadata(&meta); err != nil {
			return nil, errors.New(http.StatusInternalServerError, err)
		}
		oauthSvc, ierr := f.oauthFor(meta.AuthMode, provider.Type)
		if ierr != nil {
			return nil, ierr
		}
		return NewGithubVCSService(meta, oauthSvc, persist), nil
	case constant.ProviderTypeGitLab:
		var meta providerrpm.ProviderGitlabMetadata
		if err := provider.GetMetadata(&meta); err != nil {
			return nil, errors.New(http.StatusInternalServerError, err)
		}
		oauthSvc, ierr := f.oauthFor(meta.AuthMode, provider.Type)
		if ierr != nil {
			return nil, ierr
		}
		return NewGitlabVCSService(meta, oauthSvc, persist), nil
	case constant.ProviderTypeBitbucket:
		var meta providerrpm.ProviderBitbucketMetadata
		if err := provider.GetMetadata(&meta); err != nil {
			return nil, errors.New(http.StatusInternalServerError, err)
		}
		oauthSvc, ierr := f.oauthFor(meta.AuthMode, provider.Type)
		if ierr != nil {
			return nil, ierr
		}
		return NewBitbucketVCSService(meta, oauthSvc, persist), nil
	default:
		return nil, errors.New(http.StatusBadRequest, fmt.Errorf("unsupported vcs provider type: %q", provider.Type))
	}
}

func (f *VCSFactory) oauthFor(
	mode providerrpm.ProviderAuthMode,
	providerType constant.ProviderType,
) (oauth.IOAuthService, errors.IError) {
	if mode != providerrpm.AuthModeOAuth {
		return nil, nil
	}
	return f.oauthFactory.ForType(providerType)
}
