package book

import (
	"sort"
	"sync"
)

// SideBook keeps price levels for one side.
type SideBook struct {
	levels map[float64]float64
	mu     sync.RWMutex
}

func NewSideBook() *SideBook {
	return &SideBook{levels: make(map[float64]float64)}
}

func (s *SideBook) Set(price, size float64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if size == 0 {
		delete(s.levels, price)
		return
	}
	s.levels[price] = size
}

func (s *SideBook) Depth(max int, desc bool) [][2]float64 {
	s.mu.RLock()
	defer s.mu.RUnlock()

	prices := make([]float64, 0, len(s.levels))
	for p := range s.levels {
		prices = append(prices, p)
	}
	if desc {
		sort.Sort(sort.Reverse(sort.Float64Slice(prices)))
	} else {
		sort.Float64s(prices)
	}

	depth := make([][2]float64, 0, max)
	for i, p := range prices {
		if max > 0 && i >= max {
			break
		}
		depth = append(depth, [2]float64{p, s.levels[p]})
	}
	return depth
}

// Book keeps both sides.
type Book struct {
	Bids *SideBook
	Asks *SideBook
}

func NewBook() *Book {
	return &Book{
		Bids: NewSideBook(),
		Asks: NewSideBook(),
	}
}

// ApplyDelta applies a single price level update.
func (b *Book) ApplyDelta(side string, price, size float64) {
	switch side {
	case "buy", "bid":
		b.Bids.Set(price, size)
	case "sell", "ask":
		b.Asks.Set(price, size)
	}
}

// Snapshot returns top depth levels for both sides.
func (b *Book) Snapshot(depth int) (bids, asks [][2]float64) {
	return b.Bids.Depth(depth, true), b.Asks.Depth(depth, false)
}
