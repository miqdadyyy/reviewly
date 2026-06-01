package implementation

import (
	"context"
	"fmt"
	"net/http"

	"github.com/Aincrads/go-project-template/internal/constant"
	"github.com/Aincrads/go-project-template/internal/pkg/errors"
	"github.com/Aincrads/go-project-template/internal/pkg/log"
	"github.com/Aincrads/go-project-template/internal/pkg/pubsub"
	examplerp "github.com/Aincrads/go-project-template/internal/repository/example"
	exampleuc "github.com/Aincrads/go-project-template/internal/usecase/example"
)

type ExampleUsecase struct {
	exampleRepository examplerp.IExampleRepository
	pubsubClient      pubsub.IPubSub
}

func (e *ExampleUsecase) TestHttpSuccess(
	ctx context.Context,
) (data interface{}, err errors.IError) {
	logger := log.WithContext(ctx)
	logger.Info("ini info")
	logger.Error("error bang")
	return map[string]string{
		"a": "b",
		"c": "d",
	}, nil
}

func (e *ExampleUsecase) TestHttpBadRequest(
	ctx context.Context,
) (err errors.IError) {
	return errors.New(http.StatusBadRequest, fmt.Errorf("some error"))
}

func (e *ExampleUsecase) TestExample(ctx context.Context) {
	logger := log.WithContext(ctx)
	err := e.pubsubClient.Publish(ctx, constant.PubSubTopicTest, map[string]string{
		"Bapak": "Kau",
	})
	if err != nil {
		logger.Error("Failed to publish to Worker")
	}
}

func NewExampleUsecase(
	exampleRepository examplerp.IExampleRepository,
	pubsubClient pubsub.IPubSub,
) exampleuc.IExampleUsecase {
	return &ExampleUsecase{
		exampleRepository: exampleRepository,
		pubsubClient:      pubsubClient,
	}
}
