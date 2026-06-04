package http

import (
	"strconv"

	"github.com/gofiber/fiber/v3"
	"gopkg.in/guregu/null.v4"

	"github.com/miqdadyyy/reviewly/internal/pkg/response"
	prfetcherucm "github.com/miqdadyyy/reviewly/internal/usecase/prfetcher/models"
)

func (h *Handler) HandleFetchPRDiff(ctx fiber.Ctx) error {
	repoID, parseErr := strconv.ParseInt(ctx.Params("repo_id"), 10, 64)
	if parseErr != nil {
		return response.New(fiber.StatusBadRequest, "invalid repo id", nil).Render(ctx)
	}

	number, parseErr := strconv.ParseInt(ctx.Params("number"), 10, 64)
	if parseErr != nil {
		return response.New(fiber.StatusBadRequest, "invalid pull request number", nil).Render(ctx)
	}

	req := prfetcherucm.FetchPRDiffRequest{
		RepoID:  repoID,
		Number:  number,
		NoCache: ctx.Query("no_cache") == "true",
	}

	if raw := ctx.Query("max_chunk_tokens"); raw != "" {
		if tokens, err := strconv.ParseInt(raw, 10, 64); err == nil {
			req.MaxChunkTokens = null.IntFrom(tokens)
		}
	}

	if err := h.validator.ValidateStruct(req); err != nil {
		return response.New(fiber.StatusUnprocessableEntity, "validation failed", err).Render(ctx)
	}

	resp, err := h.prFetcherUsecase.FetchPRDiff(ctx.Context(), req)
	if err != nil {
		return response.New(err.GetHttpCode(), err.GetMessage(), nil).Render(ctx)
	}

	return response.New(fiber.StatusOK, "OK", resp).Render(ctx)
}
