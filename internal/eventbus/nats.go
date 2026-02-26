package eventbus

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/nats-io/nats.go"
)

// Publisher wraps NATS for publishing canonical envelopes.
type Publisher struct {
	nc *nats.Conn
}

func NewPublisher(url string) (*Publisher, error) {
	nc, err := nats.Connect(url)
	if err != nil {
		return nil, fmt.Errorf("connect nats: %w", err)
	}
	return &Publisher{nc: nc}, nil
}

func (p *Publisher) Publish(ctx context.Context, subject string, payload any) error {
	b, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal: %w", err)
	}
	return p.nc.Publish(subject, b)
}

func (p *Publisher) JetStream() (nats.JetStreamContext, error) {
	return p.nc.JetStream()
}

// Subscriber wraps NATS subscriptions.
type Subscriber struct {
	nc *nats.Conn
}

func NewSubscriber(url string) (*Subscriber, error) {
	nc, err := nats.Connect(url)
	if err != nil {
		return nil, fmt.Errorf("connect nats: %w", err)
	}
	return &Subscriber{nc: nc}, nil
}

func (s *Subscriber) Subscribe(subject string, handler func(msg *nats.Msg)) (*nats.Subscription, error) {
	return s.nc.Subscribe(subject, handler)
}

// RequestReply provides synchronous request/response.
func (s *Subscriber) Request(subject string, payload any, timeout time.Duration) (*nats.Msg, error) {
	b, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	return s.nc.Request(subject, b, timeout)
}

func (s *Subscriber) Close() {
	if s.nc != nil {
		s.nc.Close()
	}
}
