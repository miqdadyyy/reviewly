package implementation

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/client"
	"golang.org/x/oauth2/bitbucket"

	"github.com/miqdadyyy/reviewly/internal/constant"
	"github.com/miqdadyyy/reviewly/internal/pkg/errors"
	providerrpm "github.com/miqdadyyy/reviewly/internal/repository/provider/models"
	vcs "github.com/miqdadyyy/reviewly/internal/services/vcs"
	vcssm "github.com/miqdadyyy/reviewly/internal/services/vcs/models"
	"gopkg.in/guregu/null.v4"
)

type BitbucketVCSService struct {
	meta      providerrpm.ProviderBitbucketMetadata
	http      *client.Client
	oauth     *oauthClient
	oauthAuth *oauthAuthenticator
}

func NewBitbucketVCSService(
	meta providerrpm.ProviderBitbucketMetadata,
	persist vcs.TokenPersister,
) vcs.IVCSService {
	oauthCli := newOAuthClient(meta.OAuthApp, bitbucket.Endpoint)
	return &BitbucketVCSService{
		meta:      meta,
		http:      newHTTPClient(constant.VCSBitbucketAPIBaseURL),
		oauth:     oauthCli,
		oauthAuth: &oauthAuthenticator{tokens: meta.OAuth, client: oauthCli, persist: persist},
	}
}

func (s *BitbucketVCSService) AuthorizeURL(state string) (string, errors.IError) {
	return s.oauth.authorizeURL(state)
}

func (s *BitbucketVCSService) ExchangeCode(ctx context.Context, code string) (providerrpm.OAuthTokens, errors.IError) {
	return s.oauth.exchange(ctx, code)
}

func (s *BitbucketVCSService) GetAccessToken(ctx context.Context) (vcssm.AccessToken, errors.IError) {
	if s.meta.AuthMode == constant.ProviderAuthModeOAuth {
		return s.oauthAuth.accessToken(ctx)
	}
	return vcssm.AccessToken{Token: s.meta.Token}, nil
}

func (s *BitbucketVCSService) GetPullRequest(
	ctx context.Context,
	ref vcssm.PullRequestRef,
) (*vcssm.PullRequest, errors.IError) {
	token, ierr := s.GetAccessToken(ctx)
	if ierr != nil {
		return nil, ierr
	}
	workspace := firstNonEmpty(ref.Workspace, s.meta.Workspace)

	var out bitbucketPullRequest
	endpoint := fmt.Sprintf("/repositories/%s/%s/pullrequests/%d", workspace, ref.Repo, ref.Number)
	if ierr := doJSON(ctx, s.authedReqWithToken(token.Token), http.MethodGet, endpoint, &out); ierr != nil {
		return nil, ierr
	}
	return out.toModel(), nil
}

func (s *BitbucketVCSService) GetChangedFiles(
	ctx context.Context,
	ref vcssm.PullRequestRef,
) ([]*vcssm.ChangedFile, errors.IError) {
	token, ierr := s.GetAccessToken(ctx)
	if ierr != nil {
		return nil, ierr
	}
	workspace := firstNonEmpty(ref.Workspace, s.meta.Workspace)

	endpoint := fmt.Sprintf("/repositories/%s/%s/pullrequests/%d/diff", workspace, ref.Repo, ref.Number)
	body, ierr := doRaw(ctx, s.authedReqWithToken(token.Token), http.MethodGet, endpoint)
	if ierr != nil {
		return nil, ierr
	}
	return parseUnifiedDiff(string(body)), nil
}

func (s *BitbucketVCSService) GetFileContent(
	ctx context.Context,
	ref vcssm.FileContentRef,
) (*vcssm.FileContent, errors.IError) {
	token, ierr := s.GetAccessToken(ctx)
	if ierr != nil {
		return nil, ierr
	}
	workspace := firstNonEmpty(ref.Workspace, s.meta.Workspace)

	endpoint := fmt.Sprintf("/repositories/%s/%s/src/%s/%s", workspace, ref.Repo, ref.Ref, ref.Path)
	body, ierr := doRaw(ctx, s.authedReqWithToken(token.Token), http.MethodGet, endpoint)
	if ierr != nil {
		return nil, ierr
	}
	return &vcssm.FileContent{
		Path:    ref.Path,
		Ref:     ref.Ref,
		Content: body,
	}, nil
}

func (s *BitbucketVCSService) ListRepos(ctx context.Context) ([]*vcssm.Repository, errors.IError) {
	token, ierr := s.GetAccessToken(ctx)
	if ierr != nil {
		return nil, ierr
	}
	workspace := firstNonEmpty(s.meta.Workspace)

	repos := make([]*vcssm.Repository, 0)
	endpoint := fmt.Sprintf("/repositories/%s?pagelen=%d", workspace, constant.VCSListReposPageSize)
	for page := 0; page < constant.VCSListReposPageCap && endpoint != ""; page++ {
		var out bitbucketRepoPage
		if ierr := doJSON(ctx, s.authedReqWithToken(token.Token), http.MethodGet, endpoint, &out); ierr != nil {
			return nil, ierr
		}
		for i := range out.Values {
			repos = append(repos, out.Values[i].toRepoModel())
		}
		endpoint = out.Next
	}
	return repos, nil
}

func (s *BitbucketVCSService) VerifyWebhook(_ context.Context, req vcssm.WebhookRequest) errors.IError {
	if !s.meta.WebhookSecret.Valid {
		return nil
	}
	signature := strings.TrimPrefix(header(req.Headers, "x-hub-signature"), constant.VCSGitHubSignaturePfix)
	if !verifyHMACSHA256(s.meta.WebhookSecret.String, signature, req.Body) {
		return errors.New(fiber.StatusUnauthorized, fmt.Errorf("invalid bitbucket webhook signature"))
	}
	return nil
}

func (s *BitbucketVCSService) ParseWebhook(
	_ context.Context,
	req vcssm.WebhookRequest,
) (*vcssm.WebhookEvent, errors.IError) {
	eventKey := header(req.Headers, "x-event-key")
	eventType := mapBitbucketEvent(eventKey)
	if eventType == constant.WebhookEventUnsupported {
		return &vcssm.WebhookEvent{Type: constant.WebhookEventUnsupported, Provider: constant.ProviderTypeBitbucket}, nil
	}

	var payload struct {
		PullRequest struct {
			ID int64 `json:"id"`
		} `json:"pullrequest"`
		Repository struct {
			Name      string `json:"name"`
			FullName  string `json:"full_name"`
			Workspace struct {
				Slug string `json:"slug"`
			} `json:"workspace"`
		} `json:"repository"`
	}
	if err := json.Unmarshal(req.Body, &payload); err != nil {
		return nil, errors.New(fiber.StatusBadRequest, fmt.Errorf("parse bitbucket webhook: %w", err))
	}

	workspace, repo := splitFullName(payload.Repository.FullName)
	if workspace == "" {
		workspace = payload.Repository.Workspace.Slug
	}
	if repo == "" {
		repo = payload.Repository.Name
	}
	return &vcssm.WebhookEvent{
		Type:     eventType,
		Provider: constant.ProviderTypeBitbucket,
		Ref: vcssm.PullRequestRef{
			Workspace: workspace,
			Repo:      repo,
			Number:    payload.PullRequest.ID,
		},
	}, nil
}

func (s *BitbucketVCSService) authedReqWithToken(token string) *client.Request {
	return s.http.R().SetHeader("Authorization", "Bearer "+token)
}

func mapBitbucketEvent(eventKey string) constant.WebhookEventType {
	switch eventKey {
	case "pullrequest:created":
		return constant.WebhookEventPullRequestOpened
	case "pullrequest:updated":
		return constant.WebhookEventPullRequestUpdated
	default:
		return constant.WebhookEventUnsupported
	}
}

func splitFullName(fullName string) (workspace, repo string) {
	parts := strings.SplitN(fullName, "/", 2)
	if len(parts) != 2 {
		return "", ""
	}
	return parts[0], parts[1]
}

type bitbucketPullRequest struct {
	ID          int64     `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	State       string    `json:"state"`
	CreatedOn   time.Time `json:"created_on"`
	UpdatedOn   time.Time `json:"updated_on"`
	Author      struct {
		Nickname string `json:"nickname"`
	} `json:"author"`
	Source struct {
		Branch struct {
			Name string `json:"name"`
		} `json:"branch"`
		Commit struct {
			Hash string `json:"hash"`
		} `json:"commit"`
	} `json:"source"`
	Destination struct {
		Branch struct {
			Name string `json:"name"`
		} `json:"branch"`
		Commit struct {
			Hash string `json:"hash"`
		} `json:"commit"`
	} `json:"destination"`
	Links struct {
		HTML struct {
			Href string `json:"href"`
		} `json:"html"`
	} `json:"links"`
}

func (p bitbucketPullRequest) toModel() *vcssm.PullRequest {
	state := constant.PullRequestStateOpen
	switch p.State {
	case "MERGED":
		state = constant.PullRequestStateMerged
	case "DECLINED", "SUPERSEDED":
		state = constant.PullRequestStateClosed
	}
	return &vcssm.PullRequest{
		Number:       p.ID,
		Title:        p.Title,
		Description:  p.Description,
		State:        state,
		Author:       p.Author.Nickname,
		URL:          p.Links.HTML.Href,
		SourceBranch: p.Source.Branch.Name,
		TargetBranch: p.Destination.Branch.Name,
		HeadSHA:      p.Source.Commit.Hash,
		BaseSHA:      p.Destination.Commit.Hash,
		CreatedAt:    null.TimeFrom(p.CreatedOn),
		UpdatedAt:    null.TimeFrom(p.UpdatedOn),
	}
}

type bitbucketRepoPage struct {
	Values []bitbucketRepository `json:"values"`
	Next   string                `json:"next"`
}

type bitbucketRepository struct {
	UUID      string `json:"uuid"`
	Name      string `json:"name"`
	FullName  string `json:"full_name"`
	IsPrivate bool   `json:"is_private"`
	Language  string `json:"language"`
	Workspace struct {
		Slug string `json:"slug"`
	} `json:"workspace"`
	MainBranch struct {
		Name string `json:"name"`
	} `json:"mainbranch"`
	Links struct {
		HTML struct {
			Href string `json:"href"`
		} `json:"html"`
	} `json:"links"`
}

func (r bitbucketRepository) toRepoModel() *vcssm.Repository {
	return &vcssm.Repository{
		ExternalID:    r.UUID,
		Name:          r.Name,
		FullName:      r.FullName,
		Owner:         r.Workspace.Slug,
		DefaultBranch: r.MainBranch.Name,
		Language:      r.Language,
		Private:       r.IsPrivate,
		HTMLURL:       r.Links.HTML.Href,
	}
}
