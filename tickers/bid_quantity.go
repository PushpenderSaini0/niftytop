package tickers

import (
	"fmt"
	"time"

	kitemodels "github.com/zerodha/gokiteconnect/v4/models"
)

/*
Bid Quantity
*/
type TickerBidQuantity struct {
	BaseTicker[uint32]
}

func NewTickerBidQuantity(numRows int) *TickerBidQuantity {
	t := &TickerBidQuantity{}
	t.isInitialized = true
	t.valueRegister = make([]uint32, numRows)
	t.lastUpdated = make([]time.Time, numRows)
	return t
}

func (t *TickerBidQuantity) GetHeader() string {
	return "Bid Quantity"
}

func (t *TickerBidQuantity) GetTickValue(tick kitemodels.Tick, stockIdx int) TickValue {
	prev := t.valueRegister[stockIdx]
	if t.valueRegister[stockIdx] == 0 || t.valueRegister[stockIdx] != tick.Depth.Buy[0].Quantity {
		t.lastUpdated[stockIdx] = time.Now()
		t.valueRegister[stockIdx] = tick.Depth.Buy[0].Quantity
	}

	curr := t.valueRegister[stockIdx]
	return TickValue{
		TickerMovement: t.GetPriceChangeDirection(prev, curr, t.lastUpdated[stockIdx]),
		Data:           fmt.Sprintf("%d", curr),
	}
}
