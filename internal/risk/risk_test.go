package risk

import (
	"context"
	"testing"

	"github.com/brianbarrecchia/markets/internal/types"
)

func TestCheckOrderLimits(t *testing.T) {
	e := New(Limits{MaxOrderSize: 5, MinNotional: 10, MaxOpenOrders: 1})

	// too large size
	if err := e.CheckOrder(context.Background(), types.OrderEvent{Size: 6, Price: 1}, 0); err == nil {
		t.Fatal("expected max order size error")
	}
	// below notional
	if err := e.CheckOrder(context.Background(), types.OrderEvent{Size: 1, Price: 5}, 0); err == nil {
		t.Fatal("expected min notional error")
	}
	// too many open orders
	if err := e.CheckOrder(context.Background(), types.OrderEvent{Size: 1, Price: 20}, 1); err == nil {
		t.Fatal("expected max open orders error")
	}
	// ok
	if err := e.CheckOrder(context.Background(), types.OrderEvent{Size: 1, Price: 20}, 0); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
