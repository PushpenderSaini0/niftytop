package main

import (
	"log/slog"
	"niftytop/tickers"
	"os"

	"github.com/gdamore/tcell/v2"
	"github.com/rivo/tview"
	kitemodels "github.com/zerodha/gokiteconnect/v4/models"
	kiteticker "github.com/zerodha/gokiteconnect/v4/ticker"
)

// CONFIG //
var (
	KITE_API_KEY      = GetEnv("KITE_API_KEY", "hardcode_your_key_here")
	KITE_ACCESS_TOKEN = GetEnv("KITE_ACCESS_TOKEN", "hardcode_your_access_token_here")

	TableHeaderTextColor      = tcell.ColorYellow
	TableHeaderBgColor        = tcell.ColorBlack
	PriceChangeToTextColorMap = map[tickers.TickerMovementType]tcell.Color{
		tickers.TickerMoveDown:   tcell.ColorWhite,
		tickers.TickerMoveStable: tcell.ColorWhite,
		tickers.TickerMoveUp:     tcell.ColorWhite,
	}
	PriceChangeToBgColorMap = map[tickers.TickerMovementType]tcell.Color{
		tickers.TickerMoveDown:   tcell.ColorDarkRed,
		tickers.TickerMoveStable: tcell.ColorBlack,
		tickers.TickerMoveUp:     tcell.ColorDarkBlue,
	}
)

// Permade list to select from or make your own
var Nifty50Raw = Nifty500Raw[0 : 50+1]
var Nifty100Raw = Nifty500Raw[0 : 100+1]
var Nifty200Raw = Nifty500Raw[0 : 200+1]
var Nifty300Raw = Nifty500Raw[0 : 300+1]
var Nifty400Raw = Nifty500Raw[0 : 400+1]

var SelectedMarketWatchRaw = Nifty50Raw // Change here to select different market watch

// Add remove or reorder tickers
var TickProviders = []tickers.TickValueProvider{
	tickers.NewTickerTradingSymbol(len(SelectedMarketWatchSymbolsList), SelectedMarketWatchSymbolsList),
	tickers.NewTickerPercentageChange(len(SelectedMarketWatchSymbolsList)),
	tickers.NewTickerNetChange(len(SelectedMarketWatchSymbolsList)),
	tickers.NewTickerLTP(len(SelectedMarketWatchSymbolsList)),
	tickers.NewTickerBidPrice(len(SelectedMarketWatchSymbolsList)),
	tickers.NewTickerBidQuantity(len(SelectedMarketWatchSymbolsList)),
	tickers.NewTickerAskPrice(len(SelectedMarketWatchSymbolsList)),
	tickers.NewTickerAskQuantity(len(SelectedMarketWatchSymbolsList)),
	tickers.NewTickerSpread(len(SelectedMarketWatchSymbolsList)),
	tickers.NewTickerAveragePrice(len(SelectedMarketWatchSymbolsList)),
	tickers.NewTickerVolumeTraded(len(SelectedMarketWatchSymbolsList)),
	// tickers.NewTickerOpen(len(SelectedMarketWatchSymbolsList)),
	tickers.NewTickerHigh(len(SelectedMarketWatchSymbolsList)),
	tickers.NewTickerLow(len(SelectedMarketWatchSymbolsList)),
	// tickers.NewTickerClose(len(SelectedMarketWatchSymbolsList)),
}

// CONFIG END //

var (
	kiteTicker    *kiteticker.Ticker
	terminalApp   *tview.Application
	terminalTable *tview.Table
)

func main() {
	for _, tickProvider := range TickProviders {
		if !tickProvider.IsInitialized() {
			slog.Error("TickProvider not initialized", "provider", tickProvider.GetHeader())
			os.Exit(1)
		}
	}
	go initKiteTicker()
	initTerminal()
}

func initKiteTicker() {
	kiteTicker = kiteticker.New(KITE_API_KEY, KITE_ACCESS_TOKEN)
	kiteTicker.OnConnect(getOnConnect(SelectedMarketWatchTokensList))
	kiteTicker.OnTick(onTick)
	kiteTicker.OnError(onError)
	kiteTicker.Serve()
}

func initTerminal() {
	terminalApp = tview.NewApplication()
	terminalTable = tview.NewTable().SetFixed(1, 1).SetSelectable(true, false)

	for col, tickProvider := range TickProviders {
		cell := tview.NewTableCell(tickProvider.GetHeader()).SetTextColor(TableHeaderTextColor).SetBackgroundColor(TableHeaderBgColor).SetAlign(tview.AlignCenter)
		cell.SetExpansion(1).SetSelectable(false).SetAttributes(tcell.AttrBold)
		terminalTable.SetCell(0, col, cell)
	}

	for row := range SelectedMarketWatchEnabled {
		for col, tickProvider := range TickProviders {
			tickProvider.SetTableCol(col)
			var textAlign = tview.AlignCenter
			if col == 0 {
				textAlign = tview.AlignLeft
			}
			cell := tview.NewTableCell("*").SetAlign(textAlign).SetExpansion(1)
			terminalTable.SetCell(row+1, col, cell)
		}
	}

	terminalTable.SetBorder(true).SetTitle("[ Nifty 50 ]")
	if err := terminalApp.SetRoot(terminalTable, true).EnableMouse(false).Run(); err != nil {
		panic(err)
	}
}

func onError(err error) {
	slog.Error("Ticker error", "err", err)
}

func getOnConnect(tokens []uint32) func() {
	return func() {
		err := kiteTicker.Subscribe(tokens)
		if err != nil {
			slog.Error("Ticker subscribe error", "err", err)
		}
		// Set subscription mode for given list of tokens
		err = kiteTicker.SetMode(kiteticker.ModeFull, tokens)
		if err != nil {
			slog.Error("Ticker set mode error", "err", err)
		}
	}
}

func onTick(tick kitemodels.Tick) {
	row := SelectedMarketWatchTokenToIdxMap[tick.InstrumentToken] + 1 // skipHeader
	for _, tickProvider := range TickProviders {
		col := tickProvider.GetTableCol()
		cell := terminalTable.GetCell(row, col)
		tickValue := tickProvider.GetTickValue(tick, row-1)
		cell.SetText(tickValue.Data)
		if tickValue.TickerMovement != tickers.TickerMoveNochange { // don't change color if there is no change
			cell.SetTextColor(PriceChangeToTextColorMap[tickValue.TickerMovement])
			cell.SetBackgroundColor(PriceChangeToBgColorMap[tickValue.TickerMovement])
		}
	}
	terminalApp.Draw()
}

func GetEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

var SelectedMarketWatchEnabled = func() []Stock {
	enabled := make([]Stock, 0)
	var idx = 0
	for _, stock := range SelectedMarketWatchRaw {
		if stock.Enable {
			stock.StockOffset = idx
			idx++
			enabled = append(enabled, stock)
		}
	}
	return enabled
}()
var SelectedMarketWatchSymbolsList = func() []string {
	symbols := make([]string, 0)
	for _, stock := range SelectedMarketWatchEnabled {
		symbols = append(symbols, stock.TradingSymbol)
	}
	return symbols
}()
var SelectedMarketWatchTokensList = func() []uint32 {
	tokens := make([]uint32, 0)
	for _, stock := range SelectedMarketWatchEnabled {
		tokens = append(tokens, stock.InstrumentTokenNSE)
	}
	return tokens
}()
var SelectedMarketWatchTokenToIdxMap = func() map[uint32]int {
	m := make(map[uint32]int)
	for i, token := range SelectedMarketWatchTokensList {
		m[token] = i
	}
	return m
}()
