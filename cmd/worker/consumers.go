package main

import (
	"context"
	"github.com/Aincrads/go-project-template/internal/constant"
	"github.com/Aincrads/go-project-template/internal/pkg/pubsub"
)

func InitializeConsumers(app pubsub.IPubSub) {
	handler := InitHandler()
	_ = app.Subscribe(
		context.Background(),
		constant.PubSubTopicTest,
		handler.HandleExample,
		pubsub.WithGroup(constant.PubSubChannelTest),
	)
}
