package implementation

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/gofiber/fiber/v3"
	"gopkg.in/guregu/null.v4"

	"github.com/miqdadyyy/reviewly/internal/constant"
	"github.com/miqdadyyy/reviewly/internal/pkg/cache"
	"github.com/miqdadyyy/reviewly/internal/pkg/errors"
	"github.com/miqdadyyy/reviewly/internal/pkg/log"
	connectedreporp "github.com/miqdadyyy/reviewly/internal/repository/connectedrepo"
	connectedreporpm "github.com/miqdadyyy/reviewly/internal/repository/connectedrepo/models"
	providerrp "github.com/miqdadyyy/reviewly/internal/repository/provider"
	providerrpm "github.com/miqdadyyy/reviewly/internal/repository/provider/models"
	vcs "github.com/miqdadyyy/reviewly/internal/services/vcs"
	vcssm "github.com/miqdadyyy/reviewly/internal/services/vcs/models"
	prfetcheruc "github.com/miqdadyyy/reviewly/internal/usecase/prfetcher"
	prfetcherucm "github.com/miqdadyyy/reviewly/internal/usecase/prfetcher/models"
)

type PRFetcherUsecase struct {
	vcsFactory    vcs.IVCSFactory
	providerRepo  providerrp.IProviderRepository
	connectedRepo connectedreporp.IConnectedRepoRepository
	cache         cache.ICache
}

func NewPRFetcherUsecase(
	vcsFactory vcs.IVCSFactory,
	providerRepo providerrp.IProviderRepository,
	connectedRepo connectedreporp.IConnectedRepoRepository,
	cacheClient cache.ICache,
) prfetcheruc.IPRFetcherUsecase {
	return &PRFetcherUsecase{
		vcsFactory:    vcsFactory,
		providerRepo:  providerRepo,
		connectedRepo: connectedRepo,
		cache:         cacheClient,
	}
}

func (u *PRFetcherUsecase) FetchPRDiff(
	ctx context.Context,
	req prfetcherucm.FetchPRDiffRequest,
) (*prfetcherucm.FetchPRDiffResponse, errors.IError) {
	logger := log.WithContext(ctx)
	budget := normalizeChunkTokens(req.MaxChunkTokens.ValueOrZero())

	if !req.NoCache {
		if cached := u.readCache(ctx, req, budget); cached != nil {
			cached.FromCache = true
			return cached, nil
		}
	}

	connected, errs := u.loadConnectedRepo(ctx, req.RepoID)
	if errs != nil {
		logger.Errorf("failed to load connected repo %d: %s", req.RepoID, errs.Error())
		return nil, errs
	}

	provider, errs := u.loadProvider(ctx, connected.ProviderID)
	if errs != nil {
		logger.Errorf("failed to load provider %d for repo %d: %s", connected.ProviderID, req.RepoID, errs.Error())
		return nil, errs
	}

	persist := u.tokenPersister(provider.ID)
	vcsSvc, errs := u.vcsFactory.ForProvider(provider, persist)
	if errs != nil {
		logger.Errorf("failed to create vcs service for provider %d: %s", provider.ID, errs.Error())
		return nil, errs
	}

	ref := buildPullRequestRef(connected, req.Number)

	pr, errs := vcsSvc.GetPullRequest(ctx, ref)
	if errs != nil {
		logger.Errorf("failed to fetch pull request %d for repo %d: %s", req.Number, req.RepoID, errs.Error())
		return nil, errs
	}
	if pr == nil {
		logger.Errorf("pull request %d not found for repo %d", req.Number, req.RepoID)
		return nil, errors.New(fiber.StatusNotFound, errors.ErrPullRequestNotFound)
	}

	files, errs := vcsSvc.GetChangedFiles(ctx, ref)
	if errs != nil {
		logger.Errorf("failed to fetch changed files for pull request %d repo %d: %s", req.Number, req.RepoID, errs.Error())
		return nil, errs
	}

	chunks, skipped := chunkFiles(files, budget)

	resp := &prfetcherucm.FetchPRDiffResponse{
		RepoID:       req.RepoID,
		ProviderType: string(provider.Type),
		PullRequest:  prfetcherucm.NewPullRequestMeta(pr),
		Chunks:       chunks,
		SkippedFiles: skipped,
		FileCount:    len(files),
		ChunkCount:   len(chunks),
	}

	if !req.NoCache {
		u.writeCache(ctx, req, budget, resp)
	}
	return resp, nil
}

func (u *PRFetcherUsecase) loadConnectedRepo(
	ctx context.Context,
	repoID int64,
) (*connectedreporpm.ConnectedRepo, errors.IError) {
	item, err := u.connectedRepo.First(ctx, connectedreporpm.FindByPayload{ID: null.IntFrom(repoID)})
	if err != nil {
		return nil, errors.New(fiber.StatusNotFound, errors.ErrConnectedRepoNotFound)
	}
	if item == nil {
		return nil, errors.New(fiber.StatusNotFound, errors.ErrConnectedRepoNotFound)
	}
	return item, nil
}

func (u *PRFetcherUsecase) loadProvider(
	ctx context.Context,
	providerID int64,
) (*providerrpm.Provider, errors.IError) {
	provider, err := u.providerRepo.First(ctx, providerrpm.FindByPayload{ID: null.IntFrom(providerID)})
	if err != nil {
		return nil, errors.New(fiber.StatusNotFound, errors.ErrProviderNotFound)
	}
	if provider == nil {
		return nil, errors.New(fiber.StatusNotFound, errors.ErrProviderNotFound)
	}
	return provider, nil
}

func (u *PRFetcherUsecase) tokenPersister(providerID int64) vcs.TokenPersister {
	return func(ctx context.Context, tokens providerrpm.OAuthTokens) errors.IError {
		if err := u.providerRepo.UpdateOAuthTokens(ctx, providerID, tokens); err != nil {
			log.WithContext(ctx).Errorf("failed to persist refreshed oauth tokens for provider %d: %s", providerID, err.Error())
			return errors.New(fiber.StatusInternalServerError, err)
		}
		return nil
	}
}

// buildPullRequestRef derives the provider-native PR reference from a connected
// repository. The repo's Owner and ExternalID cover GitHub/Bitbucket (owner +
// repo) and GitLab (project id); the concrete VCS service fills any remaining
// provider-specific fields from its own metadata.
func buildPullRequestRef(repo *connectedreporpm.ConnectedRepo, number int64) vcssm.PullRequestRef {
	owner := repo.Owner
	name := repo.Name
	if owner == "" || name == "" {
		if parts := strings.SplitN(repo.FullName, "/", 2); len(parts) == 2 {
			if owner == "" {
				owner = parts[0]
			}
			if name == "" {
				name = parts[1]
			}
		}
	}
	return vcssm.PullRequestRef{
		Owner:     owner,
		Repo:      name,
		ProjectID: repo.ExternalID,
		Workspace: owner,
		Number:    number,
	}
}

func (u *PRFetcherUsecase) cacheKey(req prfetcherucm.FetchPRDiffRequest, budget int) string {
	return fmt.Sprintf("%s:%d:%d:%d", constant.PRFetcherCacheKeyPrefix, req.RepoID, req.Number, budget)
}

func (u *PRFetcherUsecase) readCache(
	ctx context.Context,
	req prfetcherucm.FetchPRDiffRequest,
	budget int,
) *prfetcherucm.FetchPRDiffResponse {
	if u.cache == nil {
		return nil
	}
	raw, err := u.cache.Get(ctx, u.cacheKey(req, budget)).String()
	if err != nil || raw == "" {
		return nil
	}
	var resp prfetcherucm.FetchPRDiffResponse
	if err := json.Unmarshal([]byte(raw), &resp); err != nil {
		log.WithContext(ctx).Errorf("failed to decode cached pr diff for repo %d pr %d: %s", req.RepoID, req.Number, err.Error())
		return nil
	}
	return &resp
}

func (u *PRFetcherUsecase) writeCache(
	ctx context.Context,
	req prfetcherucm.FetchPRDiffRequest,
	budget int,
	resp *prfetcherucm.FetchPRDiffResponse,
) {
	if u.cache == nil {
		return
	}
	payload, err := json.Marshal(resp)
	if err != nil {
		log.WithContext(ctx).Errorf("failed to encode pr diff for cache repo %d pr %d: %s", req.RepoID, req.Number, err.Error())
		return
	}
	ttl := int(constant.PRFetcherCacheTTL.Seconds())
	if err := u.cache.SetWithExpire(ctx, u.cacheKey(req, budget), ttl, string(payload)).Error(); err != nil {
		log.WithContext(ctx).Errorf("failed to cache pr diff for repo %d pr %d: %s", req.RepoID, req.Number, err.Error())
	}
}
