package backtesting

import bybit_service "cripty-bot/src/services/bybit"

// ====================================
// Backtest Request/Response Models
// ====================================
type BacktestParams struct {
	Coin               string `json:"coin"`
	StartDate          string `json:"start_date"` // Expected format: dd/mm/yyyy
	StartTimestamp     int64
	EndDate            string `json:"end_date"` // Expected format: dd/mm/yyyy
	EndTimestamp       int64
	Leverage           float64 `json:"leverage"`
	Capital            float64 `json:"capital"`
	PositionValue      float64 `json:"position_value"`
	StopLoss           float64 `json:"stop_loss"`
	TakeProfit         float64 `json:"take_profit"`
	AtrPercentaje      float64 `json:"atr_percentaje"`
	AtrPercentajeLong  float64 `json:"atr_percentaje_long"`
	AtrPercentajeShort float64 `json:"atr_percentaje_short"`
	CompInterest       float64 `json:"comp_interest"`
}

type BacktestResult struct {
	StartDate          int64
	Readable_StartDate string
	EndDate            int64
	Readable_EndDate   string
	Initial_capital    float64
	Final_Capital      float64
	Profit             float64
	APR                float64
	MaxDrawdownPercent float64
	MaxGainPercent     float64
}

// ====================================
// Position Domain Types
// ====================================
type PositionType string

const (
	PositionLong  PositionType = "Long"
	PositionShort PositionType = "Short"
)

type OrderStatus string

const (
	OrderPending   OrderStatus = "Pending"   // Order is waiting for fill/close.
	OrderExecuted  OrderStatus = "Executed"  // Order was executed.
	OrderCancelled OrderStatus = "Cancelled" // Order was cancelled.
)

type MarketType string

const (
	MarketBullish        MarketType = "Bullish"
	MarketBearish        MarketType = "Bearish"
	MarketRangeBound     MarketType = "RangeBound"
	MarketHighVolatility MarketType = "HighVolatility"
	MarketLowVolatility  MarketType = "LowVolatility"
	MarketConsolidation  MarketType = "Consolidation"
	MarketBreakout       MarketType = "Breakout"
	MarketReversal       MarketType = "Reversal"
	MarketManipulated    MarketType = "Manipulated"
)

// ====================================
// Position Data Structures
// ====================================
type PriceInfo struct {
	EntryPrice      float64 // Position entry price.
	TakeProfit      float64 // Take-profit target price.
	StopLoss        float64 // Stop-loss protection price.
	SLPercentage    float64 // Stop-loss distance (% from entry).
	TPPercentage    float64 // Take-profit distance (% from entry).
	RiskRewardRatio float64 // TP/SL ratio.
}

type AccountMetrics struct {
	AccountValue float64 // Account equity snapshot after updates.
	Profit       float64 // Realized PnL for the position.
}

type TimeInfo struct {
	CandleIndexStart  int    // Index of candle where the position starts.
	CandleIndexEnd    int    // Index of candle where the position ends.
	StartTimestamp    int64  // Unix milliseconds for opening candle.
	ReadableStartTime string // Human-readable open time.
	EndTimestamp      int64  // Unix milliseconds for closing candle.
	ReadableEndTime   string // Human-readable close time.
}

type Position struct {
	PositionNumber     int
	Type               PositionType          // Long or Short.
	Price              PriceInfo             // Price targets and risk metrics.
	Value              float64               // Notional value of the position.
	Contracts          float64               // Contract amount.
	OrderStatus        OrderStatus           // Execution state.
	Time               TimeInfo              // Time metadata.
	AccountMetrics     AccountMetrics        // Equity and realized PnL data.
	CandleConfirmation *bybit_service.Candle // Optional confirmation candle data.
	LimitOrder         bool                  // Whether the entry is a limit order.
	MarketType         []MarketType          // Market regimes detected at entry.
}
