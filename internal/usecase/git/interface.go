package repo

import (
	"context"

	"github.com/miqdadyyy/reviewly/internal/pkg/errors"
	repoucm "github.com/miqdadyyy/reviewly/internal/usecase/repo/models"
)

type IRepoUsecase interface {
	RegisterProvider(
		ctx context.Context,
		request repoucm.RegisterProviderRequest,
	) (response repoucm.RegisterProviderResponse, err errors.IError)
	Connect(
		ctx context.Context,
		providerID int64,
	) (response repoucm.ConnectResponse, err errors.IError)
	HandleCallback(
		ctx context.Context,
		request repoucm.CallbackRequest,
	) (response repoucm.CallbackResponse, err errors.IError)
	GenerateGithubAppManifest(
		ctx context.Context,
		request repoucm.GithubAppManifestRequest,
	) (response repoucm.GithubAppManifestResponse, err errors.IError)
	HandleGithubAppSetup(
		ctx context.Context,
		code, state string,
	) (redirectURL string, err errors.IError)
	GetGithubAppInstallURL(
		ctx context.Context,
		providerID int64,
	) (response repoucm.GithubAppInstallURLResponse, err errors.IError)
	HandleGithubAppInstall(
		ctx context.Context,
		installationID, setupAction, state string,
	) (redirectURL string, err errors.IError)
	List(ctx context.Context) (repos []*repoucm.RepoResponse, err errors.IError)
	UpdateStatus(
		ctx context.Context,
		id int64,
		request repoucm.UpdateRepoStatusRequest,
	) (err errors.IError)
	Disconnect(ctx context.Context, id int64) (err errors.IError)
}
