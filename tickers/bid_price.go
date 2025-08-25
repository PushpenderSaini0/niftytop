package tickers

import (
	"fmt"
	"time"

	kitemodels "github.com/zerodha/gokiteconnect/v4/models"
)

/*
Bid Price
*/

type TickerBidPrice struct {
	BaseTicker[float64]
}

func NewTickerBidPrice(numRows int) *TickerBidPrice {
	t := &TickerBidPrice{}
	t.isInitialized = true
	t.valueRegister = make([]float64, numRows)
	t.lastUpdated = make([]time.Time, numRows)
	return t
}

func (t *TickerBidPrice) GetHeader() string {
	return "Bid Price"
}

func (t *TickerBidPrice) GetTickValue(tick kitemodels.Tick, stockIdx int) TickValue {
	prev := t.valueRegister[stockIdx]
	if t.valueRegister[stockIdx] == 0 || t.valueRegister[stockIdx] != tick.Depth.Buy[0].Price {
		t.lastUpdated[stockIdx] = time.Now()
		t.valueRegister[stockIdx] = tick.Depth.Buy[0].Price
	}

	curr := t.valueRegister[stockIdx]
	return TickValue{
		TickerMovement: t.GetPriceChangeDirection(prev, curr, t.lastUpdated[stockIdx]),
		Data:           fmt.Sprintf("%.2f", curr),
	}
}
