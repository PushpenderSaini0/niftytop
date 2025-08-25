package tickers

import (
	"fmt"
	"time"

	kitemodels "github.com/zerodha/gokiteconnect/v4/models"
)

/*
Low
*/

type TickerLow struct {
	BaseTicker[float64]
}

func NewTickerLow(numRows int) *TickerLow {
	t := &TickerLow{}
	t.isInitialized = true
	t.valueRegister = make([]float64, numRows)
	t.lastUpdated = make([]time.Time, numRows)
	return t
}

func (t *TickerLow) GetHeader() string {
	return "Low"
}

func (t *TickerLow) GetTickValue(tick kitemodels.Tick, stockIdx int) TickValue {
	prev := t.valueRegister[stockIdx]
	if t.valueRegister[stockIdx] == 0 || t.valueRegister[stockIdx] != tick.OHLC.Low {
		t.lastUpdated[stockIdx] = time.Now()
		t.valueRegister[stockIdx] = tick.OHLC.Low
	}

	curr := t.valueRegister[stockIdx]
	return TickValue{
		TickerMovement: t.GetPriceChangeDirection(prev, curr, t.lastUpdated[stockIdx]),
		Data:           fmt.Sprintf("%.2f", curr),
	}
}
