package types

// Timestamps captures timing and sequencing metadata.
type Timestamps struct {
	ExchangeTS int64  `json:"exchange_ts_ms"`
	IngestTS   int64  `json:"ingest_ts_ms"`
	ProcessTS  int64  `json:"process_ts_ms"`
	Seq        uint64 `json:"seq"`
}

type PriceLevel struct {
	Price float64 `json:"price"`
	Size  float64 `json:"size"`
}

type MarketTradeEvent struct {
	Venue  string `json:"venue"`
	Symbol string `json:"symbol"`
	Price  float64 `json:"price"`
	Size   float64 `json:"size"`
	Side   string `json:"side"`
	TS     Timestamps `json:"ts"`
}

type OrderBookUpdateEvent struct {
	Venue      string       `json:"venue"`
	Symbol     string       `json:"symbol"`
	IsSnapshot bool         `json:"is_snapshot"`
	Bids       []PriceLevel `json:"bids"`
	Asks       []PriceLevel `json:"asks"`
	TS         Timestamps   `json:"ts"`
}

type CandleEvent struct {
	Venue    string     `json:"venue"`
	Symbol   string     `json:"symbol"`
	Interval string     `json:"interval"`
	Open     float64    `json:"open"`
	High     float64    `json:"high"`
	Low      float64    `json:"low"`
	Close    float64    `json:"close"`
	Volume   float64    `json:"volume"`
	TS       Timestamps `json:"ts"`
}

type TimerEvent struct {
	TimerID string     `json:"timer_id"`
	TS      Timestamps `json:"ts"`
}

type SignalEvent struct {
	StrategyID string     `json:"strategy_id"`
	SignalType string     `json:"signal_type"`
	PayloadJSON string    `json:"payload_json"`
	TS         Timestamps `json:"ts"`
}

type OrderEvent struct {
	ClientID string     `json:"client_id"`
	Venue    string     `json:"venue"`
	Symbol   string     `json:"symbol"`
	Type     string     `json:"type"`
	Side     string     `json:"side"`
	Price    float64    `json:"price"`
	Size     float64    `json:"size"`
	State    string     `json:"state"`
	Reason   string     `json:"reason"`
	TS       Timestamps `json:"ts"`
}

type FillEvent struct {
	ClientID  string     `json:"client_id"`
	FillID    string     `json:"fill_id"`
	Venue     string     `json:"venue"`
	Symbol    string     `json:"symbol"`
	Price     float64    `json:"price"`
	Size      float64    `json:"size"`
	Fee       float64    `json:"fee"`
	Liquidity string     `json:"liquidity"`
	TS        Timestamps `json:"ts"`
}

type RiskViolationEvent struct {
	RuleID     string     `json:"rule_id"`
	StrategyID string     `json:"strategy_id"`
	Detail     string     `json:"detail"`
	TS         Timestamps `json:"ts"`
}

type Envelope struct {
	Trade *MarketTradeEvent `json:"trade,omitempty"`
	OB    *OrderBookUpdateEvent `json:"ob,omitempty"`
	Candle *CandleEvent `json:"candle,omitempty"`
	Timer *TimerEvent `json:"timer,omitempty"`
	Signal *SignalEvent `json:"signal,omitempty"`
	Order *OrderEvent `json:"order,omitempty"`
	Fill  *FillEvent  `json:"fill,omitempty"`
	Risk  *RiskViolationEvent `json:"risk,omitempty"`
}
