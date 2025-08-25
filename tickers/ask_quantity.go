package tickers

import (
	"fmt"
	"time"

	kitemodels "github.com/zerodha/gokiteconnect/v4/models"
)

/*
Ask Quantity
*/
type TickerAskQuantity struct {
	BaseTicker[uint32]
}

func NewTickerAskQuantity(numRows int) *TickerAskQuantity {
	t := &TickerAskQuantity{}
	t.isInitialized = true
	t.valueRegister = make([]uint32, numRows)
	t.lastUpdated = make([]time.Time, numRows)
	return t
}

func (t *TickerAskQuantity) GetHeader() string {
	return "Ask Quantity"
}

func (t *TickerAskQuantity) GetTickValue(tick kitemodels.Tick, stockIdx int) TickValue {
	prev := t.valueRegister[stockIdx]
	if t.valueRegister[stockIdx] == 0 || t.valueRegister[stockIdx] != tick.Depth.Sell[0].Quantity {
		t.lastUpdated[stockIdx] = time.Now()
		t.valueRegister[stockIdx] = tick.Depth.Sell[0].Quantity
	}

	curr := t.valueRegister[stockIdx]
	return TickValue{
		TickerMovement: t.GetPriceChangeDirection(prev, curr, t.lastUpdated[stockIdx]),
		Data:           fmt.Sprintf("%d", curr),
	}
}
