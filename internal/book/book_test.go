package book

import "testing"

func TestBookApplyDeltaAndSnapshot(t *testing.T) {
	b := NewBook()
	b.ApplyDelta("bid", 100, 1.0)
	b.ApplyDelta("bid", 101, 0.5)
	b.ApplyDelta("ask", 102, 2.0)
	b.ApplyDelta("ask", 103, 3.0)

	bids, asks := b.Snapshot(2)
	if len(bids) != 2 || bids[0][0] != 101 || bids[1][0] != 100 {
		t.Fatalf("unexpected bids order: %+v", bids)
	}
	if len(asks) != 2 || asks[0][0] != 102 || asks[1][0] != 103 {
		t.Fatalf("unexpected asks order: %+v", asks)
	}

	// remove a level
	b.ApplyDelta("bid", 100, 0)
	bids, _ = b.Snapshot(10)
	if len(bids) != 1 || bids[0][0] != 101 {
		t.Fatalf("expected single bid after delete, got %+v", bids)
	}
}
