package pubsub

import "time"

type Message struct {
	ID        string
	Topic     string
	Body      []byte
	Timestamp time.Time
	Headers   map[string]string

	Ack  func() error
	Nack func() error
}

func (m *Message) AckSafe() error {
	if m.Ack != nil {
		return m.Ack()
	}
	return nil
}

func (m *Message) NackSafe() error {
	if m.Nack != nil {
		return m.Nack()
	}
	return nil
}
