package risk

import (
	"context"
	"errors"
	"fmt"

	"github.com/brianbarrecchia/markets/internal/types"
)

// Limits defines simple risk thresholds.
type Limits struct {
	MaxPosition float64
	MaxOrderSize float64
	MaxDailyLoss float64
	MaxOpenOrders int
	MinNotional float64
}

type Engine struct {
	limits Limits
}

func New(l Limits) *Engine { return &Engine{limits: l} }

func (e *Engine) CheckOrder(ctx context.Context, ord types.OrderEvent, openOrders int) error {
	if e.limits.MaxOrderSize > 0 && ord.Size > e.limits.MaxOrderSize {
		return errors.New("max order size exceeded")
	}
	if e.limits.MinNotional > 0 && ord.Price*ord.Size < e.limits.MinNotional {
		return fmt.Errorf("min notional %.2f not met", e.limits.MinNotional)
	}
	if e.limits.MaxOpenOrders > 0 && openOrders >= e.limits.MaxOpenOrders {
		return errors.New("max open orders exceeded")
	}
	return nil
}

func (e *Engine) Violation(rule, detail string) types.RiskViolationEvent {
	return types.RiskViolationEvent{RuleID: rule, Detail: detail}
}
