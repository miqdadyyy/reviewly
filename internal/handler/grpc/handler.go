package grpc

import (
	go_project_template "github.com/Aincrads/go-project-template/api/grpc"
	"github.com/Aincrads/go-project-template/internal/pkg/log"
	"github.com/Aincrads/go-project-template/internal/usecase/example"
)

type Handler struct {
	logger         *log.Logger
	exampleUsecase example.IExampleUsecase

	go_project_template.UnimplementedExampleServiceServer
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
