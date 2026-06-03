package implementation

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/client"
	"golang.org/x/oauth2"

	"github.com/miqdadyyy/reviewly/internal/constant"
	"github.com/miqdadyyy/reviewly/internal/pkg/errors"
	providerrpm "github.com/miqdadyyy/reviewly/internal/repository/provider/models"
	vcs "github.com/miqdadyyy/reviewly/internal/services/vcs"
	vcssm "github.com/miqdadyyy/reviewly/internal/services/vcs/models"
	"gopkg.in/guregu/null.v4"
)

type GitlabVCSService struct {
	meta      providerrpm.ProviderGitlabMetadata
	http      *client.Client
	oauth     *oauthClient
	oauthAuth *oauthAuthenticator
}

func NewGitlabVCSService(
	meta providerrpm.ProviderGitlabMetadata,
	persist vcs.TokenPersister,
) vcs.IVCSService {
	baseURL := meta.BaseURL
	if baseURL == "" {
		baseURL = constant.VCSGitLabDefaultBaseURL
	}
	baseURL = strings.TrimSuffix(baseURL, "/")
	oauthCli := newOAuthClient(meta.OAuthApp, gitlabOAuthEndpoint(baseURL))
	return &GitlabVCSService{
		meta:      meta,
		http:      newHTTPClient(baseURL + constant.VCSGitLabAPIPrefix),
		oauth:     oauthCli,
		oauthAuth: &oauthAuthenticator{tokens: meta.OAuth, client: oauthCli, persist: persist},
	}
}

func gitlabOAuthEndpoint(baseURL string) oauth2.Endpoint {
	return oauth2.Endpoint{
		AuthURL:  baseURL + "/oauth/authorize",
		TokenURL: baseURL + "/oauth/token",
	}
}

func (s *GitlabVCSService) AuthorizeURL(state string) (string, errors.IError) {
	return s.oauth.authorizeURL(state)
}

func (s *GitlabVCSService) ExchangeCode(ctx context.Context, code string) (providerrpm.OAuthTokens, errors.IError) {
	return s.oauth.exchange(ctx, code)
}

func (s *GitlabVCSService) GetAccessToken(ctx context.Context) (vcssm.AccessToken, errors.IError) {
	if s.meta.AuthMode == constant.ProviderAuthModeOAuth {
		return s.oauthAuth.accessToken(ctx)
	}
	return vcssm.AccessToken{Token: s.meta.Token}, nil
}

func (s *GitlabVCSService) GetPullRequest(
	ctx context.Context,
	ref vcssm.PullRequestRef,
) (*vcssm.PullRequest, errors.IError) {
	token, ierr := s.GetAccessToken(ctx)
	if ierr != nil {
		return nil, ierr
	}

	var out gitlabMergeRequest
	endpoint := fmt.Sprintf("/projects/%s/merge_requests/%d", url.PathEscape(ref.ProjectID), ref.Number)
	if ierr := doJSON(ctx, s.authedReqWithToken(token.Token), http.MethodGet, endpoint, &out); ierr != nil {
		return nil, ierr
	}
	return out.toModel(), nil
}

func (s *GitlabVCSService) GetChangedFiles(
	ctx context.Context,
	ref vcssm.PullRequestRef,
) ([]*vcssm.ChangedFile, errors.IError) {
	token, ierr := s.GetAccessToken(ctx)
	if ierr != nil {
		return nil, ierr
	}

	var out struct {
		Changes []gitlabChange `json:"changes"`
	}
	endpoint := fmt.Sprintf("/projects/%s/merge_requests/%d/changes", url.PathEscape(ref.ProjectID), ref.Number)
	if ierr := doJSON(ctx, s.authedReqWithToken(token.Token), http.MethodGet, endpoint, &out); ierr != nil {
		return nil, ierr
	}

	files := make([]*vcssm.ChangedFile, 0, len(out.Changes))
	for i := range out.Changes {
		files = append(files, out.Changes[i].toModel())
	}
	return files, nil
}

func (s *GitlabVCSService) GetFileContent(
	ctx context.Context,
	ref vcssm.FileContentRef,
) (*vcssm.FileContent, errors.IError) {
	token, ierr := s.GetAccessToken(ctx)
	if ierr != nil {
		return nil, ierr
	}

	endpoint := fmt.Sprintf(
		"/projects/%s/repository/files/%s/raw?ref=%s",
		url.PathEscape(ref.ProjectID),
		url.PathEscape(ref.Path),
		url.QueryEscape(ref.Ref),
	)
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

func (s *GitlabVCSService) ListRepos(ctx context.Context) ([]*vcssm.Repository, errors.IError) {
	token, ierr := s.GetAccessToken(ctx)
	if ierr != nil {
		return nil, ierr
	}

	repos := make([]*vcssm.Repository, 0)
	for page := 1; page <= constant.VCSListReposPageCap; page++ {
		var out []gitlabProject
		endpoint := fmt.Sprintf(
			"/projects?membership=true&per_page=%d&page=%d&order_by=path&sort=asc",
			constant.VCSListReposPageSize, page,
		)
		if ierr := doJSON(ctx, s.authedReqWithToken(token.Token), http.MethodGet, endpoint, &out); ierr != nil {
			return nil, ierr
		}
		for i := range out {
			repos = append(repos, out[i].toRepoModel())
		}
		if len(out) < constant.VCSListReposPageSize {
			break
		}
	}
	return repos, nil
}

func (s *GitlabVCSService) VerifyWebhook(_ context.Context, req vcssm.WebhookRequest) errors.IError {
	if !s.meta.WebhookSecret.Valid {
		return nil
	}
	if header(req.Headers, "x-gitlab-token") != s.meta.WebhookSecret.String {
		return errors.New(fiber.StatusUnauthorized, fmt.Errorf("invalid gitlab webhook token"))
	}
	return nil
}

func (s *GitlabVCSService) ParseWebhook(
	_ context.Context,
	req vcssm.WebhookRequest,
) (*vcssm.WebhookEvent, errors.IError) {
	if header(req.Headers, "x-gitlab-event") != "Merge Request Hook" {
		return &vcssm.WebhookEvent{Type: constant.WebhookEventUnsupported, Provider: constant.ProviderTypeGitLab}, nil
	}

	var payload struct {
		ObjectAttributes struct {
			IID    int64  `json:"iid"`
			Action string `json:"action"`
		} `json:"object_attributes"`
		Project struct {
			ID int64 `json:"id"`
		} `json:"project"`
	}
	if err := json.Unmarshal(req.Body, &payload); err != nil {
		return nil, errors.New(fiber.StatusBadRequest, fmt.Errorf("parse gitlab webhook: %w", err))
	}

	return &vcssm.WebhookEvent{
		Type:     mapGitlabAction(payload.ObjectAttributes.Action),
		Provider: constant.ProviderTypeGitLab,
		Ref: vcssm.PullRequestRef{
			ProjectID: fmt.Sprintf("%d", payload.Project.ID),
			Number:    payload.ObjectAttributes.IID,
		},
	}, nil
}

func (s *GitlabVCSService) authedReqWithToken(token string) *client.Request {
	if s.meta.AuthMode == constant.ProviderAuthModeOAuth {
		return s.http.R().SetHeader("Authorization", "Bearer "+token)
	}
	return s.http.R().SetHeader("PRIVATE-TOKEN", token)
}

func mapGitlabAction(action string) constant.WebhookEventType {
	switch action {
	case "open", "reopen":
		return constant.WebhookEventPullRequestOpened
	case "update":
		return constant.WebhookEventPullRequestUpdated
	default:
		return constant.WebhookEventUnsupported
	}
}

type gitlabMergeRequest struct {
	IID          int64     `json:"iid"`
	Title        string    `json:"title"`
	Description  string    `json:"description"`
	State        string    `json:"state"`
	WebURL       string    `json:"web_url"`
	SourceBranch string    `json:"source_branch"`
	TargetBranch string    `json:"target_branch"`
	SHA          string    `json:"sha"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	Author       struct {
		Username string `json:"username"`
	} `json:"author"`
	DiffRefs struct {
		BaseSHA string `json:"base_sha"`
		HeadSHA string `json:"head_sha"`
	} `json:"diff_refs"`
}

func (m gitlabMergeRequest) toModel() *vcssm.PullRequest {
	state := constant.PullRequestStateOpen
	switch m.State {
	case "merged":
		state = constant.PullRequestStateMerged
	case "closed", "locked":
		state = constant.PullRequestStateClosed
	}

	headSHA := m.DiffRefs.HeadSHA
	if headSHA == "" {
		headSHA = m.SHA
	}
	return &vcssm.PullRequest{
		Number:       m.IID,
		Title:        m.Title,
		Description:  m.Description,
		State:        state,
		Author:       m.Author.Username,
		URL:          m.WebURL,
		SourceBranch: m.SourceBranch,
		TargetBranch: m.TargetBranch,
		HeadSHA:      headSHA,
		BaseSHA:      m.DiffRefs.BaseSHA,
		CreatedAt:    null.TimeFrom(m.CreatedAt),
		UpdatedAt:    null.TimeFrom(m.UpdatedAt),
	}
}

type gitlabChange struct {
	OldPath     string `json:"old_path"`
	NewPath     string `json:"new_path"`
	NewFile     bool   `json:"new_file"`
	RenamedFile bool   `json:"renamed_file"`
	DeletedFile bool   `json:"deleted_file"`
	Diff        string `json:"diff"`
}

func (c gitlabChange) toModel() *vcssm.ChangedFile {
	cf := &vcssm.ChangedFile{
		Path:       c.NewPath,
		ChangeType: mapGitlabChangeType(c),
	}
	if c.RenamedFile && c.OldPath != "" {
		cf.PreviousPath = null.StringFrom(c.OldPath)
	}
	if c.Diff != "" {
		cf.Patch = null.StringFrom(c.Diff)
	}
	return cf
}

func mapGitlabChangeType(c gitlabChange) constant.FileChangeType {
	switch {
	case c.NewFile:
		return constant.FileChangeAdded
	case c.DeletedFile:
		return constant.FileChangeRemoved
	case c.RenamedFile:
		return constant.FileChangeRenamed
	default:
		return constant.FileChangeModified
	}
}

type gitlabProject struct {
	ID                int64  `json:"id"`
	Name              string `json:"name"`
	PathWithNamespace string `json:"path_with_namespace"`
	DefaultBranch     string `json:"default_branch"`
	Visibility        string `json:"visibility"`
	WebURL            string `json:"web_url"`
	Namespace         struct {
		Path string `json:"path"`
	} `json:"namespace"`
}

func (p gitlabProject) toRepoModel() *vcssm.Repository {
	return &vcssm.Repository{
		ExternalID:    fmt.Sprint(p.ID),
		Name:          p.Name,
		FullName:      p.PathWithNamespace,
		Owner:         p.Namespace.Path,
		DefaultBranch: p.DefaultBranch,
		Private:       p.Visibility != "public",
		HTMLURL:       p.WebURL,
	}
}
