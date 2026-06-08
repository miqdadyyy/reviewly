package routes

import (
	"github.com/gofiber/fiber/v3"

	"github.com/miqdadyyy/reviewly/internal/handler/http"
)

func InitGitRouter(router fiber.Router, h *http.Handler) {
	router.Post("/providers", h.HandleRegisterGitProvider)
	router.Post("/connect/:provider_id", h.HandleConnectGitProvider)
	router.Get("/callback", h.HandleProcessGitCallback)
	router.Post("/github-app/manifest", h.HandleGenerateGithubAppManifest)
	router.Get("/github-app/setup", h.HandleProcessGithubAppSetup)
	router.Get("/github-app/install-url/:provider_id", h.HandleGetGithubAppInstallURL)
	router.Get("/github-app/install", h.HandleGithubAppInstall)
	router.Get("/", h.HandleListGitRepositories)
	router.Put("/:id/status", h.HandleUpdateGitRepositoryStatus)
	router.Put("/:id/ai-connector", h.HandleUpdateGitRepositoryAIConnector)
	router.Delete("/:id", h.HandleDisconnectGitRepository)

	router.Post("/webhook/:provider", h.HandleProcessWebhook)
}
