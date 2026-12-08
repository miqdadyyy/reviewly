package nats_jetstream

import (
	"github.com/miqdadyyy/reviewly/internal/pkg/pubsub"
	"github.com/nats-io/nats.go"
)

type JetStreamSubscription struct {
	sub         *nats.Subscription
	concurrency int
	isAutoAck   bool
	maxAttempts int
	handler     pubsub.SubscribeHandler
}

func (s *JetStreamSubscription) Close() error {
	if s.sub != nil {
		return s.sub.Drain()
	}
	return nil
}
