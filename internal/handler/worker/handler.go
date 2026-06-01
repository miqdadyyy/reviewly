package worker

import (
	"github.com/Aincrads/go-project-template/internal/pkg/log"
	"github.com/Aincrads/go-project-template/internal/usecase/example"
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
