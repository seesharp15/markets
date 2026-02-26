package coinbase

import (
	"encoding/json"
	"testing"
)

func TestToFloatAndInt64(t *testing.T) {
	if v := toFloat("123.45"); v != 123.45 {
		t.Fatalf("toFloat string got %f", v)
	}
	num := json.Number("67.89")
	if v := toFloat(num); v != 67.89 {
		t.Fatalf("toFloat json.Number got %f", v)
	}
	if v := toInt64("42", 0); v != 42 {
		t.Fatalf("toInt64 string got %d", v)
	}
}

func TestToPairAndUpdate(t *testing.T) {
	p := toPair([]any{"100.5", "2"})
	if p[0] != 100.5 || p[1] != 2 {
		t.Fatalf("toPair unexpected: %+v", p)
	}
	u := toUpdate([]any{"bid", "101", "0.5"})
	if u.side != "bid" || u.price != 101 || u.size != 0.5 {
		t.Fatalf("toUpdate unexpected: %+v", u)
	}
}

func TestCanonicalSymbol(t *testing.T) {
	if s := canonicalSymbol("BTC-USD"); s != "BTC-USD" {
		t.Fatalf("canonical symbol changed: %s", s)
	}
}
