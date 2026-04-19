package bybit_service

import (
	"fmt"
)

// ====================================
// Market Regime Detection
// ====================================
func IsBullishMarket(candles []Candle, currentTime int64, lookback int, volume_lookback int) bool {
	// 1) Select lookback candles.
	selectedCandles, valid := trimCandles(candles, currentTime, lookback)
	if !valid || len(selectedCandles) < 10 {
		fmt.Println("Error: Not enough candles for bullish market analysis.")
		return false
	}

	firstCandle := selectedCandles[0] // First candle in the lookback period
	lastCandle := selectedCandles[len(selectedCandles)-1]

	// 2) Initialize bullish conditions.
	movingAveragesBullish := true // EMA 50 > EMA 200
	RSICondition := true          // RSI > 50
	RSIEMABullish := true         // EMA of RSI confirms bullish strength
	RSISlopeBullish := true       // RSI slope is positive
	EMASlopeBullish := true       // EMA 50 slope is positive
	EMAChangeBullish := true      // EMA 50 increased significantly

	// 3) EMA alignment.
	if lastCandle.Indicators.EMA[50] < lastCandle.Indicators.EMA[200] {
		movingAveragesBullish = false
	}

	// 4) RSI level filter.
	if lastCandle.Indicators.RSI[14].Value < 50 {
		RSICondition = false
	}

	// 5. Check if RSI EMA trend is increasing and above threshold
	// fmt.Printf("[DEBUG] RSI EMA - First Candle: %.2f, Last Candle: %.2f \n", firstCandle.Indicators.RSI[14].EMA, lastCandle.Indicators.RSI[14].EMA)
	// if firstCandle.Indicators.RSI[14].EMA >= 50 || lastCandle.Indicators.RSI[14].EMA < 50 {
	// 	RSIEMABullish = false
	// }

	// 5) RSI slope filter.
	if len(selectedCandles) >= 10 {
		rsiSlope := calculateRSISlope(selectedCandles, 14, lookback)
		//fmt.Printf("[DEBUG] RSI Slope: %.4f\n", rsiSlope)
		if rsiSlope <= 0.12 { // Ensuring RSI slope is significantly positive
			RSISlopeBullish = false
		}
	}

	// 6) EMA slope filter.
	emaSlope := calculateEMASlope(selectedCandles, 50, lookback)
	//fmt.Printf("[DEBUG] EMA 50 Slope: %.8f\n", emaSlope)
	if emaSlope <= 0.00001 { // Threshold to ensure a strong bullish trend
		EMASlopeBullish = false
	}

	// 7) Relative EMA change filter over lookback window.
	emaFirst := firstCandle.Indicators.EMA[50]
	emaLast := lastCandle.Indicators.EMA[50]
	// Calculate the percentage change in EMA 50
	emaChange := (emaLast - emaFirst) / emaFirst

	// Debug print: Show the EMA values and the calculated change
	//fmt.Printf("[DEBUG] EMA First: %.2f, EMA Last: %.2f, EMA Change: %.6f\n", emaFirst, emaLast, emaChange)

	// Ensure at least +0.18% increase
	if emaFirst == 0 || emaChange < 0.0018 {
		EMAChangeBullish = false
	}

	// 9. Debug missing bullish conditions
	// if !(movingAveragesBullish && RSICondition && RSIEMABullish && RSISlopeBullish && EMASlopeBullish && EMAChangeBullish) {
	// 	fmt.Printf("[INFO] Missing Bullish Conditions:\n EMA_Bullish=%v, RSI>50=%v,\n RSI_EMA_Trend=%v, RSI_Slope_Positive=%v, EMA_50_Slope=%v, EMA_Change=%v\n",
	// 		movingAveragesBullish, RSICondition, RSIEMABullish, RSISlopeBullish, EMASlopeBullish, EMAChangeBullish)
	// }

	// 8) Final regime decision.
	return movingAveragesBullish && RSICondition && RSIEMABullish && RSISlopeBullish && EMASlopeBullish && EMAChangeBullish
}

func IsBearishMarket(candles []Candle, currentTime int64, lookback int, volume_lookback int) bool {
	// 1) Select lookback candles.
	selectedCandles, valid := trimCandles(candles, currentTime, lookback)
	if !valid || len(selectedCandles) < 10 {
		fmt.Println("Error: Not enough candles for bearish market analysis.")
		return false
	}
	firstCandle := selectedCandles[0] // First candle in the lookback period
	lastCandle := selectedCandles[len(selectedCandles)-1]

	// 2) Initialize bearish conditions.
	movingAveragesBearish := true // EMA 50 < EMA 200
	RSICondition := true          // RSI < 50
	RSIEMABearish := true         // EMA of RSI confirms bearish strength
	RSISlopeBearish := true       // RSI slope is negative
	EMASlopeBearish := true       // EMA 50 slope is negative
	EMAChangeBearish := true      // EMA 50 decreased significantly

	// 3) EMA alignment.
	if lastCandle.Indicators.EMA[50] >= lastCandle.Indicators.EMA[200] {
		movingAveragesBearish = false
	}

	// 4) RSI level filter.
	if lastCandle.Indicators.RSI[14].Value >= 50 {
		RSICondition = false
	}

	// 5. Check if RSI EMA trend is decreasing and below threshold
	// if firstCandle.Indicators.RSI[14].EMA <= 50 || lastCandle.Indicators.RSI[14].EMA > 50 {
	// 	RSIEMABearish = false
	// }

	// 5) RSI slope filter.
	if len(selectedCandles) >= 10 {
		rsiSlope := calculateRSISlope(selectedCandles, 14, lookback)
		if rsiSlope >= -0.12 {
			RSISlopeBearish = false
		}
	}

	// 6) EMA slope filter.
	emaSlope := calculateEMASlope(selectedCandles, 50, lookback)
	if emaSlope >= -0.00001 {
		EMASlopeBearish = false
	}

	// 7) Relative EMA change filter over lookback window.
	emaFirst := firstCandle.Indicators.EMA[50]
	emaLast := lastCandle.Indicators.EMA[50]

	// Calculate the percentage change in EMA 50
	emaChange := (emaFirst - emaLast) / emaFirst

	//Debug print: Show the EMA values and the calculated change
	//fmt.Printf("[DEBUG] EMA First: %.2f, EMA Last: %.2f, EMA Change: %.6f\n", emaFirst, emaLast, emaChange)

	// Ensure at least -0.18% decrease
	if emaFirst == 0 || emaChange < 0.0018 {
		EMAChangeBearish = false
	}

	// 9. Debug missing bearish conditions
	// if !(movingAveragesBearish && RSICondition && RSIEMABearish && RSISlopeBearish && EMASlopeBearish && EMAChangeBearish) {
	// 	fmt.Printf("[INFO] Missing Bearish Conditions:\n EMA_Bearish=%v, RSI<50=%v,\n RSI_EMA_Trend=%v, RSI_Slope_Negative=%v, EMA_50_Slope=%v, EMA_Change=%v\n",
	// 		movingAveragesBearish, RSICondition, RSIEMABearish, RSISlopeBearish, EMASlopeBearish, EMAChangeBearish)
	// }

	// 8) Final regime decision.
	return movingAveragesBearish && RSICondition && RSIEMABearish && RSISlopeBearish && EMASlopeBearish && EMAChangeBearish
}

func IsRangeBoundMarket(candles []Candle, currentTime int64, lookback int, atr_lookback int) bool {
	// 1) Select lookback candles.
	selectedCandles, valid := trimCandles(candles, currentTime, lookback)
	if !valid || len(selectedCandles) < 5 {
		fmt.Println("Error: Not enough candles for range bound analysis.")
		return false
	}

	// 2) Initialize range-bound conditions.
	lowVolatility := true    // ATR low
	RSICondition := true     // RSI in range (40-60) (averaged over lookback)
	RSISlopeNeutral := true  // RSI slope close to zero
	RSILastCondition := true // RSI of the last candle in range (30-70)
	EMASlopeNeutral := true  // EMA 50 slope close to zero (over 5 candles)

	// 3. Check if ATR indicates low volatility
	lastCandle := selectedCandles[len(selectedCandles)-1]
	// atr := lastCandle.Indicators.ATR[14]
	// atrAvg := AverageATR(candles, len(selectedCandles)-1, atr_lookback)

	// if atr > 1.2*atrAvg {
	// 	lowVolatility = false
	// }

	// 3) Average RSI should stay near the center range.
	var sumRSI float64
	for _, candle := range selectedCandles {
		sumRSI += candle.Indicators.RSI[14].EMA
	}
	avgRSI := sumRSI / float64(len(selectedCandles))

	if avgRSI < 40 || avgRSI > 60 {
		RSICondition = false
	}

	// 4) RSI slope close to zero avoids directional trends.
	rsiSlope := calculateRSISlope(selectedCandles, 14, lookback)
	if rsiSlope < -0.12 || rsiSlope > 0.12 {
		RSISlopeNeutral = false
	}

	// 5) Last RSI should remain neutral.
	rsiLast := lastCandle.Indicators.RSI[14].Value
	if rsiLast < 30 || rsiLast > 70 {
		RSILastCondition = false
	}

	// 6) EMA slope close to zero.
	emaSlope := calculateEMASlope(selectedCandles, 50, 5) // Lookback reducido a 5 velas
	if emaSlope < -0.00004 || emaSlope > 0.00004 {
		EMASlopeNeutral = false
	}

	// 8. Debug print values
	//fmt.Printf("[DEBUG] RSI Avg: %.2f, RSI Last: %.2f, RSI Slope: %.4f, EMA Slope (5 candles): %.8f\n", avgRSI, rsiLast, rsiSlope, emaSlope)

	// 9. Debug print of conditions (true/false)
	//fmt.Printf("[INFO] Range Bound Market Conditions:\n RSI In Range=%v, RSI Slope Neutral=%v, RSI Last In Range=%v, EMA Slope Neutral=%v\n", RSICondition, RSISlopeNeutral, RSILastCondition, EMASlopeNeutral)

	// 7) Final regime decision.
	return lowVolatility && RSICondition && RSISlopeNeutral && RSILastCondition && EMASlopeNeutral
}

func IsHighVolatilityMarket(candles []Candle, currentTime int64, lookback int) bool {
	// 1) Select lookback candles.
	selectedCandles, valid := trimCandles(candles, currentTime, lookback)
	if !valid || len(selectedCandles) < lookback {
		fmt.Println("Error: Not enough candles for high volatility analysis.")
		return false
	}

	// 2) Compute average candle range.
	rangeSum := 0.0
	for _, candle := range selectedCandles {
		rangeSum += candle.HighPrice - candle.LowPrice
	}
	avgRange := rangeSum / float64(lookback)

	// 3) Compute average ATR.
	avgATR := AverageATR(selectedCandles, len(selectedCandles)-1, lookback)

	// 4) Range greater than ATR implies high volatility.
	volatilityCondition := avgRange > avgATR

	// 5. Debug print values
	// fmt.Printf("[DEBUG VOLATILITY HIGH] Price Range Avg: %.4f, ATR Avg: %.4f, Condition: %.4f > %.4f = %v\n",
	// 	avgRange, avgATR, avgRange, avgATR, volatilityCondition)

	// 5) Final regime decision.
	return volatilityCondition
}

func IsLowVolatilityMarket(candles []Candle, currentTime int64, lookback int) bool {
	// 1) Select lookback candles.
	selectedCandles, valid := trimCandles(candles, currentTime, lookback)
	if !valid || len(selectedCandles) < lookback {
		fmt.Println("Error: Not enough candles for low volatility analysis.")
		return false
	}

	// 2) Compute average candle range.
	rangeSum := 0.0
	for _, candle := range selectedCandles {
		rangeSum += candle.HighPrice - candle.LowPrice
	}
	avgRange := rangeSum / float64(lookback)

	// 3) Compute average ATR.
	avgATR := AverageATR(selectedCandles, len(selectedCandles)-1, lookback)

	// 4) Range lower than ATR implies low volatility.
	volatilityCondition := avgRange < avgATR

	// 5. Debug print values
	// fmt.Printf("[DEBUG VOLATILITY LOW] Price Range Avg: %.4f, ATR Avg: %.4f, Condition: %.4f < %.4f = %v\n",
	// 	avgRange, avgATR, avgRange, avgATR, volatilityCondition)

	// 5) Final regime decision.
	return volatilityCondition
}

func IsBreakoutMarket(candles []Candle, currentTime int64, lookback int, support, resistance float64) bool {
	// 1) Select lookback candles.
	selectedCandles, valid := trimCandles(candles, currentTime, lookback)
	if !valid || len(selectedCandles) < 5 {
		fmt.Println("Error: Not enough candles for breakout market analysis.")
		return false
	}

	// 2) Analyze latest candle.
	lastCandle := selectedCandles[len(selectedCandles)-1]

	// 3) Breakout conditions.
	breakoutCondition := false
	rsiCondition := true
	volatilityCondition := true

	// Price breaks support or resistance.
	if lastCandle.ClosePrice > resistance || lastCandle.ClosePrice < support {
		breakoutCondition = true
	}
	// fmt.Printf("[DEBUG BREAKOUT] Close Price: %.4f, Support: %.4f, Resistance: %.4f, Condition Met: %v\n",
	// 	lastCandle.ClosePrice, support, resistance, breakoutCondition)

	// RSI outside neutral zone.
	rsi := lastCandle.Indicators.RSI[14].Value
	if rsi < 70 && rsi > 30 {
		rsiCondition = false
	}
	// fmt.Printf("[DEBUG BREAKOUT] RSI: %.4f, Condition Met: %v\n", rsi, rsiCondition)

	// ATR expansion.
	atr := lastCandle.Indicators.ATR[14]
	atrAvg := AverageATR(selectedCandles, len(selectedCandles)-1, lookback)
	if atr <= 1.3*atrAvg {
		volatilityCondition = false
	}
	//fmt.Printf("[DEBUG BREAKOUT] ATR: %.4f, ATR Avg: %.4f, Condition Met: %v\n", atr, atrAvg, volatilityCondition)

	// 4) Final regime decision.
	return breakoutCondition && rsiCondition && volatilityCondition
}

//Then we can look for 'reversal market' and 'manipulated market'
