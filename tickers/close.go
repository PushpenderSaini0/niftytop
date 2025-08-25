package tickers

import (
	"fmt"
	"time"

	kitemodels "github.com/zerodha/gokiteconnect/v4/models"
)

/*
Close
*/

type TickerClose struct {
	BaseTicker[float64]
}

func NewTickerClose(numRows int) *TickerClose {
	t := &TickerClose{}
	t.isInitialized = true
	t.valueRegister = make([]float64, numRows)
	t.lastUpdated = make([]time.Time, numRows)
	return t
}

func (t *TickerClose) GetHeader() string {
	return "Close"
}

func (t *TickerClose) GetTickValue(tick kitemodels.Tick, stockIdx int) TickValue {
	prev := t.valueRegister[stockIdx]
	if t.valueRegister[stockIdx] == 0 || t.valueRegister[stockIdx] != tick.OHLC.Close {
		t.lastUpdated[stockIdx] = time.Now()
		t.valueRegister[stockIdx] = tick.OHLC.Close
	}

	curr := t.valueRegister[stockIdx]
	return TickValue{
		TickerMovement: t.GetPriceChangeDirection(prev, curr, t.lastUpdated[stockIdx]),
		Data:           fmt.Sprintf("%.2f", curr),
	}
}
