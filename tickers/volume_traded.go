package tickers

import (
	"fmt"
	"time"

	kitemodels "github.com/zerodha/gokiteconnect/v4/models"
)

/*
Volume Traded
*/
type TickerVolumeTraded struct {
	BaseTicker[uint32]
}

func NewTickerVolumeTraded(numRows int) *TickerVolumeTraded {
	t := &TickerVolumeTraded{}
	t.isInitialized = true
	t.valueRegister = make([]uint32, numRows)
	t.lastUpdated = make([]time.Time, numRows)
	return t
}

func (t *TickerVolumeTraded) GetHeader() string {
	return "Volume Traded"
}

func (t *TickerVolumeTraded) GetTickValue(tick kitemodels.Tick, stockIdx int) TickValue {
	prev := t.valueRegister[stockIdx]
	if t.valueRegister[stockIdx] == 0 || t.valueRegister[stockIdx] != tick.VolumeTraded {
		t.lastUpdated[stockIdx] = time.Now()
		t.valueRegister[stockIdx] = tick.VolumeTraded
	}

	curr := t.valueRegister[stockIdx]
	return TickValue{
		TickerMovement: t.GetPriceChangeDirection(prev, curr, t.lastUpdated[stockIdx]),
		Data:           fmt.Sprintf("%d", curr),
	}
}
