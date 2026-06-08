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

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/client"
	"github.com/golang-jwt/jwt"
	"golang.org/x/oauth2/endpoints"

	"github.com/miqdadyyy/reviewly/internal/constant"
	"github.com/miqdadyyy/reviewly/internal/pkg/errors"
	providerrpm "github.com/miqdadyyy/reviewly/internal/repository/provider/models"
	gitsvc "github.com/miqdadyyy/reviewly/internal/services/git"
	gitsm "github.com/miqdadyyy/reviewly/internal/services/git/models"
	"gopkg.in/guregu/null.v4"
)

type GithubGitService struct {
	meta    providerrpm.ProviderGithubMetadata
	http    *client.Client
	signJWT func(meta providerrpm.ProviderGithubMetadata, now time.Time) (string, error)

	oauth     *oauthClient
	oauthAuth *oauthAuthenticator

	mu          sync.Mutex
	cachedToken gitsm.AccessToken
}

func NewGithubGitService(
	meta providerrpm.ProviderGithubMetadata,
	persist gitsvc.TokenPersister,
) gitsvc.IGitService {
	oauthCli := newOAuthClient(meta.OAuthApp, endpoints.GitHub)
	return &GithubGitService{
		meta:      meta,
		http:      newHTTPClient(constant.GitHubAPIBaseURL),
		signJWT:   signGithubJWT,
		oauth:     oauthCli,
		oauthAuth: &oauthAuthenticator{tokens: meta.OAuth, client: oauthCli, persist: persist},
	}
}

func (s *GithubGitService) AuthorizeURL(state string) (string, errors.IError) {
	return s.oauth.authorizeURL(state)
}

func (s *GithubGitService) ExchangeCode(
	ctx context.Context,
	code string,
) (providerrpm.OAuthTokens, errors.IError) {
	return s.oauth.exchange(ctx, code)
}

func (s *GithubGitService) GetAccessToken(ctx context.Context) (gitsm.AccessToken, errors.IError) {
	if s.meta.AuthMode == constant.ProviderAuthModeOAuth {
		return s.oauthAuth.accessToken(ctx)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.cachedToken.Token != "" && !s.cachedToken.IsExpired() {
		return s.cachedToken, nil
	}
	if s.meta.InstallationID == "" {
		return gitsm.AccessToken{}, errors.New(
			fiber.StatusBadRequest,
			fmt.Errorf("github app installation id is required"),
		)
	}

	appJWT, err := s.signJWT(s.meta, time.Now())
	if err != nil {
		return gitsm.AccessToken{}, errors.New(
			fiber.StatusInternalServerError,
			fmt.Errorf("sign github jwt: %w", err),
		)
	}

	var out struct {
		Token     string `json:"token"`
		ExpiresAt string `json:"expires_at"`
	}
	url := fmt.Sprintf("/app/installations/%s/access_tokens", s.meta.InstallationID)
	req := s.http.R().
		SetHeader("Authorization", "Bearer "+appJWT).
		SetHeader("Accept", constant.GitHubAcceptHeader).
		SetHeader("X-GitHub-Api-Version", constant.GitHubAPIVersion)
	if ierr := doJSON(ctx, req, http.MethodPost, url, &out); ierr != nil {
		return gitsm.AccessToken{}, ierr
	}

	token := gitsm.AccessToken{Token: out.Token}
	if expiresAt, perr := time.Parse(time.RFC3339, out.ExpiresAt); perr == nil {
		token.ExpiresAt = null.TimeFrom(expiresAt.Add(-1 * time.Minute))
	}
	s.cachedToken = token
	return token, nil
}

func (s *GithubGitService) ListRepos(ctx context.Context) ([]*gitsm.Repository, errors.IError) {
	token, ierr := s.GetAccessToken(ctx)
	if ierr != nil {
		return nil, ierr
	}
	if s.meta.AuthMode == constant.ProviderAuthModeGithubApp {
		return s.listInstallationRepos(ctx, token)
	}
	return s.listOAuthRepos(ctx, token)
}

func (s *GithubGitService) listOAuthRepos(
	ctx context.Context,
	token gitsm.AccessToken,
) ([]*gitsm.Repository, errors.IError) {
	repos := make([]*gitsm.Repository, 0)
	for page := 1; page <= constant.GitListReposPageCap; page++ {
		var out []githubRepository
		url := fmt.Sprintf(
			"/user/repos?per_page=%d&page=%d&affiliation=owner,collaborator,organization_member&sort=full_name",
			constant.GitListReposPageSize,
			page,
		)
		if ierr := doJSON(ctx, s.authedReq(token), http.MethodGet, url, &out); ierr != nil {
			return nil, ierr
		}
		for i := range out {
			repos = append(repos, out[i].toRepoModel())
		}
		if len(out) < constant.GitListReposPageSize {
			break
		}
	}
	return repos, nil
}

func (s *GithubGitService) listInstallationRepos(
	ctx context.Context,
	token gitsm.AccessToken,
) ([]*gitsm.Repository, errors.IError) {
	repos := make([]*gitsm.Repository, 0)
	for page := 1; page <= constant.GitListReposPageCap; page++ {
		var out struct {
			Repositories []githubRepository `json:"repositories"`
		}
		url := fmt.Sprintf(
			"/installation/repositories?per_page=%d&page=%d",
			constant.GitListReposPageSize, page,
		)
		if ierr := doJSON(ctx, s.authedReq(token), http.MethodGet, url, &out); ierr != nil {
			return nil, ierr
		}
		for i := range out.Repositories {
			repos = append(repos, out.Repositories[i].toRepoModel())
		}
		if len(out.Repositories) < constant.GitListReposPageSize {
			break
		}
	}
	return repos, nil
}

func (s *GithubGitService) GetPullRequest(
	ctx context.Context,
	ref gitsm.PullRequestRef,
) (*gitsm.PullRequest, errors.IError) {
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

func (s *GithubGitService) GetChangedFiles(
	ctx context.Context,
	ref gitsm.PullRequestRef,
) ([]*gitsm.ChangedFile, errors.IError) {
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

	files := make([]*gitsm.ChangedFile, 0, len(out))
	for i := range out {
		files = append(files, out[i].toModel())
	}
	return files, nil
}

func (s *GithubGitService) GetFileContent(
	ctx context.Context,
	ref gitsm.FileContentRef,
) (*gitsm.FileContent, errors.IError) {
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
		return nil, errors.New(fiber.StatusBadGateway, derr)
	}
	return &gitsm.FileContent{
		Path:    ref.Path,
		Ref:     ref.Ref,
		Content: decoded,
		SHA:     null.StringFrom(out.SHA),
	}, nil
}

func (s *GithubGitService) VerifyWebhook(
	_ context.Context,
	req gitsm.WebhookRequest,
) errors.IError {
	signature := strings.TrimPrefix(
		req.Headers["x-hub-signature-256"],
		constant.GitHubSignaturePrefix,
	)

	if !verifyHMACSHA256(s.meta.WebhookSecret, signature, req.Body) {
		return errors.New(fiber.StatusUnauthorized, fmt.Errorf("invalid github webhook signature"))
	}
	return nil
}

func (s *GithubGitService) ParseWebhook(
	_ context.Context,
	req gitsm.WebhookRequest,
) (*gitsm.WebhookEvent, errors.IError) {
	if req.Headers["x-github-event"] != "pull_request" {
		return &gitsm.WebhookEvent{
			Type:     constant.GitWebhookEventUnsupported,
			Provider: constant.ProviderTypeGitHub,
		}, nil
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
		return nil, errors.New(fiber.StatusBadRequest, fmt.Errorf("parse github webhook: %w", err))
	}

	eventType := mapGithubAction(payload.Action)
	number := payload.Number
	if number == 0 {
		number = payload.PullRequest.Number
	}
	return &gitsm.WebhookEvent{
		Type:     eventType,
		Provider: constant.ProviderTypeGitHub,
		Ref: gitsm.PullRequestRef{
			Owner:  payload.Repository.Owner.Login,
			Repo:   payload.Repository.Name,
			Number: number,
		},
	}, nil
}

func (s *GithubGitService) authedReq(token gitsm.AccessToken) *client.Request {
	return s.http.R().
		SetHeader("Authorization", "Bearer "+token.Token).
		SetHeader("Accept", constant.GitHubAcceptHeader).
		SetHeader("X-GitHub-Api-Version", constant.GitHubAPIVersion)
}

func (s *GithubGitService) resolveRepo(ref gitsm.PullRequestRef) (owner, repo string) {
	return ref.Owner, ref.Repo
}

func (s *GithubGitService) PostInlineComment(
	ctx context.Context,
	req gitsm.InlineCommentRequest,
) (gitsm.PostedComment, errors.IError) {
	token, ierr := s.GetAccessToken(ctx)
	if ierr != nil {
		return gitsm.PostedComment{}, ierr
	}
	owner, repo := s.resolveRepo(req.Ref)

	body := map[string]interface{}{
		"body":      req.Body,
		"commit_id": req.HeadSHA,
		"path":      req.FilePath,
		"line":      req.Line,
		"side":      "RIGHT",
	}
	var out struct {
		ID      int64  `json:"id"`
		HTMLURL string `json:"html_url"`
	}
	url := fmt.Sprintf("/repos/%s/%s/pulls/%d/comments", owner, repo, req.Ref.Number)
	r := s.authedReq(token).SetJSON(body)
	if ierr := doJSON(ctx, r, http.MethodPost, url, &out); ierr != nil {
		return gitsm.PostedComment{}, ierr
	}
	return gitsm.PostedComment{
		ProviderCommentID: fmt.Sprint(out.ID),
		URL:               null.StringFrom(out.HTMLURL),
	}, nil
}

func (s *GithubGitService) PostSummaryComment(
	ctx context.Context,
	req gitsm.SummaryCommentRequest,
) (gitsm.PostedComment, errors.IError) {
	token, ierr := s.GetAccessToken(ctx)
	if ierr != nil {
		return gitsm.PostedComment{}, ierr
	}
	owner, repo := s.resolveRepo(req.Ref)

	body := map[string]interface{}{
		"body": req.Body,
	}
	var out struct {
		ID      int64  `json:"id"`
		HTMLURL string `json:"html_url"`
	}
	url := fmt.Sprintf("/repos/%s/%s/issues/%d/comments", owner, repo, req.Ref.Number)
	r := s.authedReq(token).SetJSON(body)
	if ierr := doJSON(ctx, r, http.MethodPost, url, &out); ierr != nil {
		return gitsm.PostedComment{}, ierr
	}
	return gitsm.PostedComment{
		ProviderCommentID: fmt.Sprint(out.ID),
		URL:               null.StringFrom(out.HTMLURL),
	}, nil
}

func (s *GithubGitService) UpdateComment(
	ctx context.Context,
	ref gitsm.CommentRef,
	body string,
) errors.IError {
	token, ierr := s.GetAccessToken(ctx)
	if ierr != nil {
		return ierr
	}
	owner, repo := s.resolveRepo(ref.Ref)

	payload := map[string]interface{}{
		"body": body,
	}
	url := fmt.Sprintf("/repos/%s/%s/issues/comments/%s", owner, repo, ref.ProviderCommentID)
	r := s.authedReq(token).SetJSON(payload)
	return doJSON(ctx, r, "PATCH", url, nil)
}

func (s *GithubGitService) ResolveComment(_ context.Context, _ gitsm.CommentRef) errors.IError {
	return nil
}

func (s *GithubGitService) CreateCheck(
	ctx context.Context,
	req gitsm.CreateCheckRequest,
) (gitsm.CheckRef, errors.IError) {
	token, ierr := s.GetAccessToken(ctx)
	if ierr != nil {
		return gitsm.CheckRef{}, ierr
	}
	owner, repo := s.resolveRepo(req.Ref)

	body := map[string]interface{}{
		"name":     req.Name,
		"head_sha": req.HeadSHA,
		"status":   string(req.Status),
	}
	var out struct {
		ID int64 `json:"id"`
	}
	url := fmt.Sprintf("/repos/%s/%s/check-runs", owner, repo)
	r := s.authedReq(token).SetJSON(body)
	if ierr := doJSON(ctx, r, http.MethodPost, url, &out); ierr != nil {
		return gitsm.CheckRef{}, ierr
	}
	return gitsm.CheckRef{
		Ref:        req.Ref,
		ExternalID: fmt.Sprint(out.ID),
	}, nil
}

func (s *GithubGitService) UpdateCheck(
	ctx context.Context,
	ref gitsm.CheckRef,
	req gitsm.UpdateCheckRequest,
) errors.IError {
	token, ierr := s.GetAccessToken(ctx)
	if ierr != nil {
		return ierr
	}
	owner, repo := s.resolveRepo(ref.Ref)

	body := map[string]interface{}{
		"status": string(req.Status),
	}
	if req.Conclusion.Valid && req.Conclusion.String != "" {
		body["conclusion"] = req.Conclusion.String
	}
	if req.Title.Valid || req.Summary.Valid {
		output := map[string]interface{}{}
		if req.Title.Valid {
			output["title"] = req.Title.String
		}
		if req.Summary.Valid {
			output["summary"] = req.Summary.String
		}
		body["output"] = output
	}

	url := fmt.Sprintf("/repos/%s/%s/check-runs/%s", owner, repo, ref.ExternalID)
	r := s.authedReq(token).SetJSON(body)
	return doJSON(ctx, r, "PATCH", url, nil)
}

func (s *GithubGitService) UpdatePullRequestDescription(
	ctx context.Context,
	ref gitsm.PullRequestRef,
	description string,
) errors.IError {
	token, ierr := s.GetAccessToken(ctx)
	if ierr != nil {
		return ierr
	}
	owner, repo := s.resolveRepo(ref)

	body := map[string]interface{}{"body": description}
	url := fmt.Sprintf("/repos/%s/%s/pulls/%d", owner, repo, ref.Number)
	r := s.authedReq(token).SetJSON(body)
	return doJSON(ctx, r, "PATCH", url, nil)
}

func signGithubJWT(meta providerrpm.ProviderGithubMetadata, now time.Time) (string, error) {
	key, err := jwt.ParseRSAPrivateKeyFromPEM([]byte(meta.PrivateKey))
	if err != nil {
		return "", fmt.Errorf("parse rsa private key: %w", err)
	}
	claims := jwt.StandardClaims{
		Issuer:    meta.AppID,
		IssuedAt:  now.Add(-30 * time.Second).Unix(),
		ExpiresAt: now.Add(constant.GitHubJWTExpiry).Unix(),
	}
	return jwt.NewWithClaims(jwt.SigningMethodRS256, claims).SignedString(key)
}

func mapGithubAction(action string) constant.GitWebhookEventType {
	switch action {
	case "opened", "reopened":
		return constant.GitWebhookEventPullRequestOpened
	case "synchronize":
		return constant.GitWebhookEventPullRequestUpdated
	default:
		return constant.GitWebhookEventUnsupported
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

func (p githubPullRequest) toModel() *gitsm.PullRequest {
	state := constant.GitPullRequestStateOpen
	switch {
	case p.Merged:
		state = constant.GitPullRequestStateMerged
	case p.State == "closed":
		state = constant.GitPullRequestStateClosed
	}
	return &gitsm.PullRequest{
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

func (f githubChangedFile) toModel() *gitsm.ChangedFile {
	cf := &gitsm.ChangedFile{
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

func mapGithubChangeType(status string) constant.GitFileChangeType {
	switch status {
	case "added":
		return constant.GitFileChangeAdded
	case "removed":
		return constant.GitFileChangeRemoved
	case "renamed":
		return constant.GitFileChangeRenamed
	default:
		return constant.GitFileChangeModified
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

func (r githubRepository) toRepoModel() *gitsm.Repository {
	return &gitsm.Repository{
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
