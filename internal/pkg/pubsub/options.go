package pubsub

import (
	"context"
	"time"

	"github.com/miqdadyyy/reviewly/internal/constant"
)

type PublishOptions func(config *PublishConfig)

type PublishConfig struct {
	Delay   time.Duration
	Key     string
	Headers map[string]string
}

func NewPublishConfig(opts ...PublishOptions) *PublishConfig {
	config := &PublishConfig{}

	for _, opt := range opts {
		opt(config)
	}

	return config
}

func WithDelay(delay time.Duration) PublishOptions {
	return func(config *PublishConfig) {
		config.Delay = delay
	}
}

func WithKey(key string) PublishOptions {
	return func(config *PublishConfig) {
		config.Key = key
	}
}

func WithHeaders(headers map[string]string) PublishOptions {
	return func(config *PublishConfig) {
		config.Headers = headers
	}
}

type SubscribeOptions func(config *SubscribeConfig)

type SubscribeConfig struct {
	Group       string
	Concurrency int
	AutoAck     bool
	MaxAttempts int
}

func NewSubscribeConfig(opts ...SubscribeOptions) *SubscribeConfig {
	config := &SubscribeConfig{
		Concurrency: 1,
		AutoAck:     true,
		MaxAttempts: constant.WorkerDefaultMaxAttempts,
	}

	for _, opt := range opts {
		opt(config)
	}

	return config
}

type SubscribeHandler func(ctx context.Context, msg *Message) error

func WithGroup(group string) SubscribeOptions {
	return func(config *SubscribeConfig) {
		config.Group = group
	}
}

func WithConcurrency(concurrency int) SubscribeOptions {
	return func(config *SubscribeConfig) {
		config.Concurrency = concurrency
	}
}

func WithAutoAck(autoAck bool) SubscribeOptions {
	return func(config *SubscribeConfig) {
		config.AutoAck = autoAck
	}
}

func WithMaxAttempts(maxAttempts int) SubscribeOptions {
	return func(config *SubscribeConfig) {
		config.MaxAttempts = maxAttempts
	}
}
