package worker

import (
	"context"
	"encoding/json"

	"github.com/miqdadyyy/reviewly/internal/pkg/log"
	"github.com/miqdadyyy/reviewly/internal/pkg/pubsub"
	reviewucm "github.com/miqdadyyy/reviewly/internal/usecase/review/models"
)

func (h *Handler) HandleReviewDiff(ctx context.Context, message *pubsub.Message) error {
	logger := log.WithContext(ctx)

	var req reviewucm.ReviewDiffRequest
	if err := json.Unmarshal(message.Body, &req); err != nil {
		logger.Errorf("failed to unmarshal review diff job: %s", err.Error())
		return err
	}

	resp, errs := h.reviewUsecase.ReviewDiff(ctx, req)
	if errs != nil {
		logger.Errorf("review diff job failed for connector %d: %s", req.ConnectorID, errs.Error())
		return errs.GetSysMessage()
	}

	logger.Infof("review diff job completed for connector %d with %d comments", req.ConnectorID, len(resp.Comments))
	return nil
}
