package bybit_service

import (
	"fmt"
	"math"
	"sort"
	"time"

	bybit "github.com/wuhewuhe/bybit.go.api"
)

// ====================================
// Shared Bybit Client
// ====================================
var Client *bybit.Client

// ObtainBybitClient stores the initialized Bybit client.
func ObtainBybitClient(Bybit_client *bybit.Client) {
	Client = Bybit_client
}

// func stringToFloat64(s string) float64 {

// 	f, err := strconv.ParseFloat(s, 64)
// 	if err != nil {
// 		fmt.Println("Error parsing to float 64:", err)
// 		return 0
// 	}
// 	return f
// }

// ====================================
// Debug Printing
// ====================================
// PrintCandles prints candles and computed indicators for inspection.
func PrintCandles(candlesResult *CandlesResult) {
	//fmt.Printf("Category: %s\n", candlesResult.Category)
	fmt.Printf("Symbol: %s\n", candlesResult.Symbol)
	fmt.Println("Candles:")
	for i, candle := range candlesResult.List {
		startTime := time.UnixMilli(candle.StartTime).UTC()

		fmt.Printf("Candle #%d:\n", i+1)
		//fmt.Printf("  StartTime (raw): %d\n", candle.StartTime)
		fmt.Printf("  StartTime (formatted): %s\n", startTime.Format("2006-01-02 15:04:05"))
		fmt.Printf("  OpenPrice: %.2f\n", candle.OpenPrice)
		fmt.Printf("  HighPrice: %.2f\n", candle.HighPrice)
		fmt.Printf("  LowPrice: %.2f\n", candle.LowPrice)
		fmt.Printf("  ClosePrice: %.2f\n", candle.ClosePrice)
		//fmt.Printf("  Volume: %.2f\n", candle.Volume)
		//fmt.Printf("  Turnover: %.2f\n", candle.Turnover)
		if candle.Indicators != nil {
			fmt.Printf("  Indicators:\n")
			// ATR
			for period, value := range candle.Indicators.ATR {
				fmt.Printf("    ATR (%d): %.2f\n", period, value)
			}

			// EMA
			for period, value := range candle.Indicators.EMA {
				fmt.Printf("    EMA (%d): %.2f\n", period, value)
			}

			// RSI
			for period, rsi := range candle.Indicators.RSI {
				fmt.Printf("    RSI (%d): %.2f (EMA: %.2f, SMA: %.2f, Slope: %.2f, Reverse: %.2f)\n",
					period, rsi.Value, rsi.EMA, rsi.SMA, rsi.Slope, rsi.Reverse)
			}

			// MACD
			for key, macd := range candle.Indicators.MACD {
				fmt.Printf("    MACD (Fast: %d, Slow: %d, Signal: %d): MACD=%.2f, Signal=%.2f, Histogram=%.2f\n",
					key.FastPeriod, key.SlowPeriod, key.SignalPeriod, macd.MACD, macd.Signal, macd.Histogram)
			}

			// Stochastic
			for key, stochastic := range candle.Indicators.Stochastic {
				fmt.Printf("    Stochastic (K:%d, D:%d, Slowing:%d): K=%.2f, D=%.2f, SlopeK=%.2f, SlopeD=%.2f, State=%s\n",
					key.KPeriod, key.DPeriod, key.Slowing, stochastic.K, stochastic.D, stochastic.SlopeK, stochastic.SlopeD, stochastic.State)
			}

			// Bollinger Bands
			for key, bollinger := range candle.Indicators.Bollinger {
				fmt.Printf("    Bollinger (Period:%d, Deviation:%.2f): SMA=%.2f, Upper=%.2f, Lower=%.2f, State=%s\n",
					key.Period, key.Deviation, bollinger.SMA, bollinger.Upper, bollinger.Lower, bollinger.State)
			}

			// Ichimoku
			if ichimoku := candle.Indicators.Ichimoku; ichimoku != nil {
				fmt.Printf("    Ichimoku: Tenkan=%.2f, Kijun=%.2f, SenkouA=%.2f, SenkouB=%.2f, Chikou=%.2f, Favor=%s\n",
					ichimoku.Tenkan, ichimoku.Kijun, ichimoku.SenkouA, ichimoku.SenkouB, ichimoku.Chikou, ichimoku.Favor)
			}

			// Parabolic SAR
			for key, psar := range candle.Indicators.PSAR {
				fmt.Printf("    PSAR (AccelStart:%.2f, AccelIncrement:%.2f, AccelMax:%.2f): SARValue=%.2f, Trend=%s, Reversal=%t\n",
					key.AccelStart, key.AccelIncrement, key.AccelMax, psar.SARValue, psar.Trend, psar.Reversal)
			}

			// ADX
			for period, adx := range candle.Indicators.ADX {
				fmt.Printf("    ADX (%d): ADX=%.2f, +DI=%.2f, -DI=%.2f\n", period, adx.ADX, adx.PlusDI, adx.MinusDI)
			}
		} else {
			fmt.Println("  Indicators: None")
		}

		// Errors attached to this candle.
		if len(candle.Errors) > 0 {
			fmt.Println("  Errors:")
			for _, err := range candle.Errors {
				fmt.Printf("    %s\n", err)
			}
		}

		fmt.Println()
	}
}

// ====================================
// Time Range Helpers
// ====================================
// calculateAdjustedStartTimestamp extends the start time to satisfy indicator warm-up.
func (c *SymbolInterval) calculateAdjustedStartTimestamp(timeframe string, indicators []map[string]interface{}) int64 {
	// Interval duration in milliseconds.
	intervalMilliseconds := intervalToMilliseconds(timeframe)

	// Find the longest effective lookback among requested indicators.
	maxPeriod := 0
	for _, indicator := range indicators {
		period := 0

		// Base indicator period.
		if p, ok := indicator["period"].(int); ok {
			period = p
			// Add safety margin to stabilize early values.
			if period < 255 {
				// Short-period indicators need stronger warm-up padding.
				period += 255
			} else {
				// Long-period indicators receive proportional margin.
				extraMargin := int(0.28 * float64(period))
				period += extraMargin
			}
		}

		// RSI may add a smoothing period requirement.
		if indicator["type"] == "RSI" {
			smoothingPeriod := 14
			if sp, ok := indicator["smoothingPeriod"].(int); ok {
				smoothingPeriod = sp + 100
			}
			period += smoothingPeriod
		}

		// Track max requirement.
		if period > maxPeriod {
			maxPeriod = period
		}
	}

	// Convert max lookback into milliseconds.
	requiredMilliseconds := int64(maxPeriod) * intervalMilliseconds

	// Shift the start backward.
	return c.StartDateTimestamp - requiredMilliseconds
}

func intervalToMilliseconds(interval string) int64 {
	switch interval {
	case "1":
		return 60 * 1000 // 1m
	case "5":
		return 5 * 60 * 1000 // 5m
	case "15":
		return 15 * 60 * 1000 // 15m
	case "60":
		return 60 * 60 * 1000 // 1h
	case "240":
		return 4 * 60 * 60 * 1000 // 4h
	// Add other intervals as needed.
	default:
		panic("Interval not supported")
	}
}

func filterCandlesByOriginalRange(candles []Candle, originalStart, originalEnd int64) []Candle {
	filtered := make([]Candle, 0, len(candles))
	for _, candle := range candles {
		if candle.StartTime >= originalStart && candle.StartTime <= originalEnd {
			filtered = append(filtered, candle)
		}
	}
	return filtered
}

func trimCandles(candles []Candle, currentTime int64, lookback int) ([]Candle, bool) {
	if len(candles) == 0 || lookback <= 0 {
		return nil, false
	}

	var lastIndex int = -1
	for i, candle := range candles {
		if candle.StartTime >= currentTime {
			break
		}
		lastIndex = i
	}

	if lastIndex == -1 {
		return nil, false
	}

	// Fixed last index.
	lastIndex++

	// Clamp start index.
	startIndex := max(0, lastIndex-lookback)

	// Return only required range.
	selectedCandles := candles[startIndex:lastIndex]

	return selectedCandles, true
}

// Helper function to calculate RSI slope (EMA) for the last `lookback` candles
func calculateRSISlopeOld(candles []Candle, rsiPeriod int, lookback int) float64 {
	if len(candles) < lookback {
		return 0
	}

	// Sum up the differences of RSI EMA values to calculate the slope
	var slopeSum float64
	for i := len(candles) - lookback; i < len(candles)-1; i++ {
		currentRSI := candles[i].Indicators.RSI[rsiPeriod].EMA
		nextRSI := candles[i+1].Indicators.RSI[rsiPeriod].EMA
		slopeSum += nextRSI - currentRSI
	}

	// Return the average slope
	return slopeSum / float64(lookback-1)
}

// Helper function to calculate the slope of the RSI EMA using linear regression
func calculateRSISlope(candles []Candle, rsiPeriod int, lookback int) float64 {
	if len(candles) < lookback || lookback <= 1 {
		return 0
	}

	// Variables for linear regression (least squares method)
	var sumX, sumY, sumXY, sumXX float64
	n := float64(lookback)

	for i := 0; i < lookback; i++ {
		x := float64(i)                                                     // Time index (0, 1, 2, ...)
		y := candles[len(candles)-lookback+i].Indicators.RSI[rsiPeriod].EMA // RSI EMA value

		sumX += x
		sumY += y
		sumXY += x * y
		sumXX += x * x
	}

	// Compute the slope of the best-fit line
	numerator := (n * sumXY) - (sumX * sumY)
	denominator := (n * sumXX) - (sumX * sumX)

	if denominator == 0 {
		return 0 // Prevent division by zero
	}

	return numerator / denominator
}

// Helper function to calculate the slope of the EMA using linear regression
func calculateEMASlope(candles []Candle, period int, lookback int) float64 {
	if len(candles) < lookback || lookback <= 1 {
		return 0
	}

	// Variables for linear regression (least squares method)
	var sumX, sumY, sumXY, sumXX float64
	n := float64(lookback)

	for i := 0; i < lookback; i++ {
		x := float64(i)                                              // Time index (0, 1, 2, ...)
		y := candles[len(candles)-lookback+i].Indicators.EMA[period] // EMA value

		sumX += x
		sumY += y
		sumXY += x * y
		sumXX += x * x
	}

	// Compute the slope of the best-fit line
	numerator := (n * sumXY) - (sumX * sumY)
	denominator := (n * sumXX) - (sumX * sumX)

	if denominator == 0 {
		return 0 // Prevent division by zero
	}

	slope := numerator / denominator

	// Normalize the slope by dividing it by the last EMA value
	lastEMA := candles[len(candles)-1].Indicators.EMA[period]
	if lastEMA == 0 {
		return 0
	}

	return slope / lastEMA // Normalized slope as a ratio
}

// sortCandlesByDate sorts candles by StartTime ascending.
func sortCandlesByDate(candles []Candle) {
	sort.Slice(candles, func(i, j int) bool {
		return candles[i].StartTime < candles[j].StartTime
	})
}

func addErrorToCandle(c *Candle, errMessage string) {
	c.Errors = append(c.Errors, errMessage)
}

// FindSupportResistance calculates support and resistance using past candles relative to the current time.
func FindSupportResistance(candles []Candle, currentTime int64, lastCandle Candle, lookback int) (support, resistance float64) {
	support = math.MaxFloat64
	resistance = -math.MaxFloat64

	// Use trimCandles to get the analysis window.
	selectedCandles, valid := trimCandles(candles, currentTime, lookback)
	if !valid {
		return 0, 0
	}

	// if len(selectedCandles) > 0 {
	// 	fmt.Println("\n-----------------------------------------")
	// 	fmt.Printf("StartTime of current 5m candle: %s\n", time.UnixMilli(currentTime).UTC().Format("2006-01-02 15:04:05 MST"))
	// 	fmt.Printf("StartTime of first candle:     %s\n", time.UnixMilli(selectedCandles[0].StartTime).UTC().Format("2006-01-02 15:04:05 MST"))
	// 	fmt.Printf("StartTime of last candle:      %s\n", time.UnixMilli(selectedCandles[len(selectedCandles)-1].StartTime).UTC().Format("2006-01-02 15:04:05 MST"))
	// }

	// Estimate final range using penultimate candle ATR.
	penultimateCandle := selectedCandles[len(selectedCandles)-2]
	atr := penultimateCandle.Indicators.ATR[14]

	// Simulate potential high/low extension.
	estimatedHigh := penultimateCandle.ClosePrice + 2*atr
	estimatedLow := penultimateCandle.ClosePrice - 2*atr

	// Calculate base support/resistance from historical window.
	for _, candle := range selectedCandles[:len(selectedCandles)-1] {
		if candle.LowPrice < support {
			support = candle.LowPrice
		}
		if candle.HighPrice > resistance {
			resistance = candle.HighPrice
		}
	}

	// Compare with simulated extension.
	if estimatedLow < support {
		support = estimatedLow
	}
	if estimatedHigh > resistance {
		resistance = estimatedHigh
	}

	// Return calculated support and resistance.
	return support, resistance
}

// Utility function to calculate average volume over the last `lookback` candles
func AverageVolume(candles []Candle, currentIndex int, lookback int) float64 {
	totalVolume := 0.0
	count := 0
	startIndex := max(0, currentIndex-lookback)

	// Sum valid volumes in lookback range.
	for i := startIndex; i < currentIndex; i++ {
		if candles[i].Volume > 0 {
			totalVolume += candles[i].Volume
			count++
		}
	}

	// Avoid division by zero.
	if count == 0 {
		return 0
	}

	// Return average.
	return totalVolume / float64(count)
}

func AverageATR(candles []Candle, currentIndex int, lookback int) float64 {
	totalATR := 0.0
	count := 0
	startIndex := max(0, currentIndex-lookback)

	// Sum ATR values in lookback range.
	for i := startIndex; i < currentIndex; i++ {
		if atr, exists := candles[i].Indicators.ATR[14]; exists {
			totalATR += atr
			count++
		}
	}

	// Avoid division by zero.
	if count == 0 {
		return 0
	}

	// Return average.
	return totalATR / float64(count)
}

// GetEMA retrieves EMA(period) from the latest candle at or before currentTime.
func GetEMA(candles []Candle, currentTime int64, period int) float64 {
	for i := len(candles) - 1; i >= 0; i-- {
		if candles[i].StartTime <= currentTime {
			if ema, exists := candles[i].Indicators.EMA[period]; exists {
				return ema
			}
			break
		}
	}
	// Default when no value is available.
	return 0
}

// ====================================
// Position Sizing
// ====================================
// CalculateContracts increases contracts in exchange min steps until position budget is reached.
func CalculateContracts(entryPrice float64, capital float64, positionValue float64, minQtyPosition float64, makerFee float64) (float64, float64, error) {
	// Capital allocated for this position.
	maxPositionValue := capital * (positionValue / 100)

	// Initialize with exchange minimum quantity.
	contracts := minQtyPosition

	// Initial total cost including maker fee.
	cost := entryPrice * contracts
	totalCost := cost + (cost * makerFee / 100)

	// Increase contracts while cost remains within budget.
	for totalCost <= maxPositionValue {
		contracts += minQtyPosition
		cost = entryPrice * contracts
		totalCost = cost + (cost * makerFee / 100)
	}

	// Revert last increment that exceeded the budget.
	contracts -= minQtyPosition
	if contracts < minQtyPosition {
		return 0, 0, fmt.Errorf("unable to meet minimum quantity requirements with available capital")
	}

	// Recompute total cost for final contract count.
	cost = entryPrice * contracts
	totalCost = cost + (cost * makerFee / 100)

	return contracts, totalCost, nil
}
