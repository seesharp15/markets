package portfolio

import "testing"

func TestApplyFillAveragesAndRealized(t *testing.T) {
	p := New()
	p.ApplyFill("BTC-USD", 100, 1, "buy")
	p.ApplyFill("BTC-USD", 110, 1, "buy")

	snap := p.Snapshot()["BTC-USD"]
	if snap.Qty != 2 || snap.AvgPrice != 105 {
		t.Fatalf("unexpected position after buys: %+v", snap)
	}

	p.ApplyFill("BTC-USD", 120, 1, "sell")
	snap = p.Snapshot()["BTC-USD"]
	if snap.Qty != 1 {
		t.Fatalf("expected qty 1 after sell: %+v", snap)
	}
	if snap.Realized != 15 {
		t.Fatalf("expected realized 15, got %f", snap.Realized)
	}
}
