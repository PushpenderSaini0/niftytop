package tickers

import (
	"fmt"
	"time"

	kitemodels "github.com/zerodha/gokiteconnect/v4/models"
)

/*
Trading Symbol

Display the name of the trading symbol
*/
type TickerTradingSymbol struct {
	BaseTicker[string]
	tradingSymbolsList []string
}

func NewTickerTradingSymbol(numRows int, tradingSymbolsList []string) *TickerTradingSymbol {
	t := &TickerTradingSymbol{}
	t.isInitialized = true
	t.valueRegister = make([]string, numRows) // use as cache
	t.lastUpdated = make([]time.Time, numRows)
	t.tradingSymbolsList = tradingSymbolsList
	return t
}

func (t *TickerTradingSymbol) GetHeader() string {
	return "Trading Symbol"
}

func (t *TickerTradingSymbol) GetTickValue(tick kitemodels.Tick, idx int) TickValue {
	if t.valueRegister[idx] == "" {
		t.valueRegister[idx] = fmt.Sprintf(" [%2d] %s", idx, t.tradingSymbolsList[idx])
	}
	return TickValue{TickerMovement: TickerMoveNochange, Data: t.valueRegister[idx]}
}
