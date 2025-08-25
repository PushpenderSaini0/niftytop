package tickers

import (
	"fmt"
	"time"

	kitemodels "github.com/zerodha/gokiteconnect/v4/models"
)

/*
High
*/

type TickerHigh struct {
	BaseTicker[float64]
}

func NewTickerHigh(numRows int) *TickerHigh {
	t := &TickerHigh{}
	t.isInitialized = true
	t.valueRegister = make([]float64, numRows)
	t.lastUpdated = make([]time.Time, numRows)
	return t
}

func (t *TickerHigh) GetHeader() string {
	return "High"
}

func (t *TickerHigh) GetTickValue(tick kitemodels.Tick, stockIdx int) TickValue {
	prev := t.valueRegister[stockIdx]
	if t.valueRegister[stockIdx] == 0 || t.valueRegister[stockIdx] != tick.OHLC.High {
		t.lastUpdated[stockIdx] = time.Now()
		t.valueRegister[stockIdx] = tick.OHLC.High
	}

	curr := t.valueRegister[stockIdx]
	return TickValue{
		TickerMovement: t.GetPriceChangeDirection(prev, curr, t.lastUpdated[stockIdx]),
		Data:           fmt.Sprintf("%.2f", curr),
	}
}
