package cron

import (
	"context"
	stderrors "errors"
	"testing"
	"time"

	"github.com/rizalgowandy/cronx"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/miqdadyyy/reviewly/internal/constant"
)

func TestLoggerInterceptor(t *testing.T) {
	type args struct {
		job *cronx.Job
	}

	tests := []struct {
		name        string
		args        args
		wantErr     error
		assertCtx   func(t *testing.T, ctx context.Context)
		handlerCall bool
	}{
		{
			name: "[success-1] handler runs successfully and context is enriched with metadata",
			args: args{
				job: &cronx.Job{Name: "sync-jobs"},
			},
			assertCtx: func(t *testing.T, ctx context.Context) {
				t.Helper()

				startTime, ok := ctx.Value(constant.ContextRequestStartTime).(time.Time)
				require.True(t, ok, "expected request start time to be set")
				assert.False(t, startTime.IsZero())

				name, ok := ctx.Value(constant.ContextCronName).(string)
				require.True(t, ok, "expected cron name to be set")
				assert.Equal(t, "sync-jobs", name)

				requestUUID, ok := ctx.Value(constant.ContextRequestUUID).(string)
				require.True(t, ok, "expected request uuid to be set")
				assert.NotEmpty(t, requestUUID)
			},
			handlerCall: true,
		},
		{
			name: "[failed-1] handler returns error and is propagated",
			args: args{
				job: &cronx.Job{Name: "sync-jobs"},
			},
			wantErr:     stderrors.New("handler failure"),
			handlerCall: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			interceptor := LoggerInterceptor()

			var (
				called      bool
				capturedCtx context.Context
			)

			handler := func(ctx context.Context, job *cronx.Job) error {
				called = true
				capturedCtx = ctx
				return tt.wantErr
			}

			err := interceptor(context.Background(), tt.args.job, handler)

			assert.Equal(t, tt.handlerCall, called)
			if tt.wantErr != nil {
				assert.EqualError(t, err, tt.wantErr.Error())
				return
			}

			require.NoError(t, err)
			require.NotNil(t, capturedCtx)
			if tt.assertCtx != nil {
				tt.assertCtx(t, capturedCtx)
			}
		})
	}
}

func TestLoggerInterceptor_GeneratesUniqueRequestUUIDs(t *testing.T) {
	interceptor := LoggerInterceptor()

	var seen []string
	handler := func(ctx context.Context, job *cronx.Job) error {
		uid, _ := ctx.Value(constant.ContextRequestUUID).(string)
		seen = append(seen, uid)
		return nil
	}

	for i := 0; i < 3; i++ {
		require.NoError(t, interceptor(context.Background(), &cronx.Job{Name: "job"}, handler))
	}

	require.Len(t, seen, 3)
	assert.NotEqual(t, seen[0], seen[1])
	assert.NotEqual(t, seen[1], seen[2])
	assert.NotEqual(t, seen[0], seen[2])
}
