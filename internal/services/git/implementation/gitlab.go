package implementation

import (
	"context"
	"crypto/subtle"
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
	gitsvc "github.com/miqdadyyy/reviewly/internal/services/git"
	gitsm "github.com/miqdadyyy/reviewly/internal/services/git/models"
	"gopkg.in/guregu/null.v4"
)

type GitlabGitService struct {
	meta      providerrpm.ProviderGitlabMetadata
	http      *client.Client
	oauth     *oauthClient
	oauthAuth *oauthAuthenticator
}

func NewGitlabGitService(
	meta providerrpm.ProviderGitlabMetadata,
	persist gitsvc.TokenPersister,
) gitsvc.IGitService {
	baseURL := meta.BaseURL
	if baseURL == "" {
		baseURL = constant.GitLabDefaultBaseURL
	}
	baseURL = strings.TrimSuffix(baseURL, "/")
	oauthCli := newOAuthClient(meta.OAuthApp, gitlabOAuthEndpoint(baseURL))
	return &GitlabGitService{
		meta:      meta,
		http:      newHTTPClient(baseURL + constant.GitLabAPIPrefix),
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

func (s *GitlabGitService) AuthorizeURL(state string) (string, errors.IError) {
	return s.oauth.authorizeURL(state)
}

func (s *GitlabGitService) ExchangeCode(
	ctx context.Context,
	code string,
) (providerrpm.OAuthTokens, errors.IError) {
	return s.oauth.exchange(ctx, code)
}

func (s *GitlabGitService) GetAccessToken(ctx context.Context) (gitsm.AccessToken, errors.IError) {
	if s.meta.AuthMode == constant.ProviderAuthModeOAuth {
		return s.oauthAuth.accessToken(ctx)
	}
	return gitsm.AccessToken{Token: s.meta.Token}, nil
}

func (s *GitlabGitService) GetPullRequest(
	ctx context.Context,
	ref gitsm.PullRequestRef,
) (*gitsm.PullRequest, errors.IError) {
	token, ierr := s.GetAccessToken(ctx)
	if ierr != nil {
		return nil, ierr
	}

	var out gitlabMergeRequest
	endpoint := fmt.Sprintf(
		"/projects/%s/merge_requests/%d",
		url.PathEscape(ref.ProjectID),
		ref.Number,
	)
	if ierr := doJSON(
		ctx,
		s.authedReqWithToken(token.Token),
		http.MethodGet,
		endpoint,
		&out,
	); ierr != nil {
		return nil, ierr
	}
	return out.toModel(), nil
}

func (s *GitlabGitService) GetChangedFiles(
	ctx context.Context,
	ref gitsm.PullRequestRef,
) ([]*gitsm.ChangedFile, errors.IError) {
	token, ierr := s.GetAccessToken(ctx)
	if ierr != nil {
		return nil, ierr
	}

	var out struct {
		Changes []gitlabChange `json:"changes"`
	}
	endpoint := fmt.Sprintf(
		"/projects/%s/merge_requests/%d/changes",
		url.PathEscape(ref.ProjectID),
		ref.Number,
	)
	if ierr := doJSON(
		ctx,
		s.authedReqWithToken(token.Token),
		http.MethodGet,
		endpoint,
		&out,
	); ierr != nil {
		return nil, ierr
	}

	files := make([]*gitsm.ChangedFile, 0, len(out.Changes))
	for i := range out.Changes {
		files = append(files, out.Changes[i].toModel())
	}
	return files, nil
}

func (s *GitlabGitService) GetFileContent(
	ctx context.Context,
	ref gitsm.FileContentRef,
) (*gitsm.FileContent, errors.IError) {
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
	return &gitsm.FileContent{
		Path:    ref.Path,
		Ref:     ref.Ref,
		Content: body,
	}, nil
}

func (s *GitlabGitService) ListRepos(ctx context.Context) ([]*gitsm.Repository, errors.IError) {
	token, ierr := s.GetAccessToken(ctx)
	if ierr != nil {
		return nil, ierr
	}

	repos := make([]*gitsm.Repository, 0)
	for page := 1; page <= constant.GitListReposPageCap; page++ {
		var out []gitlabProject
		endpoint := fmt.Sprintf(
			"/projects?membership=true&per_page=%d&page=%d&order_by=path&sort=asc",
			constant.GitListReposPageSize, page,
		)
		if ierr := doJSON(
			ctx,
			s.authedReqWithToken(token.Token),
			http.MethodGet,
			endpoint,
			&out,
		); ierr != nil {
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

func (s *GitlabGitService) VerifyWebhook(
	_ context.Context,
	req gitsm.WebhookRequest,
) errors.IError {
	if !s.meta.WebhookSecret.Valid || s.meta.WebhookSecret.String == "" {
		return errors.New(
			fiber.StatusUnauthorized,
			fmt.Errorf("gitlab webhook secret is not configured"),
		)
	}
	received := req.Headers["x-gitlab-token"]
	if subtle.ConstantTimeCompare([]byte(received), []byte(s.meta.WebhookSecret.String)) != 1 {
		return errors.New(fiber.StatusUnauthorized, fmt.Errorf("invalid gitlab webhook token"))
	}
	return nil
}

func (s *GitlabGitService) ParseWebhook(
	_ context.Context,
	req gitsm.WebhookRequest,
) (*gitsm.WebhookEvent, errors.IError) {
	if req.Headers["x-gitlab-event"] != "Merge Request Hook" {
		return &gitsm.WebhookEvent{
			Type:     constant.GitWebhookEventUnsupported,
			Provider: constant.ProviderTypeGitLab,
		}, nil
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

	return &gitsm.WebhookEvent{
		Type:     mapGitlabAction(payload.ObjectAttributes.Action),
		Provider: constant.ProviderTypeGitLab,
		Ref: gitsm.PullRequestRef{
			ProjectID: fmt.Sprintf("%d", payload.Project.ID),
			Number:    payload.ObjectAttributes.IID,
		},
	}, nil
}

func (s *GitlabGitService) PostInlineComment(
	ctx context.Context,
	req gitsm.InlineCommentRequest,
) (gitsm.PostedComment, errors.IError) {
	token, ierr := s.GetAccessToken(ctx)
	if ierr != nil {
		return gitsm.PostedComment{}, ierr
	}

	body := map[string]interface{}{
		"body": req.Body,
		"position": map[string]interface{}{
			"position_type": "text",
			"base_sha":      req.HeadSHA,
			"start_sha":     req.HeadSHA,
			"head_sha":      req.HeadSHA,
			"new_path":      req.FilePath,
			"old_path":      req.FilePath,
			"new_line":      req.Line,
		},
	}
	var out struct {
		ID    string `json:"id"`
		Notes []struct {
			ID int64 `json:"id"`
		} `json:"notes"`
	}
	endpoint := fmt.Sprintf(
		"/projects/%s/merge_requests/%d/discussions",
		url.PathEscape(req.Ref.ProjectID),
		req.Ref.Number,
	)
	r := s.authedReqWithToken(token.Token).SetJSON(body)
	if ierr := doJSON(ctx, r, http.MethodPost, endpoint, &out); ierr != nil {
		return gitsm.PostedComment{}, ierr
	}

	commentID := ""
	if len(out.Notes) == 0 {
		return gitsm.PostedComment{}, errors.New(
			fiber.StatusBadGateway,
			fmt.Errorf("gitlab discussion created but returned no notes"),
		)
	}
	commentID = fmt.Sprint(out.Notes[0].ID)
	return gitsm.PostedComment{
		ProviderCommentID: commentID,
		ProviderThreadID:  null.StringFrom(out.ID),
	}, nil
}

func (s *GitlabGitService) PostSummaryComment(
	ctx context.Context,
	req gitsm.SummaryCommentRequest,
) (gitsm.PostedComment, errors.IError) {
	token, ierr := s.GetAccessToken(ctx)
	if ierr != nil {
		return gitsm.PostedComment{}, ierr
	}

	body := map[string]interface{}{
		"body": req.Body,
	}
	var out struct {
		ID int64 `json:"id"`
	}
	endpoint := fmt.Sprintf(
		"/projects/%s/merge_requests/%d/notes",
		url.PathEscape(req.Ref.ProjectID),
		req.Ref.Number,
	)
	r := s.authedReqWithToken(token.Token).SetJSON(body)
	if ierr := doJSON(ctx, r, http.MethodPost, endpoint, &out); ierr != nil {
		return gitsm.PostedComment{}, ierr
	}
	return gitsm.PostedComment{
		ProviderCommentID: fmt.Sprint(out.ID),
	}, nil
}

func (s *GitlabGitService) UpdateComment(
	ctx context.Context,
	ref gitsm.CommentRef,
	body string,
) errors.IError {
	token, ierr := s.GetAccessToken(ctx)
	if ierr != nil {
		return ierr
	}

	payload := map[string]interface{}{
		"body": body,
	}
	endpoint := fmt.Sprintf(
		"/projects/%s/merge_requests/%d/notes/%s",
		url.PathEscape(ref.Ref.ProjectID),
		ref.Ref.Number,
		ref.ProviderCommentID,
	)
	r := s.authedReqWithToken(token.Token).SetJSON(payload)
	return doJSON(ctx, r, http.MethodPut, endpoint, nil)
}

func (s *GitlabGitService) ResolveComment(ctx context.Context, ref gitsm.CommentRef) errors.IError {
	if !ref.ProviderThreadID.Valid || ref.ProviderThreadID.String == "" {
		return errors.New(
			fiber.StatusBadRequest,
			fmt.Errorf("resolve gitlab comment: provider_thread_id is required"),
		)
	}

	token, ierr := s.GetAccessToken(ctx)
	if ierr != nil {
		return ierr
	}

	payload := map[string]interface{}{
		"resolved": true,
	}
	endpoint := fmt.Sprintf(
		"/projects/%s/merge_requests/%d/discussions/%s",
		url.PathEscape(ref.Ref.ProjectID),
		ref.Ref.Number,
		ref.ProviderThreadID.String,
	)
	r := s.authedReqWithToken(token.Token).SetJSON(payload)
	return doJSON(ctx, r, http.MethodPut, endpoint, nil)
}

func (s *GitlabGitService) CreateCheck(
	ctx context.Context,
	req gitsm.CreateCheckRequest,
) (gitsm.CheckRef, errors.IError) {
	token, ierr := s.GetAccessToken(ctx)
	if ierr != nil {
		return gitsm.CheckRef{}, ierr
	}

	name := firstNonEmpty(req.Name, constant.PRReviewCheckName)
	body := map[string]interface{}{
		"state": mapGitlabCheckStatus(req.Status, ""),
		"name":  name,
	}
	endpoint := fmt.Sprintf(
		"/projects/%s/statuses/%s",
		url.PathEscape(req.Ref.ProjectID),
		req.HeadSHA,
	)
	r := s.authedReqWithToken(token.Token).SetJSON(body)
	if ierr := doJSON(ctx, r, http.MethodPost, endpoint, nil); ierr != nil {
		return gitsm.CheckRef{}, ierr
	}
	return gitsm.CheckRef{
		Ref:        req.Ref,
		ExternalID: encodeGitlabCheckID(req.HeadSHA, name),
	}, nil
}

func (s *GitlabGitService) UpdateCheck(
	ctx context.Context,
	ref gitsm.CheckRef,
	req gitsm.UpdateCheckRequest,
) errors.IError {
	token, ierr := s.GetAccessToken(ctx)
	if ierr != nil {
		return ierr
	}

	sha, name := decodeGitlabCheckID(ref.ExternalID)
	state := mapGitlabCheckStatus(req.Status, req.Conclusion.String)
	body := map[string]interface{}{
		"state": state,
		"name":  name,
	}
	if req.Title.Valid || req.Summary.Valid {
		body["description"] = firstNonEmpty(req.Title.String, req.Summary.String)
	}

	endpoint := fmt.Sprintf("/projects/%s/statuses/%s", url.PathEscape(ref.Ref.ProjectID), sha)
	r := s.authedReqWithToken(token.Token).SetJSON(body)
	return doJSON(ctx, r, http.MethodPost, endpoint, nil)
}

func (s *GitlabGitService) UpdatePullRequestDescription(
	ctx context.Context,
	ref gitsm.PullRequestRef,
	description string,
) errors.IError {
	token, ierr := s.GetAccessToken(ctx)
	if ierr != nil {
		return ierr
	}

	body := map[string]interface{}{"description": description}
	endpoint := fmt.Sprintf(
		"/projects/%s/merge_requests/%d",
		url.PathEscape(ref.ProjectID),
		ref.Number,
	)
	r := s.authedReqWithToken(token.Token).SetJSON(body)
	return doJSON(ctx, r, http.MethodPut, endpoint, nil)
}

func encodeGitlabCheckID(sha, name string) string {
	return sha + "|" + name
}

func decodeGitlabCheckID(externalID string) (sha, name string) {
	idx := strings.IndexByte(externalID, '|')
	if idx < 0 {
		return externalID, constant.PRReviewCheckName
	}
	return externalID[:idx], externalID[idx+1:]
}

func mapGitlabCheckStatus(status constant.GitCheckStatus, conclusion string) string {
	switch status {
	case constant.GitCheckStatusQueued:
		return "pending"
	case constant.GitCheckStatusInProgress:
		return "running"
	case constant.GitCheckStatusCompleted:
		switch conclusion {
		case string(constant.GitCheckConclusionSuccess):
			return "success"
		case string(constant.GitCheckConclusionFailure):
			return "failed"
		case string(constant.GitCheckConclusionCancelled):
			return "canceled"
		default:
			return "failed"
		}
	default:
		return "pending"
	}
}

func (s *GitlabGitService) authedReqWithToken(token string) *client.Request {
	if s.meta.AuthMode == constant.ProviderAuthModeOAuth {
		return s.http.R().SetHeader("Authorization", "Bearer "+token)
	}
	return s.http.R().SetHeader("PRIVATE-TOKEN", token)
}

func mapGitlabAction(action string) constant.GitWebhookEventType {
	switch action {
	case "open", "reopen":
		return constant.GitWebhookEventPullRequestOpened
	case "update":
		return constant.GitWebhookEventPullRequestUpdated
	default:
		return constant.GitWebhookEventUnsupported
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

func (m gitlabMergeRequest) toModel() *gitsm.PullRequest {
	state := constant.GitPullRequestStateOpen
	switch m.State {
	case "merged":
		state = constant.GitPullRequestStateMerged
	case "closed", "locked":
		state = constant.GitPullRequestStateClosed
	}

	headSHA := m.DiffRefs.HeadSHA
	if headSHA == "" {
		headSHA = m.SHA
	}
	return &gitsm.PullRequest{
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

func (c gitlabChange) toModel() *gitsm.ChangedFile {
	cf := &gitsm.ChangedFile{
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

func mapGitlabChangeType(c gitlabChange) constant.GitFileChangeType {
	switch {
	case c.NewFile:
		return constant.GitFileChangeAdded
	case c.DeletedFile:
		return constant.GitFileChangeRemoved
	case c.RenamedFile:
		return constant.GitFileChangeRenamed
	default:
		return constant.GitFileChangeModified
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

func (p gitlabProject) toRepoModel() *gitsm.Repository {
	return &gitsm.Repository{
		ExternalID:    fmt.Sprint(p.ID),
		Name:          p.Name,
		FullName:      p.PathWithNamespace,
		Owner:         p.Namespace.Path,
		DefaultBranch: p.DefaultBranch,
		Private:       p.Visibility != "public",
		HTMLURL:       p.WebURL,
	}
}
