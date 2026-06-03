package implementation

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gofiber/fiber/v3/client"
	"github.com/golang-jwt/jwt"
	"golang.org/x/oauth2/endpoints"

	"github.com/miqdadyyy/reviewly/internal/constant"
	"github.com/miqdadyyy/reviewly/internal/pkg/errors"
	providerrpm "github.com/miqdadyyy/reviewly/internal/repository/provider/models"
	vcs "github.com/miqdadyyy/reviewly/internal/services/vcs"
	vcssm "github.com/miqdadyyy/reviewly/internal/services/vcs/models"
	"gopkg.in/guregu/null.v4"
)

const (
	githubAPIBaseURL    = "https://api.github.com"
	githubAcceptHeader  = "application/vnd.github+json"
	githubAPIVersion    = "2022-11-28"
	githubJWTExpiry     = 9 * time.Minute
	githubSignaturePfix = "sha256="
)

type GithubVCSService struct {
	meta    providerrpm.ProviderGithubMetadata
	http    *client.Client
	signJWT func(meta providerrpm.ProviderGithubMetadata, now time.Time) (string, error)

	oauth     *oauthClient
	oauthAuth *oauthAuthenticator

	mu          sync.Mutex
	cachedToken vcssm.AccessToken
}

func NewGithubVCSService(
	meta providerrpm.ProviderGithubMetadata,
	persist vcs.TokenPersister,
) vcs.IVCSService {
	oauthCli := newOAuthClient(meta.OAuthApp, endpoints.GitHub)
	return &GithubVCSService{
		meta:      meta,
		http:      newHTTPClient(githubAPIBaseURL),
		signJWT:   signGithubJWT,
		oauth:     oauthCli,
		oauthAuth: &oauthAuthenticator{tokens: meta.OAuth, client: oauthCli, persist: persist},
	}
}

func (s *GithubVCSService) AuthorizeURL(state string) (string, errors.IError) {
	return s.oauth.authorizeURL(state)
}

func (s *GithubVCSService) ExchangeCode(ctx context.Context, code string) (providerrpm.OAuthTokens, errors.IError) {
	return s.oauth.exchange(ctx, code)
}

func (s *GithubVCSService) GetAccessToken(ctx context.Context) (vcssm.AccessToken, errors.IError) {
	if s.meta.AuthMode == providerrpm.AuthModeOAuth {
		return s.oauthAuth.accessToken(ctx)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.cachedToken.Token != "" && !s.cachedToken.IsExpired() {
		return s.cachedToken, nil
	}

	appJWT, err := s.signJWT(s.meta, time.Now())
	if err != nil {
		return vcssm.AccessToken{}, errors.New(http.StatusInternalServerError, fmt.Errorf("sign github jwt: %w", err))
	}

	var out struct {
		Token     string `json:"token"`
		ExpiresAt string `json:"expires_at"`
	}
	url := fmt.Sprintf("/app/installations/%s/access_tokens", s.meta.InstallationID)
	req := s.http.R().
		SetHeader("Authorization", "Bearer "+appJWT).
		SetHeader("Accept", githubAcceptHeader).
		SetHeader("X-GitHub-Api-Version", githubAPIVersion)
	if ierr := doJSON(ctx, req, http.MethodPost, url, &out); ierr != nil {
		return vcssm.AccessToken{}, ierr
	}

	token := vcssm.AccessToken{Token: out.Token}
	if expiresAt, perr := time.Parse(time.RFC3339, out.ExpiresAt); perr == nil {
		token.ExpiresAt = null.TimeFrom(expiresAt.Add(-1 * time.Minute))
	}
	s.cachedToken = token
	return token, nil
}

func (s *GithubVCSService) ListRepos(ctx context.Context) ([]*vcssm.Repository, errors.IError) {
	token, ierr := s.GetAccessToken(ctx)
	if ierr != nil {
		return nil, ierr
	}

	repos := make([]*vcssm.Repository, 0)
	for page := 1; page <= listReposPageCap; page++ {
		var out []githubRepository
		url := fmt.Sprintf(
			"/user/repos?per_page=%d&page=%d&affiliation=owner,collaborator,organization_member&sort=full_name",
			listReposPageSize, page,
		)
		if ierr := doJSON(ctx, s.authedReq(token), http.MethodGet, url, &out); ierr != nil {
			return nil, ierr
		}
		for i := range out {
			repos = append(repos, out[i].toRepoModel())
		}
		if len(out) < listReposPageSize {
			break
		}
	}
	return repos, nil
}

func (s *GithubVCSService) GetPullRequest(
	ctx context.Context,
	ref vcssm.PullRequestRef,
) (*vcssm.PullRequest, errors.IError) {
	token, ierr := s.GetAccessToken(ctx)
	if ierr != nil {
		return nil, ierr
	}
	owner, repo := s.resolveRepo(ref)

	var out githubPullRequest
	url := fmt.Sprintf("/repos/%s/%s/pulls/%d", owner, repo, ref.Number)
	if ierr := doJSON(ctx, s.authedReq(token), http.MethodGet, url, &out); ierr != nil {
		return nil, ierr
	}
	return out.toModel(), nil
}

func (s *GithubVCSService) GetChangedFiles(
	ctx context.Context,
	ref vcssm.PullRequestRef,
) ([]*vcssm.ChangedFile, errors.IError) {
	token, ierr := s.GetAccessToken(ctx)
	if ierr != nil {
		return nil, ierr
	}
	owner, repo := s.resolveRepo(ref)

	var out []githubChangedFile
	url := fmt.Sprintf("/repos/%s/%s/pulls/%d/files?per_page=100", owner, repo, ref.Number)
	if ierr := doJSON(ctx, s.authedReq(token), http.MethodGet, url, &out); ierr != nil {
		return nil, ierr
	}

	files := make([]*vcssm.ChangedFile, 0, len(out))
	for i := range out {
		files = append(files, out[i].toModel())
	}
	return files, nil
}

func (s *GithubVCSService) GetFileContent(
	ctx context.Context,
	ref vcssm.FileContentRef,
) (*vcssm.FileContent, errors.IError) {
	token, ierr := s.GetAccessToken(ctx)
	if ierr != nil {
		return nil, ierr
	}
	owner := ref.Owner
	repo := ref.Repo

	var out struct {
		Content  string `json:"content"`
		Encoding string `json:"encoding"`
		SHA      string `json:"sha"`
	}
	url := fmt.Sprintf("/repos/%s/%s/contents/%s?ref=%s", owner, repo, ref.Path, ref.Ref)
	if ierr := doJSON(ctx, s.authedReq(token), http.MethodGet, url, &out); ierr != nil {
		return nil, ierr
	}

	decoded, derr := decodeGithubContent(out.Content, out.Encoding)
	if derr != nil {
		return nil, errors.New(http.StatusBadGateway, derr)
	}
	return &vcssm.FileContent{
		Path:    ref.Path,
		Ref:     ref.Ref,
		Content: decoded,
		SHA:     null.StringFrom(out.SHA),
	}, nil
}

func (s *GithubVCSService) VerifyWebhook(_ context.Context, req vcssm.WebhookRequest) errors.IError {
	signature := strings.TrimPrefix(header(req.Headers, "x-hub-signature-256"), githubSignaturePfix)
	if !verifyHMACSHA256(s.meta.WebhookSecret, signature, req.Body) {
		return errors.New(http.StatusUnauthorized, fmt.Errorf("invalid github webhook signature"))
	}
	return nil
}

func (s *GithubVCSService) ParseWebhook(
	_ context.Context,
	req vcssm.WebhookRequest,
) (*vcssm.WebhookEvent, errors.IError) {
	if header(req.Headers, "x-github-event") != "pull_request" {
		return &vcssm.WebhookEvent{Type: vcssm.WebhookEventUnsupported, Provider: constant.ProviderTypeGitHub}, nil
	}

	var payload struct {
		Action      string `json:"action"`
		Number      int64  `json:"number"`
		PullRequest struct {
			Number int64 `json:"number"`
		} `json:"pull_request"`
		Repository struct {
			Name  string `json:"name"`
			Owner struct {
				Login string `json:"login"`
			} `json:"owner"`
		} `json:"repository"`
	}
	if err := json.Unmarshal(req.Body, &payload); err != nil {
		return nil, errors.New(http.StatusBadRequest, fmt.Errorf("parse github webhook: %w", err))
	}

	eventType := mapGithubAction(payload.Action)
	number := payload.Number
	if number == 0 {
		number = payload.PullRequest.Number
	}
	return &vcssm.WebhookEvent{
		Type:     eventType,
		Provider: constant.ProviderTypeGitHub,
		Ref: vcssm.PullRequestRef{
			Owner:  payload.Repository.Owner.Login,
			Repo:   payload.Repository.Name,
			Number: number,
		},
	}, nil
}

func (s *GithubVCSService) authedReq(token vcssm.AccessToken) *client.Request {
	return s.http.R().
		SetHeader("Authorization", "Bearer "+token.Token).
		SetHeader("Accept", githubAcceptHeader).
		SetHeader("X-GitHub-Api-Version", githubAPIVersion)
}

func (s *GithubVCSService) resolveRepo(ref vcssm.PullRequestRef) (owner, repo string) {
	return ref.Owner, ref.Repo
}

func signGithubJWT(meta providerrpm.ProviderGithubMetadata, now time.Time) (string, error) {
	key, err := jwt.ParseRSAPrivateKeyFromPEM([]byte(meta.PrivateKey))
	if err != nil {
		return "", fmt.Errorf("parse rsa private key: %w", err)
	}
	claims := jwt.StandardClaims{
		Issuer:    meta.AppID,
		IssuedAt:  now.Add(-30 * time.Second).Unix(),
		ExpiresAt: now.Add(githubJWTExpiry).Unix(),
	}
	return jwt.NewWithClaims(jwt.SigningMethodRS256, claims).SignedString(key)
}

func mapGithubAction(action string) vcssm.WebhookEventType {
	switch action {
	case "opened", "reopened":
		return vcssm.WebhookEventPullRequestOpened
	case "synchronize":
		return vcssm.WebhookEventPullRequestUpdated
	default:
		return vcssm.WebhookEventUnsupported
	}
}

func decodeGithubContent(content, encoding string) ([]byte, error) {
	if encoding != "base64" {
		return []byte(content), nil
	}
	return base64.StdEncoding.DecodeString(strings.ReplaceAll(content, "\n", ""))
}

type githubPullRequest struct {
	Number int64  `json:"number"`
	Title  string `json:"title"`
	Body   string `json:"body"`
	State  string `json:"state"`
	Merged bool   `json:"merged"`
	URL    string `json:"html_url"`
	User   struct {
		Login string `json:"login"`
	} `json:"user"`
	Head struct {
		Ref string `json:"ref"`
		SHA string `json:"sha"`
	} `json:"head"`
	Base struct {
		Ref string `json:"ref"`
		SHA string `json:"sha"`
	} `json:"base"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (p githubPullRequest) toModel() *vcssm.PullRequest {
	state := vcssm.PullRequestStateOpen
	switch {
	case p.Merged:
		state = vcssm.PullRequestStateMerged
	case p.State == "closed":
		state = vcssm.PullRequestStateClosed
	}
	return &vcssm.PullRequest{
		Number:       p.Number,
		Title:        p.Title,
		Description:  p.Body,
		State:        state,
		Author:       p.User.Login,
		URL:          p.URL,
		SourceBranch: p.Head.Ref,
		TargetBranch: p.Base.Ref,
		HeadSHA:      p.Head.SHA,
		BaseSHA:      p.Base.SHA,
		CreatedAt:    null.TimeFrom(p.CreatedAt),
		UpdatedAt:    null.TimeFrom(p.UpdatedAt),
	}
}

type githubChangedFile struct {
	Filename         string `json:"filename"`
	PreviousFilename string `json:"previous_filename"`
	Status           string `json:"status"`
	Additions        int    `json:"additions"`
	Deletions        int    `json:"deletions"`
	Patch            string `json:"patch"`
}

func (f githubChangedFile) toModel() *vcssm.ChangedFile {
	cf := &vcssm.ChangedFile{
		Path:       f.Filename,
		ChangeType: mapGithubChangeType(f.Status),
		Additions:  f.Additions,
		Deletions:  f.Deletions,
	}
	if f.PreviousFilename != "" {
		cf.PreviousPath = null.StringFrom(f.PreviousFilename)
	}
	if f.Patch != "" {
		cf.Patch = null.StringFrom(f.Patch)
	}
	return cf
}

func mapGithubChangeType(status string) vcssm.FileChangeType {
	switch status {
	case "added":
		return vcssm.FileChangeAdded
	case "removed":
		return vcssm.FileChangeRemoved
	case "renamed":
		return vcssm.FileChangeRenamed
	default:
		return vcssm.FileChangeModified
	}
}

type githubRepository struct {
	ID            int64  `json:"id"`
	Name          string `json:"name"`
	FullName      string `json:"full_name"`
	Private       bool   `json:"private"`
	HTMLURL       string `json:"html_url"`
	DefaultBranch string `json:"default_branch"`
	Language      string `json:"language"`
	Owner         struct {
		Login string `json:"login"`
	} `json:"owner"`
}

func (r githubRepository) toRepoModel() *vcssm.Repository {
	return &vcssm.Repository{
		ExternalID:    fmt.Sprint(r.ID),
		Name:          r.Name,
		FullName:      r.FullName,
		Owner:         r.Owner.Login,
		DefaultBranch: r.DefaultBranch,
		Language:      r.Language,
		Private:       r.Private,
		HTMLURL:       r.HTMLURL,
	}
}
