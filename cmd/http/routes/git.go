package routes

import (
	"github.com/gofiber/fiber/v3"

	"github.com/miqdadyyy/reviewly/internal/handler/http"
)

func InitGitRouter(router fiber.Router, h *http.Handler) {
	router.Post("/providers", h.HandleRegisterGitProvider())
	router.Post("/connect/:provider_id", h.HandleConnectRepo)
	router.Get("/callback", h.HandleRepoCallback)
	router.Post("/github-app/manifest", h.HandleGithubAppManifest)
	router.Get("/github-app/setup", h.HandleGithubAppSetup)
	router.Get("/github-app/install-url/:provider_id", h.HandleGithubAppInstallURL)
	router.Get("/github-app/install", h.HandleGithubAppInstall)
	router.Post("/github-app/webhook", h.HandleVCSWebhook)
	router.Post("/gitlab/webhook", h.HandleVCSWebhook)
	router.Post("/bitbucket/webhook", h.HandleVCSWebhook)
	router.Get("/reviews/retry", h.HandleRetryPRReview)
	router.Get("", h.HandleListRepos)
	router.Put("/:id/status", h.HandleUpdateRepoStatus)
	router.Delete("/:id", h.HandleDisconnectRepo)
}
