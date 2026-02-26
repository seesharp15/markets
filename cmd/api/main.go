package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/brianbarrecchia/markets/internal/api"
	"github.com/brianbarrecchia/markets/internal/config"
	"github.com/brianbarrecchia/markets/internal/eventbus"
)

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

	s := api.New(cfg.HTTP, sub)
	if err := s.ListenAndServe(ctx); err != nil {
		log.Fatalf("api: %v", err)
	}
}
