package backtesting

import (
	bybit_service "cripty-bot/src/services/bybit"
	chart_image "cripty-bot/src/services/chart"
	"fmt"
	"time"
)

// ====================================
// Strategy One (BT1)
// ====================================
// Example indicator configuration:
//
//	indicators := []map[string]interface{}{
//		{"type": "ATR", "period": 20},
//		{"type": "EMA", "period": 50},
//		{"type": "EMA", "period": 200},
//		{"type": "RSI", "period": 14, "smoothing": "EMA", "smoothingPeriod": 10},
//		{"type": "MACD", "fastPeriod": 10, "slowPeriod": 20, "signalPeriod": 5},
//		{"type": "Bollinger", "period": 20, "k": 2.5},
//		{"type": "Ichimoku"},
//		{"type": "ADX", "period": 14},
//	}
func (b *BacktestParams) BT1_ObtainPositions() ([]*Position, float64, float64, error) {
	// ====================================
	// Trading Costs
	// ====================================
	makerFee := 0.02
	takerFee := 0.055

	// ====================================
	// Candle Initialization
	// ====================================
	candles_5m, candles_15m, candles_1h, err := b.initializeCandles_1()
	if err != nil {
		return nil, 0, 0, err
	}

	// ====================================
	// Backtest Runtime State
	// ====================================
	final_capital, total_invest := b.Capital, b.Capital
	lastMonth := time.UnixMilli(candles_5m.List[0].StartTime).UTC().Month()
	positionOpen := false
	lastClosedIndex := -1
	positionCounter := 1

	// ====================================
	// Strategy Execution Loop
	// ====================================
	positions := []*Position{}
	position := &Position{}

	for i := 2; i < len(candles_5m.List); i++ {
		currCandle5m := candles_5m.List[i]
		prevCandle5m := candles_5m.List[i-1]

		// Monthly capital update (for compounding / periodic contribution behavior).
		final_capital, total_invest, lastMonth = b.updateMonthlyInterest(currCandle5m.StartTime, final_capital, total_invest, lastMonth)

		// Multi-timeframe levels used as context for entries and exits.
		support15m, resistance15m := bybit_service.FindSupportResistance(candles_15m.List, currCandle5m.StartTime, prevCandle5m, 40)
		support1h, resistance1h := bybit_service.FindSupportResistance(candles_1h.List, currCandle5m.StartTime, prevCandle5m, 30)

		// First resolve already-open positions before evaluating new entries.
		if positionOpen {
			positionOpen, lastClosedIndex, position = handleOpenPosition(
				currCandle5m, position, &positions, &final_capital, takerFee, i,
			)

			if !positionOpen {
				renderPositionChart_1(position, candles_5m.List, support15m, resistance15m, support1h, resistance1h)
			}

			if lastClosedIndex < i {
				continue
			}
		}

		if lastClosedIndex != -1 && i <= lastClosedIndex+1 {
			continue
		}

		ema50_15m := bybit_service.GetEMA(candles_15m.List, currCandle5m.StartTime, 50)

		// Indicator values are precomputed from fetched candles.
		ema20 := prevCandle5m.Indicators.EMA[20]
		atr := prevCandle5m.Indicators.ATR[14]
		rsi := prevCandle5m.Indicators.RSI[14]
		volume := prevCandle5m.Volume
		avgVolume := bybit_service.AverageVolume(candles_5m.List, i, 10)

		// Market bias from higher/lower EMA alignment.
		marketTrend := ""
		if prevCandle5m.ClosePrice > ema50_15m && prevCandle5m.ClosePrice > ema20 {
			marketTrend = "Bullish"
		} else if prevCandle5m.ClosePrice < ema50_15m && prevCandle5m.ClosePrice < ema20 {
			marketTrend = "Bearish"
		}

		// ====================================
		// Long Entry
		// ====================================
		if marketTrend == "Bullish" && shouldEnterLong_1(prevCandle5m, currCandle5m, support15m, resistance15m, support1h, resistance1h, ema20, atr, rsi.Value, volume, avgVolume) {
			takeProfit := calculateTakeProfit_1(prevCandle5m.ClosePrice, atr, resistance1h, "Long")
			stopLoss := calculateStopLoss_1(prevCandle5m.ClosePrice, atr, support1h, "Long")

			position = createPosition("Long", prevCandle5m.ClosePrice, stopLoss, takeProfit, i, currCandle5m.StartTime, final_capital, b.PositionValue, candles_5m.CoinInfo.MinAmount, makerFee, positionCounter)
			positionCounter++
			positionOpen = true

			// Control the case where entry and exit happen in the same candle.
			positionOpen, lastClosedIndex, position = handleOpenPosition(
				currCandle5m, position, &positions, &final_capital, takerFee, i,
			)

			if !positionOpen {
				renderPositionChart_1(position, candles_5m.List, support15m, resistance15m, support1h, resistance1h)
				continue
			}
		}

		// ====================================
		// Short Entry
		// ====================================
		if marketTrend == "Bearish" && shouldEnterShort_1(prevCandle5m, currCandle5m, support15m, resistance15m, support1h, resistance1h, ema20, atr, rsi.Value, volume, avgVolume) {
			takeProfit := calculateTakeProfit_1(prevCandle5m.ClosePrice, atr, support1h, "Short")
			stopLoss := calculateStopLoss_1(prevCandle5m.ClosePrice, atr, resistance1h, "Short")

			position = createPosition("Short", prevCandle5m.ClosePrice, stopLoss, takeProfit, i, currCandle5m.StartTime, final_capital, b.PositionValue, candles_5m.CoinInfo.MinAmount, makerFee, positionCounter)
			positionCounter++
			positionOpen = true

			// Control the case where entry and exit happen in the same candle.
			positionOpen, lastClosedIndex, position = handleOpenPosition(
				currCandle5m, position, &positions, &final_capital, takerFee, i,
			)

			if !positionOpen {
				renderPositionChart_1(position, candles_5m.List, support15m, resistance15m, support1h, resistance1h)
				continue
			}
		}
	}

	return positions, final_capital, total_invest, nil
}

// ====================================
// Chart Rendering Helpers
// ====================================
func renderPositionChart_1(position *Position, candles []bybit_service.Candle, support15m, resistance15m, support1h, resistance1h float64) {
	startIndex := position.Time.CandleIndexStart - 150
	endIndex := position.Time.CandleIndexEnd + 220

	if startIndex < 0 {
		startIndex = 0
	}
	if endIndex >= len(candles) {
		endIndex = len(candles) - 1
	}

	candlesForChart := candles[startIndex : endIndex+1]

	err := chart_image.GenerateKLineChart(
		candlesForChart,
		string(position.Type),
		position.Price.EntryPrice,
		position.Price.TakeProfit,
		position.Price.StopLoss,
		position.Time.ReadableStartTime,
		support15m,
		resistance15m,
		support1h,
		resistance1h,
		"src/excel_result/charts_images",
		position.PositionNumber,
	)
	if err != nil {
		fmt.Printf("Error creating chart image: %v\n", err)
	}
}

// ====================================
// Strategy One Parameters and Data Setup
// ====================================
func (b *BacktestParams) initializeCandles_1() (*bybit_service.CandlesResult, *bybit_service.CandlesResult, *bybit_service.CandlesResult, error) {
	// 5m candles carry the main entry indicators.
	indicators_5m := []map[string]interface{}{
		{"type": "EMA", "period": 20},
		{"type": "ATR", "period": 14},
		{"type": "RSI", "period": 14, "smoothing": "EMA", "smoothingPeriod": 10},
	}
	interval_5m := bybit_service.ObtainInterval(b.Coin, b.StartTimestamp, b.EndTimestamp)
	candles_5m, err := interval_5m.GetCandlesWithIndicators("5", indicators_5m)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("failed to initialize 5m candles: %v", err)
	}

	// Warm-up lookback for higher timeframes.
	start_15m := b.StartTimestamp - (48 * 60 * 60 * 1000) // 2 days before
	start_1h := b.StartTimestamp - (48 * 60 * 60 * 1000)  // 2 days before

	// 15m candles provide trend EMA(50) context.
	indicators_15m := []map[string]interface{}{
		{"type": "EMA", "period": 50},
	}
	interval_15m := bybit_service.ObtainInterval(b.Coin, start_15m, b.EndTimestamp)
	candles_15m, err := interval_15m.GetCandlesWithIndicators("15", indicators_15m)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("failed to initialize 15m candles: %v", err)
	}

	// 1h candles are used for support/resistance structure.
	indicators_1h := []map[string]interface{}{}
	interval_1h := bybit_service.ObtainInterval(b.Coin, start_1h, b.EndTimestamp)
	candles_1h, err := interval_1h.GetCandlesWithIndicators("60", indicators_1h)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("failed to initialize 1h candles: %v", err)
	}

	return candles_5m, candles_15m, candles_1h, nil
}

func shouldEnterLong_1(prevCandle, currCandle bybit_service.Candle, support15m, resistance15m, support1h, resistance1h, ema20, atr, rsi, volume float64, avgVolume float64) bool {
	condition := prevCandle.ClosePrice > ema20 && // Micro-trend confirmation.
		prevCandle.ClosePrice > support15m+(0.3*atr) && // Price not too deep near 15m support.
		prevCandle.ClosePrice > support1h+(0.3*atr) && // Price not too deep near 1h support.
		prevCandle.ClosePrice < resistance15m-(0.3*atr) && // Avoid entries too close to 15m resistance.
		rsi > 30 && rsi < 50 && // Favorable RSI zone for long continuation.
		volume > avgVolume && // Participation confirmation.
		currCandle.LowPrice < currCandle.OpenPrice // Rejection signal.

	return condition
}

func shouldEnterShort_1(prevCandle, currCandle bybit_service.Candle, support15m, resistance15m, support1h, resistance1h, ema20, atr, rsi, volume float64, avgVolume float64) bool {
	condition := prevCandle.ClosePrice < ema20 && // Micro-trend confirmation.
		prevCandle.ClosePrice < resistance15m-(0.3*atr) && // Price not too extended near 15m resistance.
		prevCandle.ClosePrice < resistance1h-(0.3*atr) && // Price not too extended near 1h resistance.
		prevCandle.ClosePrice > support15m+(0.3*atr) && // Avoid entries too close to 15m support.
		rsi > 50 && rsi < 70 && // Favorable RSI zone for short continuation.
		volume > avgVolume && // Participation confirmation.
		currCandle.HighPrice > currCandle.OpenPrice // Rejection signal.

	return condition
}
