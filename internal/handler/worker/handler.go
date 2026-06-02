package worker

import (
	"github.com/miqdadyyy/reviewly/internal/pkg/log"
	"github.com/miqdadyyy/reviewly/internal/usecase/example"
)

type Handler struct {
	logger         *log.Logger
	exampleUsecase example.IExampleUsecase
}

func NewHandler(
	logger *log.Logger,
	exampleUsecase example.IExampleUsecase,
) *Handler {
	return &Handler{
		logger:         logger,
		exampleUsecase: exampleUsecase,
	}
}
