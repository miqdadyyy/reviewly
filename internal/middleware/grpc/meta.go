package grpc

import (
	"context"
	"time"

	uuid2 "github.com/gofrs/uuid"
	"google.golang.org/grpc"

	"github.com/Aincrads/go-project-template/internal/constant"
	"github.com/Aincrads/go-project-template/internal/pkg/log"
)

func AttachMetadataInterceptor(
	ctx context.Context,
	req interface{},
	info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (interface{}, error) {
	uid, err := uuid2.NewV4()
	if err != nil {
		return nil, err
	}

	ctx = context.WithValue(ctx, constant.ContextRequestUUID, uid.String())
	ctx = context.WithValue(ctx, constant.ContextRequestStartTime, time.Now())

	// Call handler
	h, err := handler(ctx, req)

	ctx = context.WithValue(ctx, constant.ContextRequestFinishTime, time.Now())

	logger := log.WithContext(ctx)
	logger.Infof("GRPC Request - %s", info.FullMethod)

	return h, err
}
