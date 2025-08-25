package tickers

import (
	"fmt"
	"time"

	kitemodels "github.com/zerodha/gokiteconnect/v4/models"
)

/*
Average Price
*/
type TickerAveragePrice struct {
	BaseTicker[float64]
}

func NewTickerAveragePrice(numRows int) *TickerAveragePrice {
	t := &TickerAveragePrice{}
	t.isInitialized = true
	t.valueRegister = make([]float64, numRows)
	t.lastUpdated = make([]time.Time, numRows)
	return t
}

func (t *TickerAveragePrice) GetHeader() string {
	return "Average Price"
}

func (t *TickerAveragePrice) GetTickValue(tick kitemodels.Tick, stockIdx int) TickValue {
	prev := t.valueRegister[stockIdx]
	if t.valueRegister[stockIdx] == 0 || t.valueRegister[stockIdx] != tick.AverageTradePrice {
		t.lastUpdated[stockIdx] = time.Now()
		t.valueRegister[stockIdx] = tick.AverageTradePrice
	}
	curr := t.valueRegister[stockIdx]
	return TickValue{
		TickerMovement: t.GetPriceChangeDirection(prev, curr, t.lastUpdated[stockIdx]),
		Data:           fmt.Sprintf("%.2f", curr),
	}
}
