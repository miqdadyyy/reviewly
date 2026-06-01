package response

import (
	"context"
	"fmt"
	"time"

	grpcapi "github.com/Aincrads/go-project-template/api/grpc"
	"github.com/Aincrads/go-project-template/internal/constant"
)

func GenerateMetadata(ctx context.Context) *grpcapi.Meta {
	lastTime := ctx.Value(constant.ContextRequestStartTime).(time.Time)
	requestUid := ctx.Value(constant.ContextRequestUUID).(string)
	latency := time.Since(lastTime).Seconds() * 1000
	return &grpcapi.Meta{
		Latency: fmt.Sprintf("%.2fms", latency),
		Uuid:    requestUid,
	}
}
