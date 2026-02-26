package coinbase

import (
	"context"
	"crypto/ecdsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"log"
	"net"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/gorilla/websocket"

	"github.com/brianbarrecchia/markets/internal/book"
	"github.com/brianbarrecchia/markets/internal/config"
	"github.com/brianbarrecchia/markets/internal/eventbus"
	"github.com/brianbarrecchia/markets/internal/types"
)

// Adapter streams Coinbase Advanced Trade feeds and publishes canonical events.
type Adapter struct {
	cfg   config.CoinbaseConfig
	pub   *eventbus.Publisher
	books map[string]*book.Book
	mu    sync.Mutex
}

func New(cfg config.CoinbaseConfig, pub *eventbus.Publisher) *Adapter {
	return &Adapter{cfg: cfg, pub: pub, books: make(map[string]*book.Book)}
}

func (a *Adapter) getBook(symbol string) *book.Book {
	a.mu.Lock()
	defer a.mu.Unlock()
	b, ok := a.books[symbol]
	if !ok {
		b = book.NewBook()
		a.books[symbol] = b
	}
	return b
}

// Run connects and blocks until context canceled.
func (a *Adapter) Run(ctx context.Context) error {
	dialer := websocket.DefaultDialer
	dialer.HandshakeTimeout = 10 * time.Second

	conn, _, err := dialer.Dial(a.cfg.WebSocketURL, http.Header{})
	if err != nil {
		return err
	}
	defer conn.Close()
	log.Printf("coinbase ws connected url=%s products=%v", a.cfg.WebSocketURL, a.cfg.Products)

	// close on cancel
	go func() {
		<-ctx.Done()
		_ = conn.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, "bye"), time.Now().Add(time.Second))
		conn.Close()
	}()

	// Coinbase expects one channel per subscribe message
	//channels := []string{"l2_data", "market_trades", "ticker"}
	token := ""
	if a.cfg.APIKey != "" && a.cfg.APISecret != "" {
		if t, err := generateJWT(a.cfg.APIKey, a.cfg.APISecret); err == nil {
			token = t
		} else {
			log.Printf("coinbase jwt error: %v", err)
		}
	}

	channels := []string{"level2", "market_trades", "ticker"}
	for _, ch := range channels {
		subMsg := map[string]any{
			"type":        "subscribe",
			"product_ids": a.cfg.Products,
			"channel":     ch,
		}
		if token != "" {
			subMsg["jwt"] = token
		}
		if err := conn.WriteJSON(subMsg); err != nil {
			return err
		}
	}

	for {
		_ = conn.SetReadDeadline(time.Now().Add(30 * time.Second))
		var raw map[string]any
		if err := conn.ReadJSON(&raw); err != nil {
			if websocket.IsCloseError(err, websocket.CloseNormalClosure, websocket.CloseGoingAway) {
				return nil
			}
			if ne, ok := err.(net.Error); ok && ne.Timeout() {
				if ctx.Err() != nil {
					return ctx.Err()
				}
				continue
			}
			if ctx.Err() != nil {
				return ctx.Err()
			}
			return err
		}
		go a.handle(raw)
	}
}

func (a *Adapter) handle(msg map[string]any) {
	if t, _ := msg["type"].(string); t == "error" {
		log.Printf("coinbase error: %+v", msg)
		return
	}
	channel, _ := msg["channel"].(string)
	switch channel {
	case "market_trades":
		a.handleTrades(msg)
	case "level2", "l2_data":
		a.handleL2(msg)
	case "ticker", "ticker_batch":
		a.handleTicker(msg)
	case "subscriptions":
		// ack; no action
		log.Printf("coinbase subscriptions ack: %+v", msg)
	default:
		log.Printf("coinbase unknown message: %+v", msg)
	}
}

func (a *Adapter) handleTrades(msg map[string]any) {
	productID, _ := msg["product_id"].(string)
	events, _ := msg["events"].([]any)
	for _, e := range events {
		ev, ok := e.(map[string]any)
		if !ok {
			continue
		}
		trades, _ := ev["trades"].([]any)
		for _, t := range trades {
			trade, ok := t.(map[string]any)
			if !ok {
				continue
			}
			price := toFloat(trade["price"])
			size := toFloat(trade["size"])
			side, _ := trade["maker_side"].(string)
			ts := types.Timestamps{
				ExchangeTS: toInt64(trade["time"], time.Now().UnixMilli()),
				IngestTS:   time.Now().UnixMilli(),
				ProcessTS:  time.Now().UnixMilli(),
				Seq:        uint64(toFloat(trade["sequence"])),
			}
			m := types.MarketTradeEvent{
				Venue:  "coinbase",
				Symbol: canonicalSymbol(productID),
				Price:  price,
				Size:   size,
				Side:   side,
				TS:     ts,
			}
			env := types.Envelope{Trade: &m}
			if err := a.pub.Publish(context.Background(), "md.coinbase."+m.Symbol+".trades", env); err != nil {
				log.Printf("publish trade: %v", err)
			}
		}
	}
}

func (a *Adapter) handleL2(msg map[string]any) {
	productID, _ := msg["product_id"].(string)
	canonical := canonicalSymbol(productID)
	book := a.getBook(canonical)
	events, _ := msg["events"].([]any)
	seq := uint64(toFloat(msg["sequence_num"]))
	exTs := parseTS(msg["timestamp"])

	for _, e := range events {
		ev, ok := e.(map[string]any)
		if !ok {
			continue
		}
		evType, _ := ev["type"].(string)

		// snapshot variant
		if evType == "snapshot" {
			nativeBids, _ := ev["bids"].([]any)
			nativeAsks, _ := ev["asks"].([]any)
			bids := make([]types.PriceLevel, 0, len(nativeBids))
			asks := make([]types.PriceLevel, 0, len(nativeAsks))
			for _, b := range nativeBids {
				p := toPair(b)
				book.ApplyDelta("bid", p[0], p[1])
				bids = append(bids, types.PriceLevel{Price: p[0], Size: p[1]})
			}
			for _, a2 := range nativeAsks {
				p := toPair(a2)
				book.ApplyDelta("ask", p[0], p[1])
				asks = append(asks, types.PriceLevel{Price: p[0], Size: p[1]})
			}
			env := types.Envelope{OB: &types.OrderBookUpdateEvent{
				Venue:      "coinbase",
				Symbol:     canonical,
				IsSnapshot: true,
				Bids:       bids,
				Asks:       asks,
				TS: types.Timestamps{
					ExchangeTS: exTs,
					IngestTS:   time.Now().UnixMilli(),
					ProcessTS:  time.Now().UnixMilli(),
					Seq:        seq,
				},
			}}
			_ = a.pub.Publish(context.Background(), "md.coinbase."+canonical+".l2", env)
			continue
		}

		// update variant (new l2_data format)
		if updates, ok := ev["updates"].([]any); ok {
			for _, u := range updates {
				if m, ok := u.(map[string]any); ok {
					sideRaw, _ := m["side"].(string)
					side := sideRaw
					if side == "offer" {
						side = "ask"
					}
					price := toFloat(m["price_level"])
					if price == 0 {
						price = toFloat(m["price"])
					}
					size := toFloat(m["new_quantity"])
					if size == 0 {
						size = toFloat(m["quantity"])
					}
					book.ApplyDelta(side, price, size)
				} else {
					p := toUpdate(u)
					book.ApplyDelta(p.side, p.price, p.size)
				}
			}
		}

		// emit depth snapshot (top 100)
		bidsSnap, asksSnap := book.Snapshot(100)
		bids := make([]types.PriceLevel, 0, len(bidsSnap))
		for _, b := range bidsSnap {
			bids = append(bids, types.PriceLevel{Price: b[0], Size: b[1]})
		}
		asks := make([]types.PriceLevel, 0, len(asksSnap))
		for _, a2 := range asksSnap {
			asks = append(asks, types.PriceLevel{Price: a2[0], Size: a2[1]})
		}
		env := types.Envelope{OB: &types.OrderBookUpdateEvent{
			Venue:      "coinbase",
			Symbol:     canonical,
			IsSnapshot: false,
			Bids:       bids,
			Asks:       asks,
			TS: types.Timestamps{
				ExchangeTS: exTs,
				IngestTS:   time.Now().UnixMilli(),
				ProcessTS:  time.Now().UnixMilli(),
				Seq:        seq,
			},
		}}
		_ = a.pub.Publish(context.Background(), "md.coinbase."+canonical+".l2", env)
	}
}

func (a *Adapter) handleTicker(msg map[string]any) {
	// ticker gives best bid/ask; convert to candle-ish or L1 event.
	productID, _ := msg["product_id"].(string)
	events, _ := msg["events"].([]any)
	for _, e := range events {
		ev, ok := e.(map[string]any)
		if !ok {
			continue
		}
		bestBid := toFloat(ev["best_bid"])
		bestAsk := toFloat(ev["best_ask"])
		if bestBid == 0 || bestAsk == 0 {
			continue
		}
		bids := []types.PriceLevel{{Price: bestBid, Size: 0}}
		asks := []types.PriceLevel{{Price: bestAsk, Size: 0}}
		env := types.Envelope{OB: &types.OrderBookUpdateEvent{
			Venue:      "coinbase",
			Symbol:     canonicalSymbol(productID),
			IsSnapshot: false,
			Bids:       bids,
			Asks:       asks,
			TS: types.Timestamps{
				ExchangeTS: time.Now().UnixMilli(),
				IngestTS:   time.Now().UnixMilli(),
				ProcessTS:  time.Now().UnixMilli(),
				Seq:        uint64(toFloat(ev["sequence"])),
			},
		}}
		_ = a.pub.Publish(context.Background(), "md.coinbase."+env.OB.Symbol+".l2", env)
	}
}

// helpers

type update struct {
	side  string
	price float64
	size  float64
}

func toUpdate(v any) update {
	s, ok := v.([]any)
	if !ok || len(s) < 3 {
		return update{}
	}
	side, _ := s[0].(string)
	price := toFloat(s[1])
	size := toFloat(s[2])
	return update{side: side, price: price, size: size}
}

func toPair(v any) [2]float64 {
	s, ok := v.([]any)
	if !ok || len(s) < 2 {
		return [2]float64{}
	}
	return [2]float64{toFloat(s[0]), toFloat(s[1])}
}

func toFloat(v any) float64 {
	switch t := v.(type) {
	case string:
		if f, err := strconv.ParseFloat(t, 64); err == nil {
			return f
		}
	case float64:
		return t
	case json.Number:
		f, _ := t.Float64()
		return f
	}
	return 0
}

func toInt64(v any, fallback int64) int64 {
	switch t := v.(type) {
	case float64:
		return int64(t)
	case json.Number:
		i, _ := t.Int64()
		return i
	case string:
		if i, err := strconv.ParseInt(t, 10, 64); err == nil {
			return i
		}
	}
	return fallback
}

func parseTS(v any) int64 {
	if s, ok := v.(string); ok {
		if tm, err := time.Parse(time.RFC3339Nano, s); err == nil {
			return tm.UnixMilli()
		}
	}
	return time.Now().UnixMilli()
}

// generateJWT creates an ES256 JWT per Coinbase Advanced docs using the API key name as kid/sub
// and the provided private key (PEM).
func generateJWT(keyName, privKeyPEM string) (string, error) {
	block, _ := pem.Decode([]byte(privKeyPEM))
	if block == nil {
		return "", ErrInvalidPEM
	}
	priv, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return "", err
	}
	ecKey, ok := priv.(*ecdsa.PrivateKey)
	if !ok {
		return "", ErrInvalidPEM
	}
	now := time.Now()
	claims := jwt.RegisteredClaims{
		Issuer:    keyName,
		Subject:   keyName,
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(10 * time.Minute)),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodES256, claims)
	token.Header["kid"] = keyName
	return token.SignedString(ecKey)
}

var ErrInvalidPEM = fmt.Errorf("invalid private key pem")

func canonicalSymbol(productID string) string {
	return productID
}
