package tickers

import (
	"fmt"
	"time"

	kitemodels "github.com/zerodha/gokiteconnect/v4/models"
)

/*
Open
*/

type TickerOpen struct {
	BaseTicker[float64]
}

func NewTickerOpen(numRows int) *TickerOpen {
	t := &TickerOpen{}
	t.isInitialized = true
	t.valueRegister = make([]float64, numRows)
	t.lastUpdated = make([]time.Time, numRows)
	return t
}

func (t *TickerOpen) GetHeader() string {
	return "Open"
}

func (t *TickerOpen) GetTickValue(tick kitemodels.Tick, stockIdx int) TickValue {
	prev := t.valueRegister[stockIdx]
	if t.valueRegister[stockIdx] == 0 || t.valueRegister[stockIdx] != tick.OHLC.Open {
		t.lastUpdated[stockIdx] = time.Now()
		t.valueRegister[stockIdx] = tick.OHLC.Open
	}

	curr := t.valueRegister[stockIdx]
	return TickValue{
		TickerMovement: t.GetPriceChangeDirection(prev, curr, t.lastUpdated[stockIdx]),
		Data:           fmt.Sprintf("%.2f", curr),
	}
}
