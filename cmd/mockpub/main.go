package main

import (
	"context"
	"math/rand"
	"time"

	"github.com/brianbarrecchia/markets/internal/eventbus"
	"github.com/brianbarrecchia/markets/internal/types"
)

func main() {
	pub, err := eventbus.NewPublisher("nats://localhost:4222")
	if err != nil {
		panic(err)
	}
	ctx := context.Background()
	price := 50000.0
	for i := 0; i < 2000; i++ {
		price += (rand.Float64() - 0.5) * 50
		trade := types.Envelope{Trade: &types.MarketTradeEvent{
			Venue:  "mock",
			Symbol: "BTC-USD",
			Price:  price,
			Size:   0.01 + rand.Float64()*0.2,
			Side:   []string{"buy", "sell"}[rand.Intn(2)],
			TS:     types.Timestamps{ExchangeTS: time.Now().UnixMilli(), IngestTS: time.Now().UnixMilli(), ProcessTS: time.Now().UnixMilli()},
		}}
		_ = pub.Publish(ctx, "md.coinbase.BTC-USD.trades", trade)
		ob := types.Envelope{OB: &types.OrderBookUpdateEvent{
			Venue:      "mock",
			Symbol:     "BTC-USD",
			IsSnapshot: false,
			Bids:       []types.PriceLevel{{Price: price - 10, Size: 1}},
			Asks:       []types.PriceLevel{{Price: price + 10, Size: 1}},
			TS:         types.Timestamps{ExchangeTS: time.Now().UnixMilli(), IngestTS: time.Now().UnixMilli(), ProcessTS: time.Now().UnixMilli()},
		}}
		_ = pub.Publish(ctx, "md.coinbase.BTC-USD.l2", ob)
		time.Sleep(150 * time.Millisecond)
	}
}
