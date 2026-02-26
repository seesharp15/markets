package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/brianbarrecchia/markets/internal/config"
	"github.com/brianbarrecchia/markets/internal/eventbus"
	"github.com/brianbarrecchia/markets/internal/runtime"
	"github.com/brianbarrecchia/markets/internal/strategy"
	"github.com/brianbarrecchia/markets/internal/types"
)

// LogStrategy logs trades as they arrive.
type LogStrategy struct{}

func (LogStrategy) Name() string                                               { return "log-strategy" }
func (LogStrategy) OnStart(ctx *strategy.Context) error                        { return nil }
func (LogStrategy) OnStop(ctx *strategy.Context) error                         { return nil }
func (LogStrategy) OnTimer(evt *types.TimerEvent, ctx *strategy.Context) error { return nil }
func (LogStrategy) OnFill(evt *types.FillEvent, ctx *strategy.Context) error   { return nil }
func (LogStrategy) OnMarketEvent(env *types.Envelope, ctx *strategy.Context) error {
	if env.Trade != nil {
		log.Printf("trade %s %f @ %f", env.Trade.Symbol, env.Trade.Size, env.Trade.Price)
	}
	return nil
}

func main() {
	cfgPath := os.Getenv("CONFIG")
	if cfgPath == "" {
		cfgPath = "configs/local.yaml"
	}
	cfg, err := config.Load(cfgPath)
	if err != nil {
		log.Fatalf("config: %v", err)
	}
	sub, err := eventbus.NewSubscriber(cfg.NATS.URL)
	if err != nil {
		log.Fatalf("nats: %v", err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	e := runtime.New(ctx, sub)
	e.Register(LogStrategy{})
	go func() {
		pub, _ := eventbus.NewPublisher(cfg.NATS.URL)
		runtime.NewTimerSource(pub).Start(ctx, 1*time.Second)
	}()

	if err := e.Start(); err != nil {
		log.Fatalf("runtime: %v", err)
	}
}
