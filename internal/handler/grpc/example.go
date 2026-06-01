package grpc

import (
	"context"
	"encoding/json"

	"google.golang.org/protobuf/types/known/anypb"

	grpcapi "github.com/Aincrads/go-project-template/api/grpc"
	"github.com/Aincrads/go-project-template/internal/pkg/log"
	"github.com/Aincrads/go-project-template/internal/pkg/response"
)

func (h *Handler) GetExample(ctx context.Context, request *grpcapi.ExampleRequest) (*grpcapi.ExampleResponse, error) {
	logger := log.WithContext(ctx)
	logger.Info("test grpc logger")

	data, err := h.exampleUsecase.TestHttpSuccess(ctx)
	if err != nil {
		return nil, err
	}

	byteData, _ := json.Marshal(data)

	return &grpcapi.ExampleResponse{
		Meta:    response.GenerateMetadata(ctx),
		Message: request.GetMessage(),
		Data: &anypb.Any{
			TypeUrl: "",
			Value:   byteData,
		},
	}, nil
}
