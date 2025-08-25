package tickers

import (
	"fmt"
	"time"

	kitemodels "github.com/zerodha/gokiteconnect/v4/models"
)

/*
Spread
*/
type TickerSpread struct {
	BaseTicker[float64]
}

func NewTickerSpread(numRows int) *TickerSpread {
	t := &TickerSpread{}
	t.isInitialized = true
	t.valueRegister = make([]float64, numRows)
	t.lastUpdated = make([]time.Time, numRows)
	return t
}

func (t *TickerSpread) GetHeader() string {
	return "Spread"
}

func (t *TickerSpread) GetTickValue(tick kitemodels.Tick, stockIdx int) TickValue {
	prev := t.valueRegister[stockIdx]
	spread_curr := float64(tick.Depth.Sell[0].Price - tick.Depth.Buy[0].Price)
	if t.valueRegister[stockIdx] == 0 || t.valueRegister[stockIdx] != spread_curr {
		t.lastUpdated[stockIdx] = time.Now()
		t.valueRegister[stockIdx] = spread_curr
	}

	curr := t.valueRegister[stockIdx]
	return TickValue{
		TickerMovement: t.GetPriceChangeDirection(prev, curr, t.lastUpdated[stockIdx]),
		Data:           fmt.Sprintf("%.2f", curr),
	}
}
