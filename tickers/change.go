package tickers

import (
	"fmt"
	"time"

	kitemodels "github.com/zerodha/gokiteconnect/v4/models"
)

/*
Net Change
*/
type TickerNetChange struct {
	BaseTicker[float64]
}

func NewTickerNetChange(numRows int) *TickerNetChange {
	t := &TickerNetChange{}
	t.isInitialized = true
	t.valueRegister = make([]float64, numRows)
	t.lastUpdated = make([]time.Time, numRows)
	return t
}

func (t *TickerNetChange) GetHeader() string {
	return "Net Change"
}

func (t *TickerNetChange) GetTickValue(tick kitemodels.Tick, stockIdx int) TickValue {
	prev := t.valueRegister[stockIdx]
	if t.valueRegister[stockIdx] == 0 || t.valueRegister[stockIdx] != tick.NetChange {
		t.lastUpdated[stockIdx] = time.Now()
		t.valueRegister[stockIdx] = tick.NetChange
	}

	curr := t.valueRegister[stockIdx]
	return TickValue{
		TickerMovement: t.GetPriceChangeDirection(prev, curr, t.lastUpdated[stockIdx]),
		Data:           fmt.Sprintf("%.2f", curr),
	}
}
