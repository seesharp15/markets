package oms

import (
	"context"
	"testing"

	"github.com/brianbarrecchia/markets/internal/types"
)

type stubPub struct {
	calls       int
	lastSubject string
}

func (s *stubPub) Publish(ctx context.Context, subject string, payload any) error {
	s.calls++
	s.lastSubject = subject
	return nil
}

func TestSubmitGeneratesIDAndStores(t *testing.T) {
	sp := &stubPub{}
	o := New(sp)
	id, err := o.Submit(context.Background(), types.OrderEvent{Symbol: "BTC-USD", Side: "buy", Price: 100, Size: 1})
	if err != nil {
		t.Fatalf("submit error: %v", err)
	}
	if id == "" {
		t.Fatal("expected generated client id")
	}
	if sp.calls != 1 || sp.lastSubject != "oms.orders" {
		t.Fatalf("expected publish to oms.orders, got calls=%d subject=%s", sp.calls, sp.lastSubject)
	}
	if _, ok := o.orders[id]; !ok {
		t.Fatalf("order not stored")
	}
}

func TestCancelPublishes(t *testing.T) {
	sp := &stubPub{}
	o := New(sp)
	id, _ := o.Submit(context.Background(), types.OrderEvent{ClientID: "abc", Symbol: "BTC-USD", Side: "buy", Price: 100, Size: 1})
	sp.calls = 0
	if err := o.Cancel(context.Background(), id, "user"); err != nil {
		t.Fatalf("cancel error: %v", err)
	}
	if sp.calls != 1 {
		t.Fatalf("expected publish on cancel, got %d", sp.calls)
	}
	if o.orders[id].State != "canceled" {
		t.Fatalf("order state not canceled: %+v", o.orders[id])
	}
}
