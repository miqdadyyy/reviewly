package worker

import (
	"github.com/miqdadyyy/reviewly/internal/pkg/log"
	"github.com/miqdadyyy/reviewly/internal/usecase/example"
	"github.com/miqdadyyy/reviewly/internal/usecase/review"
)

type Handler struct {
	logger         *log.Logger
	exampleUsecase example.IExampleUsecase
	reviewUsecase  review.IReviewUsecase
}

func NewHandler(
	logger *log.Logger,
	exampleUsecase example.IExampleUsecase,
	reviewUsecase review.IReviewUsecase,
) *Handler {
	return &Handler{
		logger:         logger,
		exampleUsecase: exampleUsecase,
		reviewUsecase:  reviewUsecase,
	}
}
