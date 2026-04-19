package backtesting

// ====================================
// Strategy One Risk/Reward Calculations
// ====================================

// calculateTakeProfit_1 calculates TP using ATR as base distance,
// then clamps the result to a min/max percentage window and
// finally limits it with the relevant higher-timeframe level.
func calculateTakeProfit_1(closePrice, atr, resistance1h float64, direction string) float64 {
	minTP := closePrice * 0.03 // Minimum target distance: 3% of entry.
	maxTP := closePrice * 0.05 // Maximum target distance: 5% of entry.
	multiplier := 2.0          // ATR multiplier for baseline TP.
	var takeProfit float64

	if direction == "Long" {
		takeProfit = closePrice + (atr * multiplier)

		if takeProfit-closePrice < minTP {
			takeProfit = closePrice + minTP
		}
		if takeProfit-closePrice > maxTP {
			takeProfit = closePrice + maxTP
		}
		if takeProfit > resistance1h {
			takeProfit = resistance1h
		}
	}

	if direction == "Short" {
		takeProfit = closePrice - (atr * multiplier)

		if closePrice-takeProfit < minTP {
			takeProfit = closePrice - minTP
		}
		if closePrice-takeProfit > maxTP {
			takeProfit = closePrice - maxTP
		}
		if takeProfit < resistance1h {
			takeProfit = resistance1h
		}
	}

	return takeProfit
}

// calculateStopLoss_1 calculates SL using ATR as base distance,
// then clamps risk to a min/max percentage window and
// finally aligns with the relevant higher-timeframe level.
func calculateStopLoss_1(closePrice, atr, support1h float64, direction string) float64 {
	minSL := closePrice * 0.01  // Minimum risk distance: 1% of entry.
	maxSL := closePrice * 0.017 // Maximum risk distance: 1.7% of entry.
	multiplier := 1.5           // ATR multiplier for baseline SL.
	var stopLoss float64

	if direction == "Long" {
		stopLoss = closePrice - (atr * multiplier)

		if closePrice-stopLoss < minSL {
			stopLoss = closePrice - minSL
		}
		if closePrice-stopLoss > maxSL {
			stopLoss = closePrice - maxSL
		}
		if stopLoss < support1h {
			stopLoss = support1h
		}
	}

	if direction == "Short" {
		stopLoss = closePrice + (atr * multiplier)

		if stopLoss-closePrice < minSL {
			stopLoss = closePrice + minSL
		}
		if stopLoss-closePrice > maxSL {
			stopLoss = closePrice + maxSL
		}
		if stopLoss > support1h {
			stopLoss = support1h
		}
	}

	return stopLoss
}
