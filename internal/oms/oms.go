package oms

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log"
	"sync"
	"time"

	"github.com/brianbarrecchia/markets/internal/types"
)

// OMS handles idempotent order submission and reconciliation.
type Publisher interface {
	Publish(ctx context.Context, subject string, payload any) error
}

type OMS struct {
	pub    Publisher
	mu     sync.Mutex
	orders map[string]types.OrderEvent
}

func New(pub Publisher) *OMS {
	return &OMS{pub: pub, orders: make(map[string]types.OrderEvent)}
}

func (o *OMS) Submit(ctx context.Context, in types.OrderEvent) (string, error) {
	o.mu.Lock()
	defer o.mu.Unlock()
	clientID := in.ClientID
	if clientID == "" {
		clientID = genID()
	}
	in.ClientID = clientID
	in.State = "submitted"
	in.TS = types.Timestamps{ExchangeTS: 0, IngestTS: time.Now().UnixMilli(), ProcessTS: time.Now().UnixMilli()}
	o.orders[clientID] = in
	env := types.Envelope{Order: &in}
	if err := o.pub.Publish(ctx, "oms.orders", env); err != nil {
		return "", err
	}
	log.Printf("OMS submit %s %s %f@%f", in.Side, in.Symbol, in.Size, in.Price)
	return clientID, nil
}

func (o *OMS) Cancel(ctx context.Context, clientID string, reason string) error {
	o.mu.Lock()
	order, ok := o.orders[clientID]
	o.mu.Unlock()
	if !ok {
		return nil
	}
	order.State = "canceled"
	order.Reason = reason
	order.TS = types.Timestamps{ExchangeTS: 0, IngestTS: time.Now().UnixMilli(), ProcessTS: time.Now().UnixMilli()}
	env := types.Envelope{Order: &order}
	return o.pub.Publish(ctx, "oms.orders", env)
}

func (o *OMS) OnFill(evt types.FillEvent) {
	o.mu.Lock()
	defer o.mu.Unlock()
	if order, ok := o.orders[evt.ClientID]; ok {
		order.State = "filled"
		o.orders[evt.ClientID] = order
	}
}

func genID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
