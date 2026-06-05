package cron

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/miqdadyyy/reviewly/internal/constant"
	"github.com/miqdadyyy/reviewly/internal/pkg/log"
	exampleucmocks "github.com/miqdadyyy/reviewly/internal/usecase/example/mocks"
	reviewucmocks "github.com/miqdadyyy/reviewly/internal/usecase/review/mocks"
)

func TestNewHandler(t *testing.T) {
	exampleUsecase := exampleucmocks.NewMockIExampleUsecase(t)
	reviewUsecase := reviewucmocks.NewMockIReviewUsecase(t)
	logger := &log.Logger{}

	handler := NewHandler(logger, exampleUsecase, reviewUsecase)

	require.NotNil(t, handler)
	assert.Same(t, logger, handler.logger)
	assert.Same(t, exampleUsecase, handler.exampleUsecase)
	assert.Same(t, reviewUsecase, handler.reviewUsecase)
}

func TestHandleExample(t *testing.T) {
	tests := []struct {
		name string
		ctx  context.Context
	}{
		{name: "background context", ctx: context.Background()},
		{
			name: "value context",
			ctx:  context.WithValue(context.Background(), constant.ContextCronName, "value"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := NewHandler(
				&log.Logger{},
				exampleucmocks.NewMockIExampleUsecase(t),
				reviewucmocks.NewMockIReviewUsecase(t),
			)

			err := handler.HandleExample(tt.ctx)

			assert.NoError(t, err)
		})
	}
}
