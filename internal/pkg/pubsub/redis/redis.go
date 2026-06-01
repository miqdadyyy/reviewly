package redis

import (
	"context"
	"encoding/json"
	"github.com/Aincrads/go-project-template/internal/constant"
	"github.com/Aincrads/go-project-template/internal/pkg/config"
	"github.com/Aincrads/go-project-template/internal/pkg/log"
	"github.com/Aincrads/go-project-template/internal/pkg/pubsub"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"sync"
	"time"
)

type RedisPubSub struct {
	client        *redis.Client
	subscriptions []*RedisSubscription
	mu            sync.Mutex
	wg            sync.WaitGroup
}

func (ps *RedisPubSub) Publish(
	ctx context.Context,
	topic string,
	data any,
	opts ...pubsub.PublishOptions,
) error {
	logger := log.WithContext(ctx)
	cfg := pubsub.NewPublishConfig(opts...)

	bufferData, _ := json.Marshal(data)

	if cfg.Delay > 0 {
		go func() {
			timer := time.NewTimer(cfg.Delay)
			defer timer.Stop()

			select {
			case <-timer.C:
				if err := ps.client.Publish(
					ctx,
					topic,
					bufferData,
				).Err(); err != nil {
					logger.Error("Failed to publish to Redis delayed", err)
				}

			case <-ctx.Done():
				return
			}
		}()

		return nil
	}

	return ps.client.Publish(
		ctx,
		topic,
		bufferData,
	).Err()
}

func (ps *RedisPubSub) Subscribe(
	ctx context.Context,
	topic string,
	handler pubsub.SubscribeHandler,
	opts ...pubsub.SubscribeOptions,
) error {
	logger := log.WithContext(ctx)
	cfg := pubsub.NewSubscribeConfig(opts...)

	subCtx, cancel := context.WithCancel(ctx)

	redisPubSub := ps.client.Subscribe(subCtx, topic)

	_, err := redisPubSub.Receive(subCtx)
	if err != nil {
		cancel()
		logger.Error("Failed to subscribe to Redis", err)
		return err
	}

	concurrency := cfg.Concurrency
	if concurrency <= 0 {
		concurrency = 1
	}

	sub := &RedisSubscription{
		redisPubSub: redisPubSub,
		cancel:      cancel,
		concurrency: concurrency,
		handler:     handler,
		topic:       topic,
	}

	ps.mu.Lock()
	ps.subscriptions = append(ps.subscriptions, sub)
	ps.mu.Unlock()

	return nil
}

func (ps *RedisPubSub) runWorker(ctx context.Context, sub *RedisSubscription) (err error) {
	defer ps.wg.Done()
	ch := sub.redisPubSub.Channel()

	for {
		select {
		case msg, ok := <-ch:
			if !ok {
				return
			}

			m := &pubsub.Message{
				ID:        uuid.NewString(),
				Topic:     msg.Channel,
				Body:      []byte(msg.Payload),
				Timestamp: time.Now(),
				Ack: func() error {
					return nil
				},
				Nack: func() error {
					return nil
				},
			}

			now := time.Now()

			ctx = context.WithValue(
				ctx,
				constant.ContextWorkerMessageID,
				m.ID,
			)
			ctx = context.WithValue(ctx, constant.ContextRequestStartTime, now)
			ctx = context.WithValue(ctx, constant.ContextWorkerTopic, msg.Channel)

			logger := log.WithContext(ctx)

			err := sub.handler(ctx, m)

			if err != nil {
				logger.Error("Failed to handle message", err)
				// Redis has no retry
				continue
			}

			latency := time.Since(now).Seconds() * 1000
			logger.Infof("Finished processing message with time taken: %.2fms", latency)

		case <-ctx.Done():
			return
		}
	}
}

func (ps *RedisPubSub) Start(ctx context.Context) error {
	logger := log.WithContext(ctx)
	ps.mu.Lock()
	defer ps.mu.Unlock()

	for _, redisSubscription := range ps.subscriptions {
		sub := ps.client.Subscribe(ctx, redisSubscription.topic)
		redisSubscription.redisPubSub = sub

		for i := 0; i < redisSubscription.concurrency; i++ {
			ps.wg.Add(1)
			go func() {
				if err := ps.runWorker(ctx, redisSubscription); err != nil {
					logger.Error("Failed to run worker", err)
				}
			}()
		}
	}

	return nil
}

func (ps *RedisPubSub) Stop(ctx context.Context) error {
	logger := log.WithContext(ctx)
	ps.mu.Lock()

	for _, s := range ps.subscriptions {
		if s.redisPubSub != nil {
			if err := s.redisPubSub.Close(); err != nil {
				logger.Error("Failed to unsubscribe from Redis", err)
			}
		}
	}

	ps.mu.Unlock()
	done := make(chan struct{})

	go func() {
		ps.wg.Wait()
		close(done)
	}()

	select {

	case <-done:
		return nil

	case <-ctx.Done():
		return ctx.Err()
	}
}

func NewRedisPubSub(cfg config.Config) pubsub.IPubSub {
	client := redis.NewClient(&redis.Options{
		Addr: cfg.Redis.Connection,
	})

	return &RedisPubSub{
		client: client,
	}
}
