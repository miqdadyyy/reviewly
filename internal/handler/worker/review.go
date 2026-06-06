package worker

import (
	"context"

	"github.com/miqdadyyy/reviewly/internal/pkg/log"
	"github.com/miqdadyyy/reviewly/internal/pkg/pubsub"
	reviewucm "github.com/miqdadyyy/reviewly/internal/usecase/review/models"
	"github.com/miqdadyyy/reviewly/internal/util"
)

func (h *Handler) HandleProcessAnalyzeSourceCode(
	ctx context.Context,
	message *pubsub.Message,
) error {
	logger := log.WithContext(ctx)
	req, err := util.ParseBufferToStruct[reviewucm.AnalyzeSourceCodeRequest](message.Body)
	if err != nil {
		logger.Errorf("failed to parse analyze source code: %v", err)
		return err
	}

	resp, errs := h.reviewUsecase.AnalyzeSourceCode(ctx, req)
	if errs != nil {
		logger.Errorf("failed to analyze source code: %v", errs)
		return errs
	}

	logger.Infof("finished analyze source code: %v", resp)

	return nil
}

func (h *Handler) HandleProcessPostAnalyzeSourceCode(
	ctx context.Context,
	message *pubsub.Message,
) error {
	logger := log.WithContext(ctx)
	req, err := util.ParseBufferToStruct[reviewucm.PostAnalyzedSourceCodeResultRequest](
		message.Body,
	)
	if err != nil {
		logger.Errorf("failed to parse analyze source code: %v", err)
		return err
	}

	resp, errs := h.reviewUsecase.PostAnalyzedSourceCodeResult(ctx, req)
	if errs != nil {
		logger.Errorf("failed to post analyze source code: %v", errs)
		return errs
	}

	logger.Infof("finished post analyze source code: %v", resp)
	return nil
}
