package tickers

import (
	"cmp"
	"time"

	kitemodels "github.com/zerodha/gokiteconnect/v4/models"
)

// CONFIG //
var PriceChangeStaticTimeout = 5 * time.Second // Duration after which price change is considered static (no change)

type TickerMovementType int

const (
	TickerMoveDown     TickerMovementType = -1
	TickerMoveNochange TickerMovementType = 0 // No change in price since last tick
	TickerMoveUp       TickerMovementType = 1
	TickerMoveStable   TickerMovementType = 2 // No change in price since last timeout
)

type TickValue struct {
	TickerMovement TickerMovementType
	Data           string
}

type TickValueProvider interface {
	IsInitialized() bool                                  // verify ticker was initialized correctly
	GetTickValue(tick kitemodels.Tick, idx int) TickValue // (kite_tick) -> [Ticker] -> TickValue
	GetHeader() string                                    // Text on table header

	GetTableCol() int            // To track where the column is in the table
	SetTableCol(tableColIdx int) // To track where the column is in the table
}

// BaseTicker
type BaseTicker[T cmp.Ordered] struct {
	isInitialized bool
	tableColIdx   int
	valueRegister []T
	lastUpdated   []time.Time
}

func (t *BaseTicker[T]) SetTableCol(tableColIdx int) {
	t.tableColIdx = tableColIdx
}

func (t *BaseTicker[T]) GetTableCol() int {
	return t.tableColIdx
}

func (t *BaseTicker[T]) IsInitialized() bool {
	return t.isInitialized
}

func (t *BaseTicker[T]) GetPriceChangeDirection(prev T, curr T, prevUpdatedTime time.Time) TickerMovementType {
	if time.Since(prevUpdatedTime) > PriceChangeStaticTimeout {
		return TickerMoveStable
	}
	if curr > prev {
		return TickerMoveUp
	} else if curr < prev {
		return TickerMoveDown
	}
	return TickerMoveNochange
}
