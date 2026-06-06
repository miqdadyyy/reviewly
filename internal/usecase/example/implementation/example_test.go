package implementation

import (
	"context"
	stderrors "errors"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/miqdadyyy/reviewly/internal/constant"
	pubsubmocks "github.com/miqdadyyy/reviewly/internal/pkg/pubsub/mocks"
	examplerpmocks "github.com/miqdadyyy/reviewly/internal/repository/example/mocks"
)

var exampleCtx = context.Background()

func newExampleUsecase(
	t *testing.T,
) (*ExampleUsecase, *examplerpmocks.MockIExampleRepository, *pubsubmocks.MockIPubSub) {
	t.Helper()
	exampleRepository := examplerpmocks.NewMockIExampleRepository(t)
	pubsubClient := pubsubmocks.NewMockIPubSub(t)
	return &ExampleUsecase{
		exampleRepository: exampleRepository,
		pubsubClient:      pubsubClient,
	}, exampleRepository, pubsubClient
}

func TestNewExampleUsecase(t *testing.T) {
	exampleRepository := examplerpmocks.NewMockIExampleRepository(t)
	pubsubClient := pubsubmocks.NewMockIPubSub(t)

	got := NewExampleUsecase(exampleRepository, pubsubClient)

	usecase, ok := got.(*ExampleUsecase)
	require.True(t, ok)
	assert.Same(t, exampleRepository, usecase.exampleRepository)
	assert.Same(t, pubsubClient, usecase.pubsubClient)
}

func TestExampleUsecase_TestHttpSuccess(t *testing.T) {
	usecase, _, _ := newExampleUsecase(t)

	data, errs := usecase.TestHttpSuccess(exampleCtx)

	require.Nil(t, errs)
	assert.Equal(t, map[string]string{"a": "b", "c": "d"}, data)
}

func TestExampleUsecase_TestHttpBadRequest(t *testing.T) {
	usecase, _, _ := newExampleUsecase(t)

	errs := usecase.TestHttpBadRequest(exampleCtx)

	require.NotNil(t, errs)
	assert.Equal(t, fiber.StatusBadRequest, errs.GetHttpCode())
}

func TestExampleUsecase_TestExample(t *testing.T) {
	tests := []struct {
		name string
		mock func(*pubsubmocks.MockIPubSub)
	}{
		{
			name: "[success-1] publishes test message",
			mock: func(pubsubClient *pubsubmocks.MockIPubSub) {
				pubsubClient.On("Publish", exampleCtx, constant.PubSubTopicTest, mock.Anything).
					Return(nil)
			},
		},
		{
			name: "[success-2] publish error is logged and swallowed",
			mock: func(pubsubClient *pubsubmocks.MockIPubSub) {
				pubsubClient.On("Publish", exampleCtx, constant.PubSubTopicTest, mock.Anything).
					Return(stderrors.New("publish failed"))
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			usecase, _, pubsubClient := newExampleUsecase(t)
			tt.mock(pubsubClient)

			assert.NotPanics(t, func() {
				usecase.TestExample(exampleCtx)
			})
			pubsubClient.AssertExpectations(t)
		})
	}
}
