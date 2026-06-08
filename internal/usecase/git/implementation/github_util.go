package implementation

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/miqdadyyy/reviewly/internal/constant"
	"github.com/miqdadyyy/reviewly/internal/pkg/errors"
	"github.com/miqdadyyy/reviewly/internal/pkg/log"
	"github.com/miqdadyyy/reviewly/internal/pkg/str"
)

func githubAppSlugFromHTMLURL(raw string) string {
	parsed, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	parts := strings.Split(strings.Trim(parsed.Path, "/"), "/")
	if len(parts) == 2 && parts[0] == "apps" {
		return parts[1]
	}
	return ""
}

type githubAppManifestConversionResponse struct {
	ID            int64  `json:"id"`
	Slug          string `json:"slug"`
	Name          string `json:"name"`
	HTMLURL       string `json:"html_url"`
	ClientID      string `json:"client_id"`
	ClientSecret  string `json:"client_secret"`
	WebhookSecret string `json:"webhook_secret"`
	PEM           string `json:"pem"`
}

func (u *GitUsecase) buildGithubAppManifest(ctx context.Context) (string, errors.IError) {
	logger := log.WithContext(ctx)
	origin := u.cfg.HttpApp.PublicURL
	setupURL := origin + "/api/v1/git/github-app/setup"
	installURL := origin + "/api/v1/git/github-app/install"
	callbackURL := origin + "/api/v1/git/callback"
	manifest := map[string]any{
		"redirect_url": setupURL,
		"setup_url":    installURL,
		"name": fmt.Sprintf(
			"Reviewly-%s-%s",
			time.Now().Format("2006-01-02"),
			strings.ToLower(str.RandomString(6)),
		),
		"url": origin,
		"hook_attributes": map[string]string{
			"url": origin + "/api/v1/git/webhook/github",
		},
		"callback_urls":            []string{callbackURL},
		"public":                   false,
		"request_oauth_on_install": false,
		"setup_on_update":          true,
		"default_permissions": map[string]string{
			"contents":      "read",
			"metadata":      "read",
			"emails":        "read",
			"pull_requests": "write",
			"checks":        "write",
		},
		"default_events": []string{"pull_request", "push"},
	}
	raw, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		logger.Errorf("failed to marshal github app manifest: %s", err.Error())
		return "", errors.New(fiber.StatusInternalServerError, err)
	}
	return string(raw), nil
}

func (u *GitUsecase) convertGithubAppManifest(
	ctx context.Context,
	code string,
) (*githubAppManifestConversionResponse, errors.IError) {
	body := bytes.NewReader([]byte("{}"))
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		fmt.Sprintf(
			"%s/app-manifests/%s/conversions",
			constant.GitHubAPIBaseURL,
			url.PathEscape(code),
		),
		body,
	)
	if err != nil {
		return nil, errors.New(fiber.StatusInternalServerError, err)
	}
	req.Header.Set("Accept", constant.GitHubAcceptHeader)
	req.Header.Set("X-GitHub-Api-Version", constant.GitHubAPIVersion)
	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: constant.GitRequestTimeout}
	resp, err := client.Do(req)
	if err != nil {
		return nil, errors.New(
			fiber.StatusBadGateway,
			fmt.Errorf("github app manifest conversion failed: %w", err),
		)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode < fiber.StatusOK || resp.StatusCode >= fiber.StatusMultipleChoices {
		raw, _ := io.ReadAll(resp.Body)
		return nil, errors.New(
			fiber.StatusBadGateway,
			fmt.Errorf(
				"github app manifest conversion returned %d: %s",
				resp.StatusCode,
				string(raw),
			),
		)
	}
	var out githubAppManifestConversionResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, errors.New(
			fiber.StatusBadGateway,
			fmt.Errorf("decode github app manifest conversion: %w", err),
		)
	}
	if out.ID == 0 || out.PEM == "" {
		return nil, errors.New(
			fiber.StatusBadGateway,
			fmt.Errorf("github app manifest conversion response is missing app credentials"),
		)
	}
	return &out, nil
}
