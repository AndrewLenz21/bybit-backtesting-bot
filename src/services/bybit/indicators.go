package bybit_service

import (
	"fmt"
	"math"
)

// ====================================
// Indicator Calculations from Candle Data
// ====================================
// These functions compute technical indicators directly from OHLCV candles.
// Results are persisted in each candle's Indicators map.

// ================== EMA ===================
// calculateEMA computes EMA(period) from close prices.
func calculateEMA(candles []Candle, period int) {
	if len(candles) < period {
		// Not enough candles to compute the first EMA value.
		for i := range candles {
			addErrorToCandle(&candles[i],
				fmt.Sprintf("EMA(%d): Not enough data to calculate", period))
		}
		return
	}

	multiplier := 2.0 / float64(period+1)

	// First EMA at index (period-1) is the SMA of the first `period` closes.
	var sum float64
	for i := 0; i < period; i++ {
		sum += candles[i].ClosePrice
	}
	firstEMA := sum / float64(period)

	ensureEMAExists(&candles[period-1])
	candles[period-1].Indicators.EMA[period] = firstEMA

	// Compute the rest of the EMA series recursively.
	for i := period; i < len(candles); i++ {
		prevEMA := candles[i-1].Indicators.EMA[period]
		currentEMA := ((candles[i].ClosePrice - prevEMA) * multiplier) + prevEMA

		ensureEMAExists(&candles[i])
		candles[i].Indicators.EMA[period] = currentEMA
	}
}

func ensureEMAExists(c *Candle) {
	if c.Indicators == nil {
		c.Indicators = &Indicators{}
	}
	if c.Indicators.EMA == nil {
		c.Indicators.EMA = make(map[int]float64)
	}
}

// =================== ATR ===================
// calculateATR computes ATR(period) using True Range and Wilder smoothing.
func calculateATR(candles []Candle, period int) {
	// 1) Validate minimum data length.
	if len(candles) < period+1 {
		// Need at least period+1 candles to compute the first ATR.
		for i := range candles {
			addErrorToCandle(&candles[i],
				fmt.Sprintf("ATR(%d): not enough data (need at least %d candles).", period, period+1),
			)
		}
		return
	}

	// 2) Compute True Range (TR) for each candle.
	trValues := make([]float64, len(candles))
	for i := 1; i < len(candles); i++ {
		highLow := candles[i].HighPrice - candles[i].LowPrice
		highClose := math.Abs(candles[i].HighPrice - candles[i-1].ClosePrice)
		lowClose := math.Abs(candles[i].LowPrice - candles[i-1].ClosePrice)

		trValues[i] = math.Max(highLow, math.Max(highClose, lowClose))
	}

	// 3) First ATR at candle `period` is SMA of TR[1..period].
	var sumTR float64
	for i := 1; i <= period; i++ {
		sumTR += trValues[i]
	}
	firstATR := sumTR / float64(period)

	// Store first ATR value.
	ensureATRExists(&candles[period])
	candles[period].Indicators.ATR[period] = firstATR

	// 4) Continue ATR with Wilder-style smoothing.
	for i := period + 1; i < len(candles); i++ {
		prevATR := candles[i-1].Indicators.ATR[period] // Previous candle ATR.
		currentATR := ((prevATR * float64(period-1)) + trValues[i]) / float64(period)

		ensureATRExists(&candles[i])
		candles[i].Indicators.ATR[period] = currentATR
	}
}
func ensureATRExists(c *Candle) {
	if c.Indicators == nil {
		c.Indicators = &Indicators{}
	}
	if c.Indicators.ATR == nil {
		c.Indicators.ATR = make(map[int]float64)
	}
}

// =================== RSI ===================
// calculateRSI computes RSI with optional SMA/EMA smoothing.
func calculateRSI(candles []Candle, rsiPeriod int, smoothing string, smoothingPeriod int) {
	if len(candles) < rsiPeriod+1 {
		for i := range candles {
			addErrorToCandle(&candles[i],
				fmt.Sprintf("RSI(%d): Not enough candles (need at least %d).", rsiPeriod, rsiPeriod+1))
		}
		return
	}

	// 1) Compute base RSI and store it in a temporary series.
	gain := make([]float64, len(candles))
	loss := make([]float64, len(candles))

	for i := 1; i < len(candles); i++ {
		change := candles[i].ClosePrice - candles[i-1].ClosePrice
		if change > 0 {
			gain[i] = change
		} else {
			loss[i] = -change
		}
	}

	var sumGain, sumLoss float64
	for i := 1; i <= rsiPeriod; i++ {
		sumGain += gain[i]
		sumLoss += loss[i]
	}
	avgGain := sumGain / float64(rsiPeriod)
	avgLoss := sumLoss / float64(rsiPeriod)

	rsiValues := make([]float64, len(candles)) // Base RSI series.
	if avgLoss == 0 {
		rsiValues[rsiPeriod] = 100
	} else {
		rs := avgGain / avgLoss
		rsiValues[rsiPeriod] = 100 - (100 / (1 + rs))
	}

	// Continue RSI computation for remaining candles.
	for i := rsiPeriod + 1; i < len(candles); i++ {
		avgGain = ((avgGain * float64(rsiPeriod-1)) + gain[i]) / float64(rsiPeriod)
		avgLoss = ((avgLoss * float64(rsiPeriod-1)) + loss[i]) / float64(rsiPeriod)

		if avgLoss == 0 {
			rsiValues[i] = 100
		} else {
			rs := avgGain / avgLoss
			rsiValues[i] = 100 - (100 / (1 + rs))
		}
	}

	// Store base RSI values in each candle.
	for i := rsiPeriod; i < len(candles); i++ {
		ensureRSIMapExists(&candles[i])
		cur := candles[i].Indicators.RSI[rsiPeriod] // Read existing struct if present.
		cur.Value = rsiValues[i]                    // Base RSI value.
		candles[i].Indicators.RSI[rsiPeriod] = cur
	}

	// 2) Optional second pass for RSI smoothing (SMA/EMA).
	if smoothing == "" {
		// No extra smoothing requested.
		return
	}
	if smoothingPeriod <= 0 {
		// Guard against invalid smoothing period values.
		for i := range candles {
			addErrorToCandle(&candles[i],
				fmt.Sprintf("RSI(%d) %s Smoothing: invalid smoothingPeriod=%d",
					rsiPeriod, smoothing, smoothingPeriod))
		}
		return
	}

	switch smoothing {
	case "SMA":
		smaValues := calculateSMASeries(rsiValues, smoothingPeriod)
		// Store smoothed RSI in RsiIndicator.SMA.
		for i := 0; i < len(candles); i++ {
			if i >= smoothingPeriod-1 { // SMA becomes valid from this index.
				ensureRSIMapExists(&candles[i])
				cur := candles[i].Indicators.RSI[rsiPeriod]
				cur.SMA = smaValues[i]
				candles[i].Indicators.RSI[rsiPeriod] = cur
			}
		}

	case "EMA":
		emaValues := calculateEMASeries(rsiValues, smoothingPeriod)
		// Store smoothed RSI in RsiIndicator.EMA.
		for i := 0; i < len(candles); i++ {
			if i >= smoothingPeriod-1 {
				ensureRSIMapExists(&candles[i])
				cur := candles[i].Indicators.RSI[rsiPeriod]
				cur.EMA = emaValues[i]
				candles[i].Indicators.RSI[rsiPeriod] = cur
			}
		}

	default:
		// Unknown smoothing mode.
		for i := range candles {
			addErrorToCandle(&candles[i],
				fmt.Sprintf("RSI(%d): Unknown smoothing type '%s'", rsiPeriod, smoothing))
		}
	}
}
func calculateSMASeries(values []float64, period int) []float64 {
	sma := make([]float64, len(values))
	if len(values) < period {
		return sma // Zero-filled when data is insufficient.
	}
	for i := period - 1; i < len(values); i++ {
		var sum float64
		for j := i - period + 1; j <= i; j++ {
			sum += values[j]
		}
		sma[i] = sum / float64(period)
	}
	return sma
}

func calculateEMASeries(values []float64, period int) []float64 {
	ema := make([]float64, len(values))
	if len(values) < period {
		return ema
	}
	multiplier := 2.0 / float64(period+1)

	// First EMA starts as SMA of the first `period` values.
	var sum float64
	for i := 0; i < period; i++ {
		sum += values[i]
	}
	ema[period-1] = sum / float64(period)

	// Continue EMA recursively.
	for i := period; i < len(values); i++ {
		ema[i] = ((values[i] - ema[i-1]) * multiplier) + ema[i-1]
	}
	return ema
}
func ensureRSIMapExists(c *Candle) {
	if c.Indicators == nil {
		c.Indicators = &Indicators{}
	}
	if c.Indicators.RSI == nil {
		c.Indicators.RSI = make(map[int]RsiIndicator)
	}
}

// Simple EMA Function
func calculateEMAForClose(candles []Candle, period int) []float64 {
	result := make([]float64, len(candles))
	if len(candles) < period {
		return result // Zero-filled when data is insufficient.
	}
	multiplier := 2.0 / float64(period+1)

	// First value is SMA of the first `period` closes.
	var sum float64
	for i := 0; i < period; i++ {
		sum += candles[i].ClosePrice
	}
	result[period-1] = sum / float64(period)

	// Continue EMA recursively.
	for i := period; i < len(candles); i++ {
		prev := result[i-1]
		current := candles[i].ClosePrice
		result[i] = ((current - prev) * multiplier) + prev
	}
	return result
}

// =================== MACD ===================
// calculateMACD computes MACD line, signal line, and histogram.
func calculateMACD(candles []Candle, fastPeriod, slowPeriod, signalPeriod int) {
	// Key used to store this MACD configuration.
	key := MacdKey{
		FastPeriod:   fastPeriod,
		SlowPeriod:   slowPeriod,
		SignalPeriod: signalPeriod,
	}

	// 1) Validate enough candles to compute slow EMA.
	if len(candles) < slowPeriod {
		for i := range candles {
			addErrorToCandle(&candles[i],
				fmt.Sprintf("MACD(%d,%d,%d): not enough candles (need at least slowPeriod=%d).",
					fastPeriod, slowPeriod, signalPeriod, slowPeriod))
		}
		return
	}

	// 2) Compute fast and slow EMA temporary series.
	emaFast := calculateEMAForClose(candles, fastPeriod)
	emaSlow := calculateEMAForClose(candles, slowPeriod)

	// 3) Allocate arrays for MACD and signal lines.
	macdValues := make([]float64, len(candles))
	signalValues := make([]float64, len(candles))

	// 3.1) MACD = emaFast - emaSlow (valid from slowPeriod-1).
	for i := slowPeriod - 1; i < len(candles); i++ {
		macdValues[i] = emaFast[i] - emaSlow[i]
	}

	// 3.2) Signal line is EMA of MACD values.
	multiplier := 2.0 / float64(signalPeriod+1)

	// a) First signal value is SMA of initial MACD window.
	startSignalIndex := (slowPeriod - 1) + (signalPeriod - 1)
	if startSignalIndex >= len(candles) {
		// Not enough candles to compute signal line.
		for i := range candles {
			addErrorToCandle(&candles[i],
				fmt.Sprintf("MACD(%d,%d,%d): not enough candles for signal line (need at least %d).",
					fastPeriod, slowPeriod, signalPeriod, slowPeriod+signalPeriod))
		}
		return
	}

	var sumMACD float64
	for i := slowPeriod - 1; i <= startSignalIndex; i++ {
		sumMACD += macdValues[i]
	}
	signalValues[startSignalIndex] = sumMACD / float64(signalPeriod)

	// b) Continue signal EMA for the remaining candles.
	for i := startSignalIndex + 1; i < len(candles); i++ {
		signalValues[i] = ((macdValues[i] - signalValues[i-1]) * multiplier) + signalValues[i-1]
	}

	// 4) Persist computed values in each candle.
	for i := 0; i < len(candles); i++ {
		// Full MACD+signal is valid from startSignalIndex onward.
		if i >= startSignalIndex {
			macdVal := macdValues[i]
			sigVal := signalValues[i]
			hist := macdVal - sigVal

			ensureMACDMapExists(&candles[i])
			candles[i].Indicators.MACD[key] = MacdIndicator{
				MACD:      macdVal,
				Signal:    sigVal,
				Histogram: hist,
			}
		} else if i >= (slowPeriod - 1) {
			// Optionally store partial MACD before signal is available.
			macdVal := macdValues[i]
			ensureMACDMapExists(&candles[i])
			candles[i].Indicators.MACD[key] = MacdIndicator{
				MACD: macdVal,
				// Signal and Histogram remain zero.
			}
		}
	}
}
func ensureMACDMapExists(c *Candle) {
	if c.Indicators == nil {
		c.Indicators = &Indicators{}
	}
	if c.Indicators.MACD == nil {
		c.Indicators.MACD = make(map[MacdKey]MacdIndicator)
	}
}

// =================== STOCHASTIC OSCILATOR ===================
// calculateStochastic computes %K and %D over rolling windows.
func calculateStochastic(candles []Candle, kPeriod, dPeriod int) {
	// 1) Validate minimum candles for %K.
	if len(candles) < kPeriod {
		// Not enough data to compute %K.
		for i := range candles {
			addErrorToCandle(&candles[i],
				fmt.Sprintf("Stochastic(K=%d, D=%d): not enough candles for K (need at least %d).",
					kPeriod, dPeriod, kPeriod))
		}
		return
	}
	// %D requires at least kPeriod + dPeriod - 1 candles.
	if len(candles) < (kPeriod + dPeriod - 1) {
		for i := range candles {
			addErrorToCandle(&candles[i],
				fmt.Sprintf("Stochastic(K=%d, D=%d): not enough candles for D (need at least %d).",
					kPeriod, dPeriod, kPeriod+dPeriod-1))
		}
	}

	// 2) Allocate temporary %K and %D series.
	kValues := make([]float64, len(candles))
	dValues := make([]float64, len(candles))

	// 3) Compute %K over rolling high/low window.
	for i := kPeriod - 1; i < len(candles); i++ {
		// Find max high and min low in [i-kPeriod+1, i].
		high := candles[i].HighPrice
		low := candles[i].LowPrice
		for j := i - kPeriod + 1; j <= i; j++ {
			if candles[j].HighPrice > high {
				high = candles[j].HighPrice
			}
			if candles[j].LowPrice < low {
				low = candles[j].LowPrice
			}
		}

		if (high - low) == 0 {
			// Avoid division by zero.
			kValues[i] = 0
		} else {
			kValues[i] = ((candles[i].ClosePrice - low) / (high - low)) * 100
		}
	}

	// 4) Compute %D as SMA of %K.
	startDIndex := (kPeriod - 1) + (dPeriod - 1)
	if startDIndex < len(candles) {
		for i := startDIndex; i < len(candles); i++ {
			var sumK float64
			for j := i - (dPeriod - 1); j <= i; j++ {
				sumK += kValues[j]
			}
			dValues[i] = sumK / float64(dPeriod)
		}
	}

	// 5) Persist stochastic values per candle.
	stochKey := StochasticKey{KPeriod: kPeriod, DPeriod: dPeriod}

	for i := 0; i < len(candles); i++ {
		ensureStochasticMapExists(&candles[i])

		// Store %K/%D (%D remains zero before its first valid index).
		candles[i].Indicators.Stochastic[stochKey] = StochasticIndicator{
			K: kValues[i],
			D: dValues[i],
			// Slope/State can be added in a later pass if needed.
		}
	}
}
func ensureStochasticMapExists(c *Candle) {
	if c.Indicators == nil {
		c.Indicators = &Indicators{}
	}
	if c.Indicators.Stochastic == nil {
		c.Indicators.Stochastic = make(map[StochasticKey]StochasticIndicator)
	}
}

// =================== BOLLINGER BANDS ===================
// calculateBollingerBands computes SMA and standard deviation bands.
func calculateBollingerBands(candles []Candle, period int, k float64) {
	// Validate minimum candles for first Bollinger value.
	if len(candles) < period {
		for i := range candles {
			addErrorToCandle(&candles[i],
				fmt.Sprintf("Bollinger(%d,%.2f): not enough candles (need at least %d).",
					period, k, period))
		}
		return
	}

	// Build storage key for this Bollinger configuration.
	bbKey := BollingerKey{
		Period:    period,
		Deviation: k,
	}

	// Start where first full SMA window is available.
	for i := period - 1; i < len(candles); i++ {
		// 1) SMA of the last `period` closes.
		var sum float64
		for j := i - period + 1; j <= i; j++ {
			sum += candles[j].ClosePrice
		}
		smaVal := sum / float64(period)

		// 2) Standard deviation over the same window.
		var varianceSum float64
		for j := i - period + 1; j <= i; j++ {
			diff := candles[j].ClosePrice - smaVal
			varianceSum += diff * diff
		}
		stdDev := math.Sqrt(varianceSum / float64(period))

		// 3) Compute upper/lower bands.
		upper := smaVal + (k * stdDev)
		lower := smaVal - (k * stdDev)
		// 4) Determine state by close position vs. bands.
		closePrice := candles[i].ClosePrice
		var state string
		if closePrice > upper {
			state = "Above"
		} else if closePrice < lower {
			state = "Below"
		} else {
			state = "Within"
		}

		// 5) Persist result in current candle.
		ensureBollingerMapExists(&candles[i])
		candles[i].Indicators.Bollinger[bbKey] = BollingerIndicator{
			SMA:   smaVal,
			Upper: upper,
			Lower: lower,
			State: state,
		}
	}
}
func ensureBollingerMapExists(c *Candle) {
	if c.Indicators == nil {
		c.Indicators = &Indicators{}
	}
	if c.Indicators.Bollinger == nil {
		c.Indicators.Bollinger = make(map[BollingerKey]BollingerIndicator)
	}
}

// =================== ICHIMOKU CLOUDS ===================
// calculateIchimokuCloud computes Tenkan, Kijun, Senkou, and Chikou values.
func calculateIchimokuCloud(candles []Candle, entry float64) {
	// This implementation allows partial outputs when long windows are not fully available.
	if len(candles) < 2 {
		for i := range candles {
			addErrorToCandle(&candles[i],
				"Ichimoku Clouds: not enough candles to calculate any line.")
		}
		return
	}

	// Temporary slices for Tenkan, Kijun, SenkouA, SenkouB and Chikou.
	tenkanVals := make([]float64, len(candles))
	kijunVals := make([]float64, len(candles))
	senkouAVals := make([]float64, len(candles))
	senkouBVals := make([]float64, len(candles))
	chikouVals := make([]float64, len(candles))
	favorVals := make([]string, len(candles)) // "Strong Buy", "Buy", etc.

	// 1) Tenkan-sen (9-period window).
	for i := 8; i < len(candles); i++ {
		maxHigh := candles[i].HighPrice
		minLow := candles[i].LowPrice

		// Window [i-8..i].
		for j := i - 8; j <= i; j++ {
			if candles[j].HighPrice > maxHigh {
				maxHigh = candles[j].HighPrice
			}
			if candles[j].LowPrice < minLow {
				minLow = candles[j].LowPrice
			}
		}
		tenkanVals[i] = (maxHigh + minLow) / 2.0
	}

	// 2) Kijun-sen (26-period window).
	for i := 25; i < len(candles); i++ {
		maxHigh := candles[i].HighPrice
		minLow := candles[i].LowPrice
		// Window [i-25..i].
		for j := i - 25; j <= i; j++ {
			if candles[j].HighPrice > maxHigh {
				maxHigh = candles[j].HighPrice
			}
			if candles[j].LowPrice < minLow {
				minLow = candles[j].LowPrice
			}
		}
		kijunVals[i] = (maxHigh + minLow) / 2.0
	}

	// 3) Senkou A = (Tenkan + Kijun) / 2.
	for i := 25; i < len(candles); i++ {
		senkouAVals[i] = (tenkanVals[i] + kijunVals[i]) / 2.0
	}

	// 4) Senkou B (52-period window).
	for i := 51; i < len(candles); i++ {
		maxHigh := candles[i].HighPrice
		minLow := candles[i].LowPrice
		// Window [i-51..i].
		for j := i - 51; j <= i; j++ {
			if candles[j].HighPrice > maxHigh {
				maxHigh = candles[j].HighPrice
			}
			if candles[j].LowPrice < minLow {
				minLow = candles[j].LowPrice
			}
		}
		senkouBVals[i] = (maxHigh + minLow) / 2.0
	}

	// 5) Chikou line (lagging close).
	for i := 1; i < len(candles); i++ {
		chikouVals[i] = candles[i-1].ClosePrice
	}

	// 6) Qualitative signal: Strong Buy/Sell/Neutral.
	for i := range candles {
		if i >= 26 {
			previousClose := candles[i-1].ClosePrice

			// Rule-based classification.
			if entry > tenkanVals[i] && entry > kijunVals[i] {
				favorVals[i] = "Strong Buy"
			} else if entry < tenkanVals[i] && entry < kijunVals[i] {
				favorVals[i] = "Strong Sell"
			} else if tenkanVals[i] > kijunVals[i] &&
				previousClose > senkouAVals[i] &&
				previousClose > senkouBVals[i] &&
				entry > chikouVals[i] {
				favorVals[i] = "Buy"
			} else if tenkanVals[i] < kijunVals[i] &&
				previousClose < senkouAVals[i] &&
				previousClose < senkouBVals[i] &&
				entry < chikouVals[i] {
				favorVals[i] = "Sell"
			} else {
				favorVals[i] = "Neutral"
			}
		}
	}

	// 7) Persist values into each candle.
	for i := 0; i < len(candles); i++ {
		ensureIchimokuExists(&candles[i])

		// Store Ichimoku values.
		candles[i].Indicators.Ichimoku.Tenkan = tenkanVals[i]
		candles[i].Indicators.Ichimoku.Kijun = kijunVals[i]
		candles[i].Indicators.Ichimoku.SenkouA = senkouAVals[i]
		candles[i].Indicators.Ichimoku.SenkouB = senkouBVals[i]
		candles[i].Indicators.Ichimoku.Chikou = chikouVals[i]
		candles[i].Indicators.Ichimoku.Favor = favorVals[i]
	}
}
func ensureIchimokuExists(c *Candle) {
	if c.Indicators == nil {
		c.Indicators = &Indicators{}
	}
	if c.Indicators.Ichimoku == nil {
		c.Indicators.Ichimoku = &IchimokuIndicator{}
	}
}

// =================== PARABOLIC SAR ===================
// calculateParabolicSAR computes PSAR values and trend reversals.
func calculateParabolicSAR(candles []Candle, key PsarKey) {
	// Validate minimum candle count.
	if len(candles) < 2 {
		for i := range candles {
			addErrorToCandle(&candles[i],
				"Parabolic SAR: Not enough candles to calculate.")
		}
		return
	}

	// Ensure PSAR map exists.
	for i := range candles {
		ensureParabolicSARExists(&candles[i])
	}

	// Initialize trend state.
	accelFactor := key.AccelStart // Initial acceleration factor.
	isBullish := true             // Start assuming bullish trend.
	extremePoint := candles[0].HighPrice
	sar := candles[0].LowPrice

	// Iterate all candles.
	for i := 1; i < len(candles); i++ {
		// Compute next SAR value.
		prevSAR := sar
		if isBullish {
			sar = prevSAR + accelFactor*(extremePoint-prevSAR)
			// In bullish mode, SAR cannot be above prior lows.
			if i >= 2 {
				sar = math.Min(sar, math.Min(candles[i-1].LowPrice, candles[i-2].LowPrice))
			}
		} else {
			sar = prevSAR - accelFactor*(prevSAR-extremePoint)
			// In bearish mode, SAR cannot be below prior highs.
			if i >= 2 {
				sar = math.Max(sar, math.Max(candles[i-1].HighPrice, candles[i-2].HighPrice))
			}
		}

		// Check trend reversal.
		reversal := false
		if isBullish && candles[i].LowPrice < sar {
			isBullish = false
			reversal = true
			sar = extremePoint // Reset SAR to previous extreme point.
			extremePoint = candles[i].LowPrice
			accelFactor = key.AccelStart // Reset AF.
		} else if !isBullish && candles[i].HighPrice > sar {
			isBullish = true
			reversal = true
			sar = extremePoint // Reset SAR to previous extreme point.
			extremePoint = candles[i].HighPrice
			accelFactor = key.AccelStart // Reset AF.
		} else {
			// Update EP and adjust AF.
			if isBullish {
				if candles[i].HighPrice > extremePoint {
					extremePoint = candles[i].HighPrice
					accelFactor = math.Min(accelFactor+key.AccelIncrement, key.AccelMax)
				}
			} else {
				if candles[i].LowPrice < extremePoint {
					extremePoint = candles[i].LowPrice
					accelFactor = math.Min(accelFactor+key.AccelIncrement, key.AccelMax)
				}
			}
		}

		// Persist PSAR output for this candle.
		candles[i].Indicators.PSAR[key] = PsarIndicator{
			SARValue: sar,
			Trend:    "Bullish",
			Reversal: reversal,
		}

		// Update trend label when bearish.
		if !isBullish {
			psarCopy := candles[i].Indicators.PSAR[key] // Extract copy.
			psarCopy.Trend = "Bearish"                  // Modify trend field.
			candles[i].Indicators.PSAR[key] = psarCopy  // Assign back.
		}
	}
}
func ensureParabolicSARExists(c *Candle) {
	if c.Indicators == nil {
		c.Indicators = &Indicators{}
	}
	if c.Indicators.PSAR == nil {
		c.Indicators.PSAR = make(map[PsarKey]PsarIndicator)
	}
}

// =================== ADX ===================
// calculateADX computes ADX plus directional movement components (+DI/-DI).
func calculateADX(candles []Candle, period int) {
	// Validate minimum candles for ADX.
	if len(candles) < period+1 {
		for i := range candles {
			addErrorToCandle(&candles[i],
				fmt.Sprintf("ADX(%d): Not enough candles (need at least %d).", period, period+1))
		}
		return
	}

	// Ensure ADX map exists in each candle.
	for i := range candles {
		ensureADXExists(&candles[i]) // Pass pointer to each element.
	}

	// Working arrays for ADX calculation.
	trValues := make([]float64, len(candles))  // True Range
	plusDM := make([]float64, len(candles))    // +DM
	minusDM := make([]float64, len(candles))   // -DM
	plusDI := make([]float64, len(candles))    // +DI
	minusDI := make([]float64, len(candles))   // -DI
	dxValues := make([]float64, len(candles))  // DX
	adxValues := make([]float64, len(candles)) // ADX

	// Compute TR, +DM, and -DM.
	for i := 1; i < len(candles); i++ {
		highLow := candles[i].HighPrice - candles[i].LowPrice
		highPrevClose := math.Abs(candles[i].HighPrice - candles[i-1].ClosePrice)
		lowPrevClose := math.Abs(candles[i].LowPrice - candles[i-1].ClosePrice)

		trValues[i] = math.Max(highLow, math.Max(highPrevClose, lowPrevClose))

		upMove := candles[i].HighPrice - candles[i-1].HighPrice
		downMove := candles[i-1].LowPrice - candles[i].LowPrice

		if upMove > downMove && upMove > 0 {
			plusDM[i] = upMove
		}
		if downMove > upMove && downMove > 0 {
			minusDM[i] = downMove
		}
	}

	// Compute initial smoothed values.
	var sumTR, sumPlusDM, sumMinusDM float64
	for i := 1; i <= period; i++ {
		sumTR += trValues[i]
		sumPlusDM += plusDM[i]
		sumMinusDM += minusDM[i]
	}

	// Compute first +DI, -DI, and DX values.
	plusDI[period] = (sumPlusDM / sumTR) * 100
	minusDI[period] = (sumMinusDM / sumTR) * 100
	dxValues[period] = math.Abs(plusDI[period]-minusDI[period]) /
		(plusDI[period] + minusDI[period]) * 100

	// Initial ADX as SMA of first DX values.
	var sumDX float64
	for i := period; i < period*2; i++ {
		sumDX += dxValues[i]
	}
	adxValues[period*2-1] = sumDX / float64(period)

	// Continue ADX for subsequent candles.
	for i := period * 2; i < len(candles); i++ {
		sumTR = sumTR - (sumTR / float64(period)) + trValues[i]
		sumPlusDM = sumPlusDM - (sumPlusDM / float64(period)) + plusDM[i]
		sumMinusDM = sumMinusDM - (sumMinusDM / float64(period)) + minusDM[i]

		plusDI[i] = (sumPlusDM / sumTR) * 100
		minusDI[i] = (sumMinusDM / sumTR) * 100
		dxValues[i] = math.Abs(plusDI[i]-minusDI[i]) /
			(plusDI[i] + minusDI[i]) * 100

		adxValues[i] = ((adxValues[i-1] * float64(period-1)) + dxValues[i]) / float64(period)
	}

	// Persist computed ADX values.
	for i := period*2 - 1; i < len(candles); i++ {
		candles[i].Indicators.ADX[period] = AdxIndicator{
			ADX:     adxValues[i],
			PlusDI:  plusDI[i],
			MinusDI: minusDI[i],
		}
	}
}

func ensureADXExists(c *Candle) {
	if c.Indicators == nil {
		c.Indicators = &Indicators{}
	}
	if c.Indicators.ADX == nil {
		c.Indicators.ADX = make(map[int]AdxIndicator)
	}
}

// VWMA
// calculateVWMA computes volume-weighted moving average.
func calculateVWMA(candles []Candle, period int) {
	// 1) Validate minimum candle count.
	if len(candles) < period {
		for i := range candles {
			addErrorToCandle(&candles[i],
				fmt.Sprintf("VWMA(%d): not enough data (need at least %d candles).", period, period),
			)
		}
		return
	}

	// 2) Compute VWMA values.
	for i := period - 1; i < len(candles); i++ {
		var sumPriceVolume float64
		var sumVolume float64

		// Compute sum(price*volume) and total volume in window.
		for j := i - period + 1; j <= i; j++ {
			sumPriceVolume += candles[j].ClosePrice * candles[j].Volume
			sumVolume += candles[j].Volume
		}

		// Prevent division by zero.
		if sumVolume == 0 {
			addErrorToCandle(&candles[i],
				fmt.Sprintf("VWMA(%d): volume sum is zero, cannot calculate.", period),
			)
			continue
		}

		vwma := sumPriceVolume / sumVolume

		// Ensure VWMA map exists and store the value.
		ensureVWMAExists(&candles[i])
		candles[i].Indicators.VWMA[period] = vwma
	}
}

// ensureVWMAExists initializes VWMA map in Indicators.
func ensureVWMAExists(c *Candle) {
	if c.Indicators == nil {
		c.Indicators = &Indicators{}
	}
	if c.Indicators.VWMA == nil {
		c.Indicators.VWMA = make(map[int]float64)
	}
}
