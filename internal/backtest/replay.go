package backtest

import (
	"context"
	"encoding/csv"
	"os"
	"strconv"
	"time"

	"github.com/brianbarrecchia/markets/internal/eventbus"
	"github.com/brianbarrecchia/markets/internal/types"
)

// Replay streams events from CSV (timestamp,price,size,side) as trades to the bus.
type Replay struct {
	pub *eventbus.Publisher
}

func New(pub *eventbus.Publisher) *Replay { return &Replay{pub: pub} }

func (r *Replay) FromCSV(ctx context.Context, path, symbol string, speed float64) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.FieldsPerRecord = -1
	var lastTs int64
	for {
		rec, err := reader.Read()
		if err != nil {
			return nil
		}
		if len(rec) < 4 {
			continue
		}
		ts := parseInt(rec[0])
		price := parseFloat(rec[1])
		size := parseFloat(rec[2])
		side := rec[3]
		if lastTs != 0 {
			dt := time.Duration(float64(ts-lastTs)/speed) * time.Millisecond
			time.Sleep(dt)
		}
		lastTs = ts
		env := types.Envelope{Trade: &types.MarketTradeEvent{
			Venue: "replay",
			Symbol: symbol,
			Price: price,
			Size: size,
			Side: side,
			TS: types.Timestamps{ExchangeTS: ts, IngestTS: time.Now().UnixMilli(), ProcessTS: time.Now().UnixMilli()},
		}}
		_ = r.pub.Publish(ctx, "md.replay."+symbol+".trades", env)
	}
}

func parseInt(s string) int64 {
	v, _ := strconv.ParseInt(s, 10, 64)
	return v
}

func parseFloat(s string) float64 {
	v, _ := strconv.ParseFloat(s, 64)
	return v
}
