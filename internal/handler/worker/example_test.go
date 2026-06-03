package worker

import (
	"context"
	"testing"

	"github.com/miqdadyyy/reviewly/internal/pkg/log"
	"github.com/miqdadyyy/reviewly/internal/pkg/pubsub"
	exampleucmocks "github.com/miqdadyyy/reviewly/internal/usecase/example/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewHandler(t *testing.T) {
	exampleUsecase := exampleucmocks.NewMockIExampleUsecase(t)
	logger := &log.Logger{}

	handler := NewHandler(logger, exampleUsecase)

	require.NotNil(t, handler)
	assert.Same(t, logger, handler.logger)
	assert.Same(t, exampleUsecase, handler.exampleUsecase)
}

func TestHandleExample(t *testing.T) {
	tests := []struct {
		name    string
		message *pubsub.Message
	}{
		{name: "with body", message: &pubsub.Message{Body: []byte("test-payload")}},
		{name: "with empty body", message: &pubsub.Message{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := NewHandler(&log.Logger{}, exampleucmocks.NewMockIExampleUsecase(t))

			err := handler.HandleExample(context.Background(), tt.message)

			assert.NoError(t, err)
		})
	}
}
