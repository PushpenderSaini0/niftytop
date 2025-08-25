package tickers

import (
	"fmt"
	"time"

	kitemodels "github.com/zerodha/gokiteconnect/v4/models"
)

/*
Percentage Change
*/

type TickerPercentageChange struct {
	BaseTicker[float64]
}

func NewTickerPercentageChange(numRows int) *TickerPercentageChange {
	t := &TickerPercentageChange{}
	t.isInitialized = true
	t.valueRegister = make([]float64, numRows)
	t.lastUpdated = make([]time.Time, numRows)
	return t
}

func (t *TickerPercentageChange) GetHeader() string {
	return "% Change"
}

func (t *TickerPercentageChange) GetTickValue(tick kitemodels.Tick, stockIdx int) TickValue {
	prev := t.valueRegister[stockIdx]
	pChange := t.getPercentageChange(tick)
	if t.valueRegister[stockIdx] == 0 || t.valueRegister[stockIdx] != pChange {
		t.lastUpdated[stockIdx] = time.Now()
		t.valueRegister[stockIdx] = pChange
	}

	curr := t.valueRegister[stockIdx]
	var changeSymbol = "-"
	if tick.NetChange <= 0 {
		changeSymbol = "▼"
	} else {
		changeSymbol = "▲"
	}
	data := fmt.Sprintf("%6.2f %s", t.valueRegister[stockIdx], changeSymbol)
	return TickValue{
		TickerMovement: t.GetPriceChangeDirection(prev, curr, t.lastUpdated[stockIdx]),
		Data:           data,
	}
}

func (t *TickerPercentageChange) getPercentageChange(tick kitemodels.Tick) float64 {
	changeToday := tick.NetChange
	ltp := tick.LastPrice
	var originalPrice float64 = 0
	if changeToday <= 0 {
		originalPrice = ltp + (-1 * changeToday)
	} else {
		originalPrice = ltp - changeToday
	}
	return (tick.LastPrice - originalPrice) / originalPrice * 100
}
