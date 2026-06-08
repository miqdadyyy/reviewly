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
	gitsvc "github.com/miqdadyyy/reviewly/internal/services/git"
	gitsm "github.com/miqdadyyy/reviewly/internal/services/git/models"
	"gopkg.in/guregu/null.v4"
)

type BitbucketGitService struct {
	meta      providerrpm.ProviderBitbucketMetadata
	http      *client.Client
	oauth     *oauthClient
	oauthAuth *oauthAuthenticator
}

func NewBitbucketGitService(
	meta providerrpm.ProviderBitbucketMetadata,
	persist gitsvc.TokenPersister,
) gitsvc.IGitService {
	oauthCli := newOAuthClient(meta.OAuthApp, bitbucket.Endpoint)
	return &BitbucketGitService{
		meta:      meta,
		http:      newHTTPClient(constant.BitbucketAPIBaseURL),
		oauth:     oauthCli,
		oauthAuth: &oauthAuthenticator{tokens: meta.OAuth, client: oauthCli, persist: persist},
	}
}

func (s *BitbucketGitService) AuthorizeURL(state string) (string, errors.IError) {
	return s.oauth.authorizeURL(state)
}

func (s *BitbucketGitService) ExchangeCode(
	ctx context.Context,
	code string,
) (providerrpm.OAuthTokens, errors.IError) {
	return s.oauth.exchange(ctx, code)
}

func (s *BitbucketGitService) GetAccessToken(
	ctx context.Context,
) (gitsm.AccessToken, errors.IError) {
	if s.meta.AuthMode == constant.ProviderAuthModeOAuth {
		return s.oauthAuth.accessToken(ctx)
	}
	return gitsm.AccessToken{Token: s.meta.Token}, nil
}

func (s *BitbucketGitService) GetPullRequest(
	ctx context.Context,
	ref gitsm.PullRequestRef,
) (*gitsm.PullRequest, errors.IError) {
	token, ierr := s.GetAccessToken(ctx)
	if ierr != nil {
		return nil, ierr
	}
	workspace := firstNonEmpty(ref.Workspace, s.meta.Workspace)

	var out bitbucketPullRequest
	endpoint := fmt.Sprintf("/repositories/%s/%s/pullrequests/%d", workspace, ref.Repo, ref.Number)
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

func (s *BitbucketGitService) GetChangedFiles(
	ctx context.Context,
	ref gitsm.PullRequestRef,
) ([]*gitsm.ChangedFile, errors.IError) {
	token, ierr := s.GetAccessToken(ctx)
	if ierr != nil {
		return nil, ierr
	}
	workspace := firstNonEmpty(ref.Workspace, s.meta.Workspace)

	endpoint := fmt.Sprintf(
		"/repositories/%s/%s/pullrequests/%d/diff",
		workspace,
		ref.Repo,
		ref.Number,
	)
	body, ierr := doRaw(ctx, s.authedReqWithToken(token.Token), http.MethodGet, endpoint)
	if ierr != nil {
		return nil, ierr
	}
	return parseUnifiedDiff(string(body)), nil
}

func (s *BitbucketGitService) GetFileContent(
	ctx context.Context,
	ref gitsm.FileContentRef,
) (*gitsm.FileContent, errors.IError) {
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
	return &gitsm.FileContent{
		Path:    ref.Path,
		Ref:     ref.Ref,
		Content: body,
	}, nil
}

func (s *BitbucketGitService) ListRepos(ctx context.Context) ([]*gitsm.Repository, errors.IError) {
	token, ierr := s.GetAccessToken(ctx)
	if ierr != nil {
		return nil, ierr
	}
	workspace := firstNonEmpty(s.meta.Workspace)

	repos := make([]*gitsm.Repository, 0)
	endpoint := fmt.Sprintf("/repositories/%s?pagelen=%d", workspace, constant.GitListReposPageSize)
	for page := 0; page < constant.GitListReposPageCap && endpoint != ""; page++ {
		var out bitbucketRepoPage
		if ierr := doJSON(
			ctx,
			s.authedReqWithToken(token.Token),
			http.MethodGet,
			endpoint,
			&out,
		); ierr != nil {
			return nil, ierr
		}
		for i := range out.Values {
			repos = append(repos, out.Values[i].toRepoModel())
		}
		endpoint = out.Next
	}
	return repos, nil
}

func (s *BitbucketGitService) VerifyWebhook(
	_ context.Context,
	req gitsm.WebhookRequest,
) errors.IError {
	if !s.meta.WebhookSecret.Valid || s.meta.WebhookSecret.String == "" {
		return errors.New(
			fiber.StatusUnauthorized,
			fmt.Errorf("bitbucket webhook secret is not configured"),
		)
	}
	signature := strings.TrimPrefix(
		req.Headers["x-hub-signature"],
		constant.GitHubSignaturePrefix,
	)
	if !verifyHMACSHA256(s.meta.WebhookSecret.String, signature, req.Body) {
		return errors.New(
			fiber.StatusUnauthorized,
			fmt.Errorf("invalid bitbucket webhook signature"),
		)
	}
	return nil
}

func (s *BitbucketGitService) ParseWebhook(
	_ context.Context,
	req gitsm.WebhookRequest,
) (*gitsm.WebhookEvent, errors.IError) {
	eventKey := req.Headers["x-event-key"]
	eventType := mapBitbucketEvent(eventKey)
	if eventType == constant.GitWebhookEventUnsupported {
		return &gitsm.WebhookEvent{
			Type:     constant.GitWebhookEventUnsupported,
			Provider: constant.ProviderTypeBitbucket,
		}, nil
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
		return nil, errors.New(
			fiber.StatusBadRequest,
			fmt.Errorf("parse bitbucket webhook: %w", err),
		)
	}

	workspace, repo := splitFullName(payload.Repository.FullName)
	if workspace == "" {
		workspace = payload.Repository.Workspace.Slug
	}
	if repo == "" {
		repo = payload.Repository.Name
	}
	return &gitsm.WebhookEvent{
		Type:     eventType,
		Provider: constant.ProviderTypeBitbucket,
		Ref: gitsm.PullRequestRef{
			Workspace: workspace,
			Repo:      repo,
			Number:    payload.PullRequest.ID,
		},
	}, nil
}

func (s *BitbucketGitService) PostInlineComment(
	ctx context.Context,
	req gitsm.InlineCommentRequest,
) (gitsm.PostedComment, errors.IError) {
	token, ierr := s.GetAccessToken(ctx)
	if ierr != nil {
		return gitsm.PostedComment{}, ierr
	}
	workspace := firstNonEmpty(req.Ref.Workspace, s.meta.Workspace)

	body := map[string]interface{}{
		"content": map[string]interface{}{
			"raw": req.Body,
		},
		"inline": map[string]interface{}{
			"path": req.FilePath,
			"to":   req.Line,
		},
	}
	var out struct {
		ID int64 `json:"id"`
	}
	endpoint := fmt.Sprintf(
		"/repositories/%s/%s/pullrequests/%d/comments",
		workspace,
		req.Ref.Repo,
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

func (s *BitbucketGitService) PostSummaryComment(
	ctx context.Context,
	req gitsm.SummaryCommentRequest,
) (gitsm.PostedComment, errors.IError) {
	token, ierr := s.GetAccessToken(ctx)
	if ierr != nil {
		return gitsm.PostedComment{}, ierr
	}
	workspace := firstNonEmpty(req.Ref.Workspace, s.meta.Workspace)

	body := map[string]interface{}{
		"content": map[string]interface{}{
			"raw": req.Body,
		},
	}
	var out struct {
		ID int64 `json:"id"`
	}
	endpoint := fmt.Sprintf(
		"/repositories/%s/%s/pullrequests/%d/comments",
		workspace,
		req.Ref.Repo,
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

func (s *BitbucketGitService) UpdateComment(
	ctx context.Context,
	ref gitsm.CommentRef,
	body string,
) errors.IError {
	token, ierr := s.GetAccessToken(ctx)
	if ierr != nil {
		return ierr
	}
	workspace := firstNonEmpty(ref.Ref.Workspace, s.meta.Workspace)

	payload := map[string]interface{}{
		"content": map[string]interface{}{
			"raw": body,
		},
	}
	endpoint := fmt.Sprintf(
		"/repositories/%s/%s/pullrequests/%d/comments/%s",
		workspace,
		ref.Ref.Repo,
		ref.Ref.Number,
		ref.ProviderCommentID,
	)
	r := s.authedReqWithToken(token.Token).SetJSON(payload)
	return doJSON(ctx, r, http.MethodPut, endpoint, nil)
}

func (s *BitbucketGitService) ResolveComment(
	ctx context.Context,
	ref gitsm.CommentRef,
) errors.IError {
	token, ierr := s.GetAccessToken(ctx)
	if ierr != nil {
		return ierr
	}
	workspace := firstNonEmpty(ref.Ref.Workspace, s.meta.Workspace)

	endpoint := fmt.Sprintf(
		"/repositories/%s/%s/pullrequests/%d/comments/%s/resolve",
		workspace,
		ref.Ref.Repo,
		ref.Ref.Number,
		ref.ProviderCommentID,
	)
	r := s.authedReqWithToken(token.Token)
	return doJSON(ctx, r, http.MethodPost, endpoint, nil)
}

func (s *BitbucketGitService) CreateCheck(
	ctx context.Context,
	req gitsm.CreateCheckRequest,
) (gitsm.CheckRef, errors.IError) {
	token, ierr := s.GetAccessToken(ctx)
	if ierr != nil {
		return gitsm.CheckRef{}, ierr
	}
	workspace := firstNonEmpty(req.Ref.Workspace, s.meta.Workspace)

	key := firstNonEmpty(req.Name, constant.PRReviewCheckName)
	body := map[string]interface{}{
		"key":   key,
		"state": mapBitbucketCheckStatus(req.Status, ""),
		"name":  "Reviewly PR Review",
	}
	endpoint := fmt.Sprintf(
		"/repositories/%s/%s/commit/%s/statuses/build",
		workspace,
		req.Ref.Repo,
		req.HeadSHA,
	)
	r := s.authedReqWithToken(token.Token).SetJSON(body)
	if ierr := doJSON(ctx, r, http.MethodPost, endpoint, nil); ierr != nil {
		return gitsm.CheckRef{}, ierr
	}
	return gitsm.CheckRef{
		Ref:        req.Ref,
		ExternalID: encodeBitbucketCheckID(req.HeadSHA, key),
	}, nil
}

func (s *BitbucketGitService) UpdateCheck(
	ctx context.Context,
	ref gitsm.CheckRef,
	req gitsm.UpdateCheckRequest,
) errors.IError {
	token, ierr := s.GetAccessToken(ctx)
	if ierr != nil {
		return ierr
	}
	workspace := firstNonEmpty(ref.Ref.Workspace, s.meta.Workspace)

	sha, key := decodeBitbucketCheckID(ref.ExternalID)
	body := map[string]interface{}{
		"key":   key,
		"state": mapBitbucketCheckStatus(req.Status, req.Conclusion.String),
		"name":  "Reviewly PR Review",
	}
	if req.Title.Valid || req.Summary.Valid {
		body["description"] = firstNonEmpty(req.Title.String, req.Summary.String)
	}

	endpoint := fmt.Sprintf(
		"/repositories/%s/%s/commit/%s/statuses/build",
		workspace,
		ref.Ref.Repo,
		sha,
	)
	r := s.authedReqWithToken(token.Token).SetJSON(body)
	return doJSON(ctx, r, http.MethodPost, endpoint, nil)
}

func (s *BitbucketGitService) UpdatePullRequestDescription(
	ctx context.Context,
	ref gitsm.PullRequestRef,
	description string,
) errors.IError {
	token, ierr := s.GetAccessToken(ctx)
	if ierr != nil {
		return ierr
	}
	workspace := firstNonEmpty(ref.Workspace, s.meta.Workspace)

	body := map[string]interface{}{"description": description}
	endpoint := fmt.Sprintf(
		"/repositories/%s/%s/pullrequests/%d",
		workspace,
		ref.Repo,
		ref.Number,
	)
	r := s.authedReqWithToken(token.Token).SetJSON(body)
	return doJSON(ctx, r, http.MethodPut, endpoint, nil)
}

func encodeBitbucketCheckID(sha, key string) string {
	return sha + "|" + key
}

func decodeBitbucketCheckID(externalID string) (sha, key string) {
	idx := strings.IndexByte(externalID, '|')
	if idx < 0 {
		return externalID, constant.PRReviewCheckName
	}
	return externalID[:idx], externalID[idx+1:]
}

func mapBitbucketCheckStatus(status constant.GitCheckStatus, conclusion string) string {
	switch status {
	case constant.GitCheckStatusQueued, constant.GitCheckStatusInProgress:
		return "INPROGRESS"
	case constant.GitCheckStatusCompleted:
		switch conclusion {
		case string(constant.GitCheckConclusionSuccess):
			return "SUCCESSFUL"
		case string(constant.GitCheckConclusionFailure):
			return "FAILED"
		case string(constant.GitCheckConclusionCancelled):
			return "STOPPED"
		default:
			return "FAILED"
		}
	default:
		return "INPROGRESS"
	}
}

func (s *BitbucketGitService) authedReqWithToken(token string) *client.Request {
	return s.http.R().SetHeader("Authorization", "Bearer "+token)
}

func mapBitbucketEvent(eventKey string) constant.GitWebhookEventType {
	switch eventKey {
	case "pullrequest:created":
		return constant.GitWebhookEventPullRequestOpened
	case "pullrequest:updated":
		return constant.GitWebhookEventPullRequestUpdated
	default:
		return constant.GitWebhookEventUnsupported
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

func (p bitbucketPullRequest) toModel() *gitsm.PullRequest {
	state := constant.GitPullRequestStateOpen
	switch p.State {
	case "MERGED":
		state = constant.GitPullRequestStateMerged
	case "DECLINED", "SUPERSEDED":
		state = constant.GitPullRequestStateClosed
	}
	return &gitsm.PullRequest{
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

func (r bitbucketRepository) toRepoModel() *gitsm.Repository {
	return &gitsm.Repository{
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
