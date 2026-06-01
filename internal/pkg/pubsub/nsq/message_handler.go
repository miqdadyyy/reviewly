package nsq

import (
	"context"
	"github.com/Aincrads/go-project-template/internal/constant"
	"github.com/Aincrads/go-project-template/internal/pkg/log"
	"github.com/Aincrads/go-project-template/internal/pkg/pubsub"
	"github.com/nsqio/go-nsq"
	"time"
)

type messageHandler struct {
	Topic   string
	Handler pubsub.SubscribeHandler
}

func (h *messageHandler) HandleMessage(message *nsq.Message) error {
	message.DisableAutoResponse()

	now := time.Now()
	ctx := context.Background()
	ctx = context.WithValue(ctx, constant.ContextWorkerMessageID, string(message.ID[:]))
	ctx = context.WithValue(ctx, constant.ContextRequestStartTime, now)
	ctx = context.WithValue(ctx, constant.ContextWorkerTopic, h.Topic)

	logger := log.WithContext(ctx)

	err := h.Handler(ctx, &pubsub.Message{
		ID:        string(message.ID[:]),
		Topic:     h.Topic,
		Body:      message.Body,
		Timestamp: now,
		Headers:   nil,
		Ack:       nil,
		Nack:      nil,
	})
	if err != nil {
		message.Requeue(2 * time.Second)
		logger.Errorf("Failed to handle message, requeuing message: %v", err)
		return err
	}

	message.Finish()
	latency := time.Since(now).Seconds() * 1000
	logger.Infof("Finished processing message with time taken: %.2fms", latency)

	return nil
}
