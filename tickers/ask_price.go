package tickers

import (
	"fmt"
	"time"

	kitemodels "github.com/zerodha/gokiteconnect/v4/models"
)

/*
Ask Price
*/

type TickerAskPrice struct {
	BaseTicker[float64]
}

func NewTickerAskPrice(numRows int) *TickerAskPrice {
	t := &TickerAskPrice{}
	t.isInitialized = true
	t.valueRegister = make([]float64, numRows)
	t.lastUpdated = make([]time.Time, numRows)
	return t
}

func (t *TickerAskPrice) GetHeader() string {
	return "Ask Price"
}

func (t *TickerAskPrice) GetTickValue(tick kitemodels.Tick, stockIdx int) TickValue {
	prev := t.valueRegister[stockIdx]
	if t.valueRegister[stockIdx] == 0 || t.valueRegister[stockIdx] != tick.Depth.Sell[0].Price {
		t.lastUpdated[stockIdx] = time.Now()
		t.valueRegister[stockIdx] = tick.Depth.Sell[0].Price
	}

	curr := t.valueRegister[stockIdx]
	return TickValue{
		TickerMovement: t.GetPriceChangeDirection(prev, curr, t.lastUpdated[stockIdx]),
		Data:           fmt.Sprintf("%.2f", curr),
	}
}
