package bybit_service

import "fmt"

// ====================================
// Client Entry Points
// ====================================
// ObtainInterval creates a symbol+range query object.
func ObtainInterval(symbol string, startTimestamp int64, endTimestamp int64) *SymbolInterval {
	return &SymbolInterval{
		Symbol:             symbol,
		StartDateTimestamp: startTimestamp,
		EndDateTimestamp:   endTimestamp,
	}
}

/*
----EXAMPLE FOR INDICATORS---
indicators := []map[string]interface{}{
	{"type": "ATR", "period": 20},
	{"type": "EMA", "period": 50},
	{"type": "EMA", "period": 200},
	{"type": "RSI", "period": 14, "smoothing": "EMA", "smoothingPeriod": 10},
	{"type": "MACD", "fastPeriod": 10, "slowPeriod": 20, "signalPeriod": 5},
	{"type": "Bollinger", "period": 20, "k": 2.5},
	{"type": "Ichimoku"},
	{"type": "ADX", "period": 14}
}
*/

// GetCandlesWithIndicators fetches candles and computes requested indicators.
func (c *SymbolInterval) GetCandlesWithIndicators(timeframe string, indicators []map[string]interface{}) (*CandlesResult, error) {
	// Preserve original range, extend start for indicator warm-up,
	// then trim back to requested range after indicator computation.
	originalStartTimestamp := c.StartDateTimestamp
	adjustedStartTimestamp := c.calculateAdjustedStartTimestamp(timeframe, indicators)
	c.StartDateTimestamp = adjustedStartTimestamp

	// Fetch and parse Bybit response.
	resp, err := c.obtainBybitCandlesResponse(timeframe)
	if err != nil {
		return nil, fmt.Errorf("error obtaining bybit response -> %w", err)
	}
	candles, err := obtainCandlesResult(resp)
	if err != nil {
		return nil, fmt.Errorf("error parsing bybit response -> %w", err)
	}
	// Ensure chronological order.
	sortCandlesByDate(candles.List)

	// Compute indicators over the full warm-up range.
	if err := applyIndicators(candles.List, indicators); err != nil {
		return nil, fmt.Errorf("error applying indicators -> %w", err)
	}

	// Restore original range and trim output.
	c.StartDateTimestamp = originalStartTimestamp
	filteredCandles := filterCandlesByOriginalRange(candles.List, c.StartDateTimestamp, c.EndDateTimestamp)
	candles.List = filteredCandles

	return candles, nil
}

// GetCandlesWithIndicatorsPrint is a verbose debug version of indicator loading.
func (c *SymbolInterval) GetCandlesWithIndicatorsPrint(timeframe string, indicators []map[string]interface{}) (*CandlesResult, error) {
	fmt.Println("Starting GetCandlesWithIndicators...") // Punto 1

	//original start timestamp
	originalStartTimestamp := c.StartDateTimestamp
	// Adjust for indicators
	adjustedStartTimestamp := c.calculateAdjustedStartTimestamp(timeframe, indicators)
	fmt.Printf("Adjusted Start Timestamp: %d\n", adjustedStartTimestamp) // Punto 2
	c.StartDateTimestamp = adjustedStartTimestamp

	// Bybit response
	fmt.Println("Requesting Bybit candles response...") // Punto 3
	resp, err := c.obtainBybitCandlesResponse(timeframe)
	if err != nil {
		fmt.Printf("Error obtaining Bybit response: %v\n", err) // Punto 4
		return nil, fmt.Errorf("error obtaining bybit response -> %w", err)
	}
	fmt.Println("Bybit response obtained successfully.") // Punto 5

	// Parse candles result
	fmt.Println("Parsing Bybit response...") // Punto 6
	candles, err := obtainCandlesResult(resp)
	if err != nil {
		fmt.Printf("Error parsing Bybit response: %v\n", err) // Punto 7
		return nil, fmt.Errorf("error parsing bybit response -> %w", err)
	}
	fmt.Println("Candles parsed successfully.") // Punto 8

	// Sort by date
	fmt.Println("Sorting candles by date...") // Punto 9
	sortCandlesByDate(candles.List)
	fmt.Println("Candles sorted by date.") // Punto 10

	// Get Indicators
	fmt.Println("Applying indicators to candles...") // Punto 11
	if err := applyIndicators(candles.List, indicators); err != nil {
		fmt.Printf("Error applying indicators: %v\n", err) // Punto 12
		return nil, fmt.Errorf("error applying indicators -> %w", err)
	}
	fmt.Println("Indicators applied successfully.") // Punto 13

	// Restore original timestamp
	c.StartDateTimestamp = originalStartTimestamp
	// Filter candles to requested range
	fmt.Println("Filtering candles by original range...") // Punto 14
	filteredCandles := filterCandlesByOriginalRange(candles.List, c.StartDateTimestamp, c.EndDateTimestamp)
	fmt.Printf("Filtered candles count: %d\n", len(filteredCandles)) // Punto 15

	// Update candles list in the result
	candles.List = filteredCandles
	fmt.Println("Candles updated with filtered list.") // Punto 16

	fmt.Println("GetCandlesWithIndicators completed successfully.") // Punto 17
	return candles, nil
}

// ====================================
// Indicator Dispatcher
// ====================================
// applyIndicators routes each indicator request to its calculator.
func applyIndicators(candles []Candle, indicators []map[string]interface{}) error {
	for _, indicator := range indicators {
		switch indicator["type"] {
		// EMA
		case "EMA":
			if period, ok := indicator["period"].(int); ok {
				fmt.Printf("Applying EMA with period: %d\n", period)
				calculateEMA(candles, period)
			} else {
				return fmt.Errorf("invalid or missing period for EMA indicator")
			}
		// ATR
		case "ATR":
			period := 14
			if p, ok := indicator["period"].(int); ok {
				period = p
			}
			fmt.Printf("Applying ATR with period: %d\n", period)
			calculateATR(candles, period)
		// VWMA
		case "VWMA":
			period := 20
			if p, ok := indicator["period"].(int); ok {
				period = p
			}
			fmt.Printf("Applying VWMA with period: %d\n", period)
			calculateVWMA(candles, period)
		// RSI
		case "RSI":
			// Defaults and optional overrides.
			rsiPeriod := 14
			if p, ok := indicator["period"].(int); ok {
				rsiPeriod = p
			}

			smoothing := "EMA"
			if s, ok := indicator["smoothing"].(string); ok && (s == "SMA" || s == "EMA") {
				smoothing = s
			}

			smoothingPeriod := 14
			if sp, ok := indicator["smoothingPeriod"].(int); ok {
				smoothingPeriod = sp
			}

			fmt.Printf("Applying RSI with period: %d, smoothing: %s, smoothingPeriod: %d\n", rsiPeriod, smoothing, smoothingPeriod)
			calculateRSI(candles, rsiPeriod, smoothing, smoothingPeriod)
		// MACD
		case "MACD":
			fastPeriod := 12
			if fp, ok := indicator["fastPeriod"].(int); ok {
				fastPeriod = fp
			}
			slowPeriod := 26
			if sp, ok := indicator["slowPeriod"].(int); ok {
				slowPeriod = sp
			}
			signalPeriod := 9
			if sp, ok := indicator["signalPeriod"].(int); ok {
				signalPeriod = sp
			}

			fmt.Printf("Applying MACD with fastPeriod: %d, slowPeriod: %d, signalPeriod: %d\n", fastPeriod, slowPeriod, signalPeriod)
			calculateMACD(candles, fastPeriod, slowPeriod, signalPeriod)
		// Stochastic Oscillator
		case "Stochastic":
			kPeriod := 14 // Valor predeterminado
			if kp, ok := indicator["kPeriod"].(int); ok {
				kPeriod = kp
			}
			dPeriod := 3 // Valor predeterminado
			if dp, ok := indicator["dPeriod"].(int); ok {
				dPeriod = dp
			}
			slowing := 3 // Valor predeterminado
			if sl, ok := indicator["slowing"].(int); ok {
				slowing = sl
			}
			fmt.Printf("Applying Stochastic with kPeriod: %d, dPeriod: %d, slowing: %d\n", kPeriod, dPeriod, slowing)
			calculateStochastic(candles, kPeriod, dPeriod)
		// Bollinger Bands
		case "Bollinger":
			period := 20 // Valor predeterminado
			if p, ok := indicator["period"].(int); ok {
				period = p
			}
			k := 2.0 // Valor predeterminado
			if deviation, ok := indicator["k"].(float64); ok {
				k = deviation
			}
			fmt.Printf("Applying Bollinger Bands with period: %d, k: %.2f\n", period, k)
			calculateBollingerBands(candles, period, k)
		// Parabolic SAR
		case "PSAR":
			accelStart := 0.02
			if as, ok := indicator["accelStart"].(float64); ok {
				accelStart = as
			}
			accelIncrement := 0.02
			if ai, ok := indicator["accelIncrement"].(float64); ok {
				accelIncrement = ai
			}
			accelMax := 0.2
			if am, ok := indicator["accelMax"].(float64); ok {
				accelMax = am
			}
			fmt.Printf("Applying PSAR with accelStart: %.2f, accelIncrement: %.2f, accelMax: %.2f\n", accelStart, accelIncrement, accelMax)
			psarKey := PsarKey{
				AccelStart:     accelStart,
				AccelIncrement: accelIncrement,
				AccelMax:       accelMax,
			}
			calculateParabolicSAR(candles, psarKey)
		// ADX
		case "ADX":
			period := 14
			if p, ok := indicator["period"].(int); ok {
				period = p
			}
			fmt.Printf("Applying ADX with period: %d\n", period)
			calculateADX(candles, period)
		// Ichimoku Cloud
		case "Ichimoku":
			fmt.Println("Applying Ichimoku Cloud")
			calculateIchimokuCloud(candles, 0)
		default:
			return fmt.Errorf("unknown indicator type: %s", indicator["type"])
		}
	}
	return nil
}
