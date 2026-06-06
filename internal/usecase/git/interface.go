package git

import (
	"context"

	"github.com/miqdadyyy/reviewly/internal/pkg/errors"
	gitucm "github.com/miqdadyyy/reviewly/internal/usecase/git/models"
)

type IGitUsecase interface {
	RegisterGitProvider(
		ctx context.Context,
		request gitucm.RegisterGitProviderRequest,
	) (response gitucm.RegisterGitProviderResponse, errs errors.IError)
	ConnectGitProvider(
		ctx context.Context,
		request gitucm.ConnectGitProviderRequest,
	) (response gitucm.ConnectGitProviderResponse, errs errors.IError)
	ProcessGitCallback(
		ctx context.Context,
		request gitucm.ProcessGitCallbackRequest,
	) (response gitucm.ProcessGitCallbackResponse, errs errors.IError)
	GenerateGithubAppManifest(
		ctx context.Context,
		request gitucm.GithubAppManifestRequest,
	) (response gitucm.GithubAppManifestResponse, errs errors.IError)
	ProcessGithubAppSetup(
		ctx context.Context,
		request gitucm.ProcessGithubAppSetupRequest,
	) (response gitucm.ProcessGithubAppSetupResponse, errs errors.IError)
	GetGithubAppInstallURL(
		ctx context.Context,
		request gitucm.GetGithubAppInstallURLRequest,
	) (response gitucm.GetGithubAppInstallURLResponse, errs errors.IError)
	ProcessGithubAppInstall(
		ctx context.Context,
		request gitucm.ProcessGithubAppInstallRequest,
	) (response gitucm.ProcessGithubAppInstallResponse, errs errors.IError)
	ListGitRepositories(
		ctx context.Context,
	) (response gitucm.ListGitRepositoriesResponse, errs errors.IError)
	UpdateGitRepositoryStatus(
		ctx context.Context,
		request gitucm.UpdateGitRepositoryStatusRequest,
	) (errs errors.IError)
	UpdateGitRepositoryAIConnector(
		ctx context.Context,
		request gitucm.UpdateGitRepositoryAIConnectorRequest,
	) (errs errors.IError)
	DisconnectGitRepository(
		ctx context.Context,
		request gitucm.DisconnectGitRepositoryRequest,
	) (errs errors.IError)
	ProcessIncomingWebhook(
		ctx context.Context,
		request gitucm.ProcessIncomingWebhookRequest,
	) (response gitucm.ProcessIncomingWebhookResponse, errs errors.IError)
}
