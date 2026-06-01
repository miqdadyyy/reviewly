package pubsub

import (
	"context"
)

type IPubSub interface {
	Publish(ctx context.Context, topic string, data any, opts ...PublishOptions) error
	Subscribe(
		ctx context.Context,
		topic string,
		handler SubscribeHandler,
		opts ...SubscribeOptions,
	) error
	Start(ctx context.Context) error
	Stop(ctx context.Context) error
}
