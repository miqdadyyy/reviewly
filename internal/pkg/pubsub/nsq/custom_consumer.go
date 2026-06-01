package nsq

import (
	"github.com/Aincrads/go-project-template/internal/pkg/pubsub"
	"github.com/nsqio/go-nsq"
)

type customConsumer struct {
	NsqConsumer *nsq.Consumer
	Name        string
	Topic       string
	Channel     string
	MaxInFlight int
	MaxAttempt  int
	Workers     int
	Handler     pubsub.SubscribeHandler
}
