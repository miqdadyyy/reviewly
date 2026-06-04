package routes

import (
	"github.com/gofiber/fiber/v3"

	"github.com/miqdadyyy/reviewly/internal/handler/http"
)

func InitRepoRouter(router fiber.Router, h *http.Handler) {
	router.Post("/providers", h.HandleRegisterProvider)
	router.Post("/connect/:provider_id", h.HandleConnectRepo)
	router.Get("/callback", h.HandleRepoCallback)
	router.Post("/github-app/manifest", h.HandleGithubAppManifest)
	router.Get("/github-app/setup", h.HandleGithubAppSetup)
	router.Get("/github-app/install-url/:provider_id", h.HandleGithubAppInstallURL)
	router.Get("/github-app/install", h.HandleGithubAppInstall)
	router.Get("", h.HandleListRepos)
	router.Put("/:id/status", h.HandleUpdateRepoStatus)
	router.Delete("/:id", h.HandleDisconnectRepo)
}
