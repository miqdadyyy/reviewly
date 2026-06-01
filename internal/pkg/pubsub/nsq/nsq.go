package nsq

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/Aincrads/go-project-template/internal/pkg/config"
	"github.com/Aincrads/go-project-template/internal/pkg/pubsub"
	"github.com/nsqio/go-nsq"
	"log"
)

type NSQPubSub struct {
	consumers []customConsumer
	producer  *nsq.Producer
	config    config.WorkerAppConfig
}

func (ps *NSQPubSub) Publish(
	ctx context.Context,
	topic string,
	data any,
	opts ...pubsub.PublishOptions,
) error {
	cfg := pubsub.NewPublishConfig(opts...)

	bufferData, _ := json.Marshal(data)

	if cfg.Delay > 0 {
		return ps.producer.DeferredPublish(topic, cfg.Delay, bufferData)
	}

	return ps.producer.Publish(ps.config.NSQ.Prefix+topic, bufferData)
}

func (ps *NSQPubSub) Subscribe(
	ctx context.Context,
	topic string,
	handler pubsub.SubscribeHandler,
	opts ...pubsub.SubscribeOptions,
) error {
	cfg := pubsub.NewSubscribeConfig(opts...)

	group := cfg.Group
	if group == "" {
		group = "default"
	}

	consumer := customConsumer{
		Topic:       topic,
		Channel:     group,
		MaxInFlight: ps.config.NSQ.DefaultMaxInFlight,
		MaxAttempt:  ps.config.NSQ.DefaultMaxAttempt,
		Workers:     ps.config.NSQ.DefaultWorkers,
		Handler:     handler,
	}

	if cfg.Concurrency > 0 {
		consumer.Workers = cfg.Concurrency
	}

	if cfg.MaxAttempts > 0 {
		consumer.MaxAttempt = cfg.MaxAttempts
	}

	ps.consumers = append(ps.consumers, consumer)

	return nil
}

func (ps *NSQPubSub) Start(ctx context.Context) error {
	for _, consumer := range ps.consumers {
		nsqConsumerConfig := nsq.NewConfig()
		nsqConsumerConfig.MaxInFlight = consumer.MaxInFlight
		nsqConsumerConfig.MaxAttempts = uint16(consumer.MaxAttempt)
		nsqConsumer, err := nsq.NewConsumer(
			ps.config.NSQ.Prefix+consumer.Topic,
			consumer.Channel,
			nsqConsumerConfig,
		)
		if err != nil {
			panic(err)
		}

		nsqConsumer.AddConcurrentHandlers(
			&messageHandler{
				Topic:   consumer.Topic,
				Handler: consumer.Handler,
			},
			consumer.Workers,
		)

		if err = nsqConsumer.ConnectToNSQLookupd(ps.config.NSQ.NSQLookupDAddress); err != nil {
			log.Fatal(err)
			return err
		}

		consumer.NsqConsumer = nsqConsumer
	}

	return nil
}

func (ps *NSQPubSub) Stop(ctx context.Context) error {
	for _, consumer := range ps.consumers {
		consumer.NsqConsumer.Stop()
	}

	return nil
}

func NewNSQPubSub(cfg config.Config) pubsub.IPubSub {
	nsqConfig := nsq.NewConfig()
	producer, err := nsq.NewProducer(
		fmt.Sprintf("%s:%s", cfg.WorkerApp.NSQ.NSQDHost, cfg.WorkerApp.NSQ.NSQDPort),
		nsqConfig,
	)
	if err != nil {
		log.Fatal(err)
	}

	return &NSQPubSub{
		config:    cfg.WorkerApp,
		producer:  producer,
		consumers: make([]customConsumer, 0),
	}
}
