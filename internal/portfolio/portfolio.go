package portfolio

import "sync"

// Portfolio tracks positions and PnL.
type Portfolio struct {
	mu        sync.Mutex
	positions map[string]Position
}

type Position struct {
	Symbol   string
	Qty      float64
	AvgPrice float64
	Realized float64
	Unrealized float64
}

func New() *Portfolio {
	return &Portfolio{positions: make(map[string]Position)}
}

func (p *Portfolio) ApplyFill(symbol string, price, size float64, side string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	pos := p.positions[symbol]
	qty := pos.Qty
	if side == "buy" {
		newQty := qty + size
		if newQty != 0 {
			pos.AvgPrice = (pos.AvgPrice*qty + price*size) / newQty
		}
		pos.Qty = newQty
	} else {
		pos.Realized += (price - pos.AvgPrice) * size
		pos.Qty = qty - size
	}
	p.positions[symbol] = pos
}

func (p *Portfolio) Snapshot() map[string]Position {
	p.mu.Lock()
	defer p.mu.Unlock()
	out := make(map[string]Position, len(p.positions))
	for k, v := range p.positions {
		out[k] = v
	}
	return out
}
