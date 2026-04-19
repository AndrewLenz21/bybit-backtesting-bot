package backtesting

import (
	bybit_service "cripty-bot/src/services/bybit"
	chart_image "cripty-bot/src/services/chart"
	"fmt"
	"time"
)

// ====================================
// Strategy Two (BT2)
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
func (b *BacktestParams) BT2_ObtainPositions() ([]*Position, float64, float64, error) {
	// ====================================
	// Trading Costs
	// ====================================
	makerFee := 0.02
	takerFee := 0.055

	// ====================================
	// Candle Initialization
	// ====================================
	candles_5m, candles_1h, candles_4h, err := b.initializeCandles_2()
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

	var isBullish bool
	var isBearish bool
	var isRangeBound bool
	var isHighVolatility bool
	var isLowVolatility bool
	var isBreakout bool

	// Warmup index to avoid early unstable periods.
	for i := 30; i < len(candles_5m.List); i++ {
		currCandle5m := candles_5m.List[i]
		prevCandle5m := candles_5m.List[i-1]

		// Multi-timeframe supports and resistances.
		support1h, resistance1h := bybit_service.FindSupportResistance(candles_1h.List, currCandle5m.StartTime, prevCandle5m, 30)
		support4h, resistance4h := bybit_service.FindSupportResistance(candles_4h.List, currCandle5m.StartTime, prevCandle5m, 30)

		// Monthly capital update (for compounding / periodic contribution behavior).
		final_capital, total_invest, lastMonth = b.updateMonthlyInterest(currCandle5m.StartTime, final_capital, total_invest, lastMonth)

		atr := prevCandle5m.Indicators.ATR[14]

		// Build operation zones and breakout context.
		support, zoneLower, zoneUpper, resistance, breakoutDetected, breakoutDirection, err := FindSupportAndResistance(
			prevCandle5m,
			support1h, resistance1h,
			support4h, resistance4h,
			atr,
		)
		if err != nil {
			fmt.Println(err)
			continue
		}

		if positionOpen {
			positionOpen, lastClosedIndex, position = handleOpenPosition(
				currCandle5m, position, &positions, &final_capital, takerFee, i,
			)
			if !positionOpen {
				renderPositionChart_2(position, candles_5m.List, support, resistance, support1h, resistance1h)
			}
			if lastClosedIndex < i {
				continue
			}
		}
		if lastClosedIndex != -1 && i <= lastClosedIndex+1 {
			continue
		}

		// ====================================
		// Market Classification
		// ====================================
		var detectedMarkets []MarketType

		// fmt.Println("/*==================================================================================================*/")
		// fmt.Println("[INFO] Current Candle Time:", time.UnixMilli(currCandle5m.StartTime).UTC().Format("02/01/2006 15:04"))

		isBullish = bybit_service.IsBullishMarket(candles_5m.List, currCandle5m.StartTime, 50, 15)
		isBearish = bybit_service.IsBearishMarket(candles_5m.List, currCandle5m.StartTime, 50, 15)
		isRangeBound = bybit_service.IsRangeBoundMarket(candles_5m.List, currCandle5m.StartTime, 50, 15)

		isHighVolatility = bybit_service.IsHighVolatilityMarket(candles_5m.List, currCandle5m.StartTime, 20)
		isLowVolatility = bybit_service.IsLowVolatilityMarket(candles_5m.List, currCandle5m.StartTime, 20)
		isBreakout = bybit_service.IsBreakoutMarket(candles_5m.List, currCandle5m.StartTime, 60, support, resistance)

		if isBullish {
			detectedMarkets = append(detectedMarkets, MarketBullish)
		}
		if isBearish {
			detectedMarkets = append(detectedMarkets, MarketBearish)
		}
		if isRangeBound {
			detectedMarkets = append(detectedMarkets, MarketRangeBound)
		}
		if isHighVolatility {
			detectedMarkets = append(detectedMarkets, MarketHighVolatility)
		}
		if isLowVolatility {
			detectedMarkets = append(detectedMarkets, MarketLowVolatility)
		}
		if isBreakout {
			detectedMarkets = append(detectedMarkets, MarketBreakout)
		}

		//fmt.Printf("[INFO] Detected Market Types: %v\n", detectedMarkets)

		// Validate operational zone and evaluate pullbacks.
		if zoneLower != 0 && zoneUpper != 0 && zoneLower < prevCandle5m.ClosePrice && zoneUpper > prevCandle5m.ClosePrice {
			pullbackLongDetected, entryPriceLong := isPullbackLong(currCandle5m, prevCandle5m, 0.5)

			if pullbackLongDetected && isBullish {
				takeProfit, stopLoss := calculateTPandSL_LONG(entryPriceLong, atr, support, resistance, candles_5m.List, i)
				position = createPosition("Long", entryPriceLong, stopLoss, takeProfit, i, currCandle5m.StartTime, final_capital, b.PositionValue, candles_5m.CoinInfo.MinAmount, makerFee, positionCounter)
				position.MarketType = detectedMarkets
				positionCounter++
				positionOpen = true

				positionOpen, lastClosedIndex, position = handleOpenPosition(
					currCandle5m, position, &positions, &final_capital, takerFee, i,
				)

				if !positionOpen {
					renderPositionChart_2(position, candles_5m.List, support, resistance, support1h, resistance1h)
					continue
				}
			}

			pullbackShortDetected, entryPriceShort := isPullbackShort(currCandle5m, prevCandle5m, 0.5)
			if pullbackShortDetected && isBearish {
				takeProfit, stopLoss := calculateTPandSL_SHORT(entryPriceShort, atr, support, resistance, candles_5m.List, i)
				position = createPosition("Short", entryPriceShort, stopLoss, takeProfit, i, currCandle5m.StartTime, final_capital, b.PositionValue, candles_5m.CoinInfo.MinAmount, makerFee, positionCounter)
				position.MarketType = detectedMarkets
				positionCounter++
				positionOpen = true

				positionOpen, lastClosedIndex, position = handleOpenPosition(
					currCandle5m, position, &positions, &final_capital, takerFee, i,
				)

				if !positionOpen {
					renderPositionChart_2(position, candles_5m.List, support, resistance, support1h, resistance1h)
					continue
				}
			}

		} else if breakoutDirection == "LONG" && breakoutDetected {
			// If a bullish breakout has incomplete levels, log guidance.
			fmt.Printf("[WARNING] Missing valid support or resistance levels at %s. Evaluate Bullish Market.\n",
				time.UnixMilli(currCandle5m.StartTime).UTC().Format("02/01/2006 15:04:05"))

		} else if breakoutDirection == "SHORT" && breakoutDetected {
			// If a bearish breakout has incomplete levels, log guidance.
			fmt.Printf("[WARNING] Missing valid support or resistance levels at %s. Evaluate Bearish Market.\n",
				time.UnixMilli(currCandle5m.StartTime).UTC().Format("02/01/2006 15:04:05"))

		} else {
			// No breakout and no valid zone to trade.
			continue
		}
	}

	return positions, final_capital, total_invest, nil
}

// ====================================
// Chart Rendering Helpers
// ====================================
func renderPositionChart_2(position *Position, candles []bybit_service.Candle, support, resistance, support1h, resistance1h float64) {
	startIndex := position.Time.CandleIndexStart - 60
	endIndex := position.Time.CandleIndexEnd + 100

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
		support,
		resistance,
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
// Strategy Two Parameters and Data Setup
// ====================================
func (b *BacktestParams) initializeCandles_2() (*bybit_service.CandlesResult, *bybit_service.CandlesResult, *bybit_service.CandlesResult, error) {
	// 5m candles carry entry and regime indicators.
	indicators_5m := []map[string]interface{}{
		{"type": "EMA", "period": 50},
		{"type": "EMA", "period": 200},
		{"type": "ADX", "period": 14},
		{"type": "ATR", "period": 14},
		{"type": "RSI", "period": 14, "smoothing": "EMA", "smoothingPeriod": 14},
	}
	interval_5m := bybit_service.ObtainInterval(b.Coin, b.StartTimestamp, b.EndTimestamp)
	candles_5m, err := interval_5m.GetCandlesWithIndicators("5", indicators_5m)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("failed to initialize 5m candles: %v", err)
	}

	// Warm-up lookback for higher timeframes.
	start_1h := b.StartTimestamp - (300 * 60 * 60 * 1000) // 1H
	start_4h := b.StartTimestamp - (600 * 60 * 60 * 1000) // 4H

	// 1h candles provide trend/support context.
	indicators_1h := []map[string]interface{}{
		{"type": "EMA", "period": 200},
		{"type": "ATR", "period": 14},
	}
	interval_1h := bybit_service.ObtainInterval(b.Coin, start_1h, b.EndTimestamp)
	candles_1h, err := interval_1h.GetCandlesWithIndicators("60", indicators_1h)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("failed to initialize 1h candles: %v", err)
	}
	// 4h candles provide broad structure levels.
	indicators_4h := []map[string]interface{}{
		{"type": "ATR", "period": 14},
	}
	interval_4h := bybit_service.ObtainInterval(b.Coin, start_4h, b.EndTimestamp)
	candles_4h, err := interval_4h.GetCandlesWithIndicators("240", indicators_4h)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("failed to initialize 4h candles: %v", err)
	}

	return candles_5m, candles_1h, candles_4h, nil
}

// ====================================
// Support/Resistance and Zone Logic
// ====================================
// FindSupportAndResistance calculates operation zones and breakout context.
func FindSupportAndResistance(
	prevCandle5m bybit_service.Candle,
	support1h, resistance1h, support4h, resistance4h, atr float64,
) (float64, float64, float64, float64, bool, string, error) {

	// Calculate operational zones with ATR distance.
	support, zoneLower, zoneUpper, resistance, err := CalculateOperationZonesWithATR(support1h, resistance1h, atr, 1.0)
	if err != nil {
		return 0, 0, 0, 0, false, "", fmt.Errorf("[ERROR] Operation zones not found: %v", err)
	}

	// Validate level ordering.
	if support >= resistance {
		return 0, 0, 0, 0, false, "", fmt.Errorf("[ERROR] Invalid support and resistance levels: support %.2f, resistance %.2f", support, resistance)
	}

	// Breakout output values.
	breakoutDetected := false
	breakoutDirection := ""

	// Detect breakout from the previous candle close.
	if prevCandle5m.ClosePrice > resistance {
		// Breakout above resistance (LONG).
		breakoutDetected = true
		breakoutDirection = "LONG"

		// Replace with 4h resistance when available.
		if resistance4h != 0 {
			resistance = resistance4h
			support, zoneLower, zoneUpper, resistance, err = CalculateOperationZonesWithATR(support, resistance4h, atr, 1.0)
			if err != nil {
				return 0, 0, 0, 0, false, "", fmt.Errorf("[ERROR] Failed to recalculate zones after breakout: %v", err)
			}

			// If 1h and 4h resistances are the same, clear the active resistance.
			if resistance1h == resistance4h {
				resistance = 0
			}
		} else {
			fmt.Println("[WARNING] No valid resistance found in 4H. Keeping original resistance.")
		}
	} else if prevCandle5m.ClosePrice < support {
		// Breakout below support (SHORT).
		breakoutDetected = true
		breakoutDirection = "SHORT"

		// Replace with 4h support when available.
		if support4h != 0 {
			support = support4h
			support, zoneLower, zoneUpper, resistance, err = CalculateOperationZonesWithATR(support4h, resistance, atr, 1.0)
			if err != nil {
				return 0, 0, 0, 0, false, "", fmt.Errorf("[ERROR] Failed to recalculate zones after breakout: %v", err)
			}

			// If 1h and 4h supports are the same, clear the active support.
			if support1h == support4h {
				support = 0
			}
		} else {
			fmt.Println("[WARNING] No valid support found in 4H. Keeping original support.")
		}
	}

	// Return final levels plus breakout direction.
	return support, zoneLower, zoneUpper, resistance, breakoutDetected, breakoutDirection, nil
}

// CalculateOperationZonesWithATR builds lower/upper operation zones from levels and ATR.
func CalculateOperationZonesWithATR(support, resistance, atr float64, atrMultiplier float64) (float64, float64, float64, float64, error) {
	// Validate that the range is sufficiently large.
	rango := resistance - support
	if rango < 2*atr {
		return 0, 0, 0, 0, fmt.Errorf("range too small: %.2f, ATR: %.2f", rango, atr)
	}

	// Compute operation zone bounds.
	zoneLower := support + atrMultiplier*atr    // Upper limit of the lower zone
	zoneUpper := resistance - atrMultiplier*atr // Lower limit of the upper zone

	return support, zoneLower, zoneUpper, resistance, nil
}

// ====================================
// Pullback Detection
// ====================================
// isPullbackLong detects a retracement to an ATR-based long entry level.
func isPullbackLong(currCandle, prevCandle bybit_service.Candle, atrThreshold float64) (bool, float64) {
	// ATR from previous candle.
	atr := prevCandle.Indicators.ATR[14]

	// ATR-based pullback level for long entry.
	priceRetracementLevel := prevCandle.ClosePrice - (atrThreshold * atr)

	if currCandle.LowPrice < priceRetracementLevel {
		return true, priceRetracementLevel
	}

	return false, 0.0
}

// isPullbackShort detects a retracement to an ATR-based short entry level.
func isPullbackShort(currCandle, prevCandle bybit_service.Candle, atrThreshold float64) (bool, float64) {
	atr := prevCandle.Indicators.ATR[14]

	// ATR-based pullback level for short entry.
	priceRetracementLevel := prevCandle.ClosePrice + (atrThreshold * atr)

	if currCandle.HighPrice > priceRetracementLevel {
		return true, priceRetracementLevel
	}

	return false, 0.0
}

// ====================================
// Risk/Reward Calculation (TP/SL)
// ====================================

func calculateTPandSL_LONG(entryPrice, atr, support, resistance float64, candles []bybit_service.Candle, currentIndex int) (float64, float64) {
	// 1) Stop-loss baseline from recent swing low.
	lookback := 6
	minLow := entryPrice

	for i := currentIndex - lookback; i < currentIndex-1; i++ {
		if i >= 0 && candles[i].LowPrice < minLow {
			minLow = candles[i].LowPrice
		}
	}

	// 2) ATR-based dynamic stop candidate.
	slATR := entryPrice - (atr * 1.5)

	// 3) Choose stop candidate (swing low, support, or ATR stop).
	stopLoss := minLow
	if support != 0 && support > minLow && support < entryPrice {
		stopLoss = support
	} else if slATR > minLow {
		stopLoss = slATR
	}

	// 4) Clamp stop distance into risk window (0.35% - 0.8%).
	minSL := entryPrice * 0.003
	maxSL := entryPrice * 0.007

	if entryPrice-stopLoss < minSL {
		stopLoss = entryPrice - minSL
	}

	if entryPrice-stopLoss > maxSL {
		stopLoss = entryPrice - maxSL
	}

	// 5) Take-profit from risk multiple, capped by resistance when applicable.
	takeProfit := entryPrice + (2.3 * (entryPrice - stopLoss))

	if resistance != 0 && resistance < takeProfit && resistance > entryPrice {
		takeProfit = resistance
	}

	return takeProfit, stopLoss
}

func calculateTPandSL_SHORT(entryPrice, atr, support, resistance float64, candles []bybit_service.Candle, currentIndex int) (float64, float64) {
	// 1) Stop-loss baseline from recent swing high.
	lookback := 6
	maxHigh := entryPrice

	for i := currentIndex - lookback; i < currentIndex-1; i++ {
		if i >= 0 && candles[i].HighPrice > maxHigh {
			maxHigh = candles[i].HighPrice
		}
	}

	// 2) ATR-based dynamic stop candidate.
	slATR := entryPrice + (atr * 1.5)

	// 3) Choose stop candidate (swing high, resistance, or ATR stop).
	stopLoss := maxHigh
	if resistance != 0 && resistance < maxHigh && resistance > entryPrice {
		stopLoss = resistance
	} else if slATR < maxHigh {
		stopLoss = slATR
	}

	// 4) Clamp stop distance into risk window (0.35% - 0.8%).
	minSL := entryPrice * 0.003
	maxSL := entryPrice * 0.007

	if stopLoss-entryPrice < minSL {
		stopLoss = entryPrice + minSL
	}

	if stopLoss-entryPrice > maxSL {
		stopLoss = entryPrice + maxSL
	}

	// 5) Take-profit from risk multiple, capped by support when applicable.
	takeProfit := entryPrice - (2.3 * (stopLoss - entryPrice))

	if support != 0 && support > takeProfit && support < entryPrice {
		takeProfit = support
	}

	return takeProfit, stopLoss
}
