package bybit_service

// ====================================
// Request Scope Models
// ====================================
// SymbolInterval defines the target symbol and time range.
type SymbolInterval struct {
	Symbol             string
	StartDateTimestamp int64
	EndDateTimestamp   int64
}

// CandlesResult stores candles and instrument metadata.
type CandlesResult struct {
	Category string `json:"category"`
	Symbol   string `json:"symbol"`
	CoinInfo *CoinInfo
	List     []Candle `json:"list"`
}

// Candle represents one OHLCV candle.
type Candle struct {
	StartTime  int64   `json:"startTime,string"` // Converted from string.
	OpenPrice  float64 `json:"openPrice,string"`
	HighPrice  float64 `json:"highPrice,string"`
	LowPrice   float64 `json:"lowPrice,string"`
	ClosePrice float64 `json:"closePrice,string"`
	Volume     float64 `json:"volume,string"`
	Turnover   float64 `json:"turnover,string"`

	Indicators *Indicators
	Errors     []string
}

// ====================================
// Indicator Storage Models
// ====================================
type Indicators struct {
	// Period -> ATR value
	ATR map[int]float64
	// Period -> EMA value
	EMA map[int]float64
	// Period -> RSI metrics
	RSI map[int]RsiIndicator
	// Period -> ADX metrics
	ADX map[int]AdxIndicator
	// PSAR configuration -> PSAR output
	PSAR map[PsarKey]PsarIndicator
	// (fast,slow,signal) -> MACD output
	MACD map[MacdKey]MacdIndicator
	// (kPeriod,dPeriod,slowing) -> stochastic output
	Stochastic map[StochasticKey]StochasticIndicator
	// (period,deviation) -> Bollinger output
	Bollinger map[BollingerKey]BollingerIndicator
	// Ichimoku output (single configuration)
	Ichimoku *IchimokuIndicator
	// Period -> VWMA value
	VWMA map[int]float64
}

// CoinInfo contains instrument-level metadata required by sizing.
type CoinInfo struct {
	LaunchTime          int64
	LaunchTimeFormatted string
	Ticker              float64
	MinAmount           float64
	MaxAmount           float64
}

// ====================================
// Indicator Value Types
// ====================================
type RsiIndicator struct {
	Value   float64
	EMA     float64 // Smoothed RSI with EMA.
	SMA     float64 // Smoothed RSI with SMA.
	Slope   float64 // Optional slope metric.
	Reverse float64 // Optional reversal/overbought-oversold signal.
}

type MacdKey struct {
	FastPeriod   int
	SlowPeriod   int
	SignalPeriod int
}

type MacdIndicator struct {
	MACD      float64
	Signal    float64
	Histogram float64
}

type StochasticKey struct {
	KPeriod int
	DPeriod int
	Slowing int
}
type StochasticIndicator struct {
	K      float64
	D      float64
	SlopeK float64
	SlopeD float64
	State  string // Overbought, Oversold, Neutral.
}

type BollingerKey struct {
	Period    int
	Deviation float64
}
type BollingerIndicator struct {
	SMA   float64
	Upper float64
	Lower float64
	State string
}

type IchimokuIndicator struct {
	Tenkan  float64 // Conversion line.
	Kijun   float64 // Base line.
	SenkouA float64 // Leading span A.
	SenkouB float64 // Leading span B.
	Chikou  float64 // Lagging span.
	Favor   string
}

type PsarKey struct {
	AccelStart     float64
	AccelIncrement float64
	AccelMax       float64
}
type PsarIndicator struct {
	SARValue float64
	Trend    string // Bullish or Bearish.
	Reversal bool
}

type AdxIndicator struct {
	ADX     float64
	PlusDI  float64
	MinusDI float64
}

// ====================================
// Bybit API Response Models
// ====================================
type BybitKlineResponse struct {
	Category string     `json:"category"`
	Symbol   string     `json:"symbol"`
	List     [][]string `json:"list"`
}

type BybitInstrumentsResponse struct {
	Category string `json:"category"`
	List     []struct {
		Symbol        string `json:"symbol"`
		PriceScale    string `json:"priceScale"`
		LotSizeFilter struct {
			MaxOrderQty string `json:"maxOrderQty"`
			MinOrderQty string `json:"minOrderQty"`
		} `json:"lotSizeFilter"`
	} `json:"list"`
}
