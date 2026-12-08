package nats_jetstream

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"time"

	"github.com/miqdadyyy/reviewly/internal/constant"
	"github.com/miqdadyyy/reviewly/internal/pkg/config"
	errorspkg "github.com/miqdadyyy/reviewly/internal/pkg/errors"
	"github.com/miqdadyyy/reviewly/internal/pkg/log"
	"github.com/miqdadyyy/reviewly/internal/pkg/pubsub"
	"github.com/nats-io/nats.go"
)

type NATSJetStreamPubSub struct {
	conn *nats.Conn
	js   nats.JetStreamContext
	subs []*JetStreamSubscription

	wg sync.WaitGroup
	mu sync.Mutex
}

func (ps *NATSJetStreamPubSub) Publish(
	ctx context.Context,
	topic string,
	data any,
	opts ...pubsub.PublishOptions,
) error {
	logger := log.WithContext(ctx)
	cfg := pubsub.NewPublishConfig(opts...)

	bufferData, err := json.Marshal(data)
	if err != nil {
		logger.Error("Failed to marshal NATS JetStream payload, ", err)
		return err
	}
	natsHeader := nats.Header{}

	if cfg.Headers != nil {
		for key, value := range cfg.Headers {
			natsHeader.Set(key, value)
		}
	}

	msg := &nats.Msg{
		Subject: topic,
		Data:    bufferData,
		Header:  natsHeader,
	}

	if cfg.Delay > 0 {
		go func() {
			timer := time.NewTimer(cfg.Delay)
			defer timer.Stop()

			select {
			case <-timer.C:
				_, err := ps.js.PublishMsg(msg)
				if err != nil {
					logger.Error("Failed to publish to NATS JetStream delayed, ", err)
				}
			case <-ctx.Done():
				return
			}
		}()
		return nil
	}

	_, err = ps.js.PublishMsg(msg)
	if err != nil {
		logger.Error("Failed to publish to NATS JetStream, ", err)
	}
	return err
}

func (ps *NATSJetStreamPubSub) Subscribe(
	ctx context.Context,
	topic string,
	handler pubsub.SubscribeHandler,
	opts ...pubsub.SubscribeOptions,
) error {
	logger := log.WithContext(ctx)
	cfg := pubsub.NewSubscribeConfig(opts...)

	if cfg.Group == "" {
		return errorspkg.ErrConsumerGroupRequired
	}

	logger.Info("Subscribing to NATS JetStream topic: ", topic, " with group: ", cfg.Group)
	if err := ps.ensureStreamExists(topic); err != nil {
		logger.Error("Failed to ensure stream exists in NATS JetStream", err)
	}

	sub, err := ps.js.PullSubscribe(topic, cfg.Group, nats.AckExplicit())
	if err != nil {
		logger.Error("Failed to subscribe to NATS JetStream", err)
		return err
	}

	concurrency := cfg.Concurrency
	if concurrency <= 0 {
		concurrency = 1
	}

	jsSub := &JetStreamSubscription{
		sub:         sub,
		concurrency: concurrency,
		handler:     handler,
		isAutoAck:   cfg.AutoAck,
		maxAttempts: cfg.MaxAttempts,
	}

	ps.mu.Lock()
	ps.subs = append(ps.subs, jsSub)
	ps.mu.Unlock()

	return nil
}

func (ps *NATSJetStreamPubSub) ensureStreamExists(topic string) error {
	streamName := "STREAM_" + topic
	_, err := ps.js.StreamInfo(streamName)
	if errors.Is(err, nats.ErrStreamNotFound) {
		_, err = ps.js.AddStream(&nats.StreamConfig{
			Name:      streamName,
			Subjects:  []string{topic},
			Retention: nats.WorkQueuePolicy,
		})
		if err != nil {
			return err
		}
	} else if err != nil {
		return err
	}

	return nil
}

func (ps *NATSJetStreamPubSub) runWorker(
	ctx context.Context,
	jsSubscription *JetStreamSubscription,
) (err error) {
	defer ps.wg.Done()

	for {
		select {
		case <-ctx.Done():
			return nil
		default:
			messages, _ := jsSubscription.sub.Fetch(1, nats.MaxWait(time.Second*3))
			for _, message := range messages {
				psMessage := &pubsub.Message{
					Topic: message.Subject,
					Body:  message.Data,
					Ack: func() error {
						return message.Ack()
					},
					Nack: func() error {
						return message.Nak()
					},
				}

				now := time.Now()
				ctx := context.Background()
				ctx = context.WithValue(
					ctx,
					constant.ContextWorkerMessageID,
					message.Header.Get(nats.MsgIdHdr),
				)
				ctx = context.WithValue(ctx, constant.ContextRequestStartTime, now)
				ctx = context.WithValue(ctx, constant.ContextWorkerTopic, message.Subject)
				logger := log.WithContext(ctx)

				err := jsSubscription.handler(ctx, psMessage)
				if err != nil {
					logger.Error("Failed to handle message from NATS JetStream", err)
					// Stop redelivering after maxAttempts so a permanently failing
					// message cannot loop forever (and re-run LLM calls each time).
					if meta, metaErr := message.Metadata(); metaErr == nil &&
						meta.NumDelivered >= uint64(jsSubscription.maxAttempts) {
						_ = message.Term()
					} else {
						_ = message.NakWithDelay(constant.WorkerRetryDelay)
					}
					continue
				}

				if jsSubscription.isAutoAck {
					if err = message.Ack(); err != nil {
						logger.Error("Failed to auto-ack message from NATS JetStream", err)
						_ = message.Nak()
						return err
					}
				}

				latency := time.Since(now).Seconds() * 1000
				logger.Infof("Finished processing message with time taken: %.2fms", latency)
			}
		}
	}
}

func (ps *NATSJetStreamPubSub) Start(ctx context.Context) error {
	logger := log.WithContext(ctx)
	ps.mu.Lock()
	defer ps.mu.Unlock()

	for _, sub := range ps.subs {
		for i := 0; i < sub.concurrency; i++ {
			ps.wg.Add(1)
			go func() {
				if err := ps.runWorker(ctx, sub); err != nil {
					logger.Error("Failed to run worker", err)
				}
			}()
		}
	}

	return nil
}

func (ps *NATSJetStreamPubSub) Stop(ctx context.Context) error {
	ps.mu.Lock()
	logger := log.WithContext(ctx)

	for _, s := range ps.subs {
		if err := s.Close(); err != nil {
			logger.Error("Failed to unsubscribe from NATS JetStream", err)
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

func NewNATSJetStreamPubSub(cfg config.Config) pubsub.IPubSub {
	conn, err := nats.Connect(
		cfg.WorkerApp.NATS.URL,
		nats.RetryOnFailedConnect(true),
		nats.MaxReconnects(-1),
		nats.ReconnectWait(time.Second),
	)
	if err != nil {
		panic(err)
	}

	js, err := conn.JetStream()
	if err != nil {
		panic(err)
	}

	return &NATSJetStreamPubSub{
		conn: conn,
		js:   js,
	}
}
