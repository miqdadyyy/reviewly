package cli

import (
	"bytes"
	"flag"
	"testing"

	"github.com/miqdadyyy/reviewly/internal/pkg/log"
	exampleucmocks "github.com/miqdadyyy/reviewly/internal/usecase/example/mocks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v2"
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
		name string
	}{
		{name: "prints hello world"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := NewHandler(&log.Logger{}, exampleucmocks.NewMockIExampleUsecase(t))
			app := cli.NewApp()
			var buf bytes.Buffer
			app.Writer = &buf
			ctx := cli.NewContext(app, flag.NewFlagSet("test", 0), nil)

			err := handler.HandleExample(ctx)

			assert.NoError(t, err)
		})
	}
}
