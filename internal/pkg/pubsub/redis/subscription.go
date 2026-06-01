package redis

import (
	"context"
	"github.com/Aincrads/go-project-template/internal/pkg/pubsub"
	"github.com/redis/go-redis/v9"
)

type RedisSubscription struct {
	redisPubSub *redis.PubSub
	cancel      context.CancelFunc
	concurrency int
	topic       string
	handler     pubsub.SubscribeHandler
}

func (s *RedisSubscription) Close() error {
	if s.cancel != nil {
		s.cancel()
	}
	if s.redisPubSub != nil {
		return s.redisPubSub.Close()
	}
	return nil
}
