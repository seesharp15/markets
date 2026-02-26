package runtime

import (
	"context"
	"encoding/json"
	"log"
	"sync"
	"time"

	"github.com/brianbarrecchia/markets/internal/eventbus"
	"github.com/brianbarrecchia/markets/internal/strategy"
	"github.com/brianbarrecchia/markets/internal/types"
	"github.com/nats-io/nats.go"
)

// Engine routes canonical events from NATS to registered strategies deterministically.
type Engine struct {
	sub   *eventbus.Subscriber
	ctx   context.Context
	cancel context.CancelFunc
	strategies []strategy.Strategy
	mu sync.Mutex
}

func New(ctx context.Context, sub *eventbus.Subscriber) *Engine {
	c, cancel := context.WithCancel(ctx)
	return &Engine{ctx: c, cancel: cancel, sub: sub}
}

func (e *Engine) Register(strats ...strategy.Strategy) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.strategies = append(e.strategies, strats...)
}

func (e *Engine) Start() error {
	if e.sub == nil {
		return nil
	}
	// Subscribe wildcard to market data and fills/orders.
	subs := []string{"md.>", "oms.>", "risk.>"}
	for _, subj := range subs {
		_, err := e.sub.Subscribe(subj, e.handleMsg)
		if err != nil {
			return err
		}
	}
	log.Println("runtime engine started")
	<-e.ctx.Done()
	return nil
}

func (e *Engine) handleMsg(msg *nats.Msg) {
	var env types.Envelope
	if err := json.Unmarshal(msg.Data, &env); err != nil {
		log.Printf("runtime unmarshal: %v", err)
		return
	}
	ctx := &strategy.Context{
		Positions:   map[string]strategy.Position{},
		OpenOrders:  map[string]strategy.Order{},
		Submit: func(order strategy.Order) error {
			// TODO: publish to OMS
			return nil
		},
		Cancel: func(clientID string) error {
			// TODO: publish cancel to OMS
			return nil
		},
	}

	e.mu.Lock()
	strats := make([]strategy.Strategy, len(e.strategies))
	copy(strats, e.strategies)
	e.mu.Unlock()

	for _, s := range strats {
		if env.Trade != nil || env.OB != nil || env.Candle != nil {
			_ = s.OnMarketEvent(&env, ctx)
		}
		if env.Timer != nil {
			_ = s.OnTimer(env.Timer, ctx)
		}
		if env.Fill != nil {
			_ = s.OnFill(env.Fill, ctx)
		}
	}
}

func (e *Engine) Stop() {
	e.cancel()
}

// Basic heartbeat timer publisher to drive timers.
type TimerSource struct {
	pub *eventbus.Publisher
}

func NewTimerSource(pub *eventbus.Publisher) *TimerSource {
	return &TimerSource{pub: pub}
}

func (t *TimerSource) Start(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case tm := <-ticker.C:
			evt := types.Envelope{Timer: &types.TimerEvent{
				TimerID: "default",
				TS: types.Timestamps{ExchangeTS: tm.UnixMilli(), IngestTS: tm.UnixMilli(), ProcessTS: tm.UnixMilli()},
			}}
			_ = t.pub.Publish(ctx, "timer.default", evt)
		}
	}
}
