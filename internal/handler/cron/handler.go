package cron

import (
	"github.com/miqdadyyy/reviewly/internal/pkg/log"
	"github.com/miqdadyyy/reviewly/internal/usecase/example"
	reviewuc "github.com/miqdadyyy/reviewly/internal/usecase/review"
)

type Handler struct {
	logger         *log.Logger
	exampleUsecase example.IExampleUsecase
	reviewUsecase  reviewuc.IReviewUsecase
}

func NewHandler(
	logger *log.Logger,
	exampleUsecase example.IExampleUsecase,
	reviewUsecase reviewuc.IReviewUsecase,
) *Handler {
	return &Handler{
		logger:         logger,
		exampleUsecase: exampleUsecase,
		reviewUsecase:  reviewUsecase,
	}
}
