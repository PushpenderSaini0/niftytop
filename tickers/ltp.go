package tickers

import (
	"fmt"
	"time"

	kitemodels "github.com/zerodha/gokiteconnect/v4/models"
)

/*
LTP: Last Traded Price
*/
type TickerLtp struct {
	BaseTicker[float64]
}

func NewTickerLTP(numRows int) *TickerLtp {
	t := &TickerLtp{}
	t.isInitialized = true
	t.valueRegister = make([]float64, numRows)
	t.lastUpdated = make([]time.Time, numRows)
	return t
}

func (t *TickerLtp) GetHeader() string {
	return "LTP"
}

func (t *TickerLtp) GetTickValue(tick kitemodels.Tick, stockIdx int) TickValue {
	prev := t.valueRegister[stockIdx]
	if t.valueRegister[stockIdx] == 0 || t.valueRegister[stockIdx] != tick.LastPrice {
		t.lastUpdated[stockIdx] = time.Now()
		t.valueRegister[stockIdx] = tick.LastPrice
	}
	curr := t.valueRegister[stockIdx]
	return TickValue{
		TickerMovement: t.GetPriceChangeDirection(prev, curr, t.lastUpdated[stockIdx]),
		Data:           fmt.Sprintf("%.2f", curr),
	}
}
