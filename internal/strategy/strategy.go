package strategy

import "github.com/brianbarrecchia/markets/internal/types"

// Context provides runtime state snapshot for strategies.
type Context struct {
	Positions      map[string]Position
	Equity         float64
	OpenOrders     map[string]Order
	PortfolioValue float64
	// Additional services can be added as needed.
	Submit func(order Order) error
	Cancel func(clientID string) error
}

type Position struct {
	Symbol string
	Qty    float64
	AvgPx  float64
}

type Order struct {
	ClientID string
	Venue    string
	Symbol   string
	Side     string
	Type     string
	Price    float64
	Size     float64
}

// Strategy defines the deterministic event-driven interface.
type Strategy interface {
	OnStart(ctx *Context) error
	OnMarketEvent(evt *types.Envelope, ctx *Context) error
	OnTimer(evt *types.TimerEvent, ctx *Context) error
	OnFill(evt *types.FillEvent, ctx *Context) error
	OnStop(ctx *Context) error
	Name() string
}
