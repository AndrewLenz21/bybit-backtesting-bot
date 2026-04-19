package backtesting

import (
	"time"
)

// ====================================
// Date Formatting Utilities
// ====================================
func parseTimestampToDate(timestamp int64) string {
	t := time.UnixMilli(timestamp).UTC()
	return t.Format("02/01/2006")
}

// ====================================
// Market Type Utilities
// ====================================
func MapMarketTypesToString(marketTypes []MarketType) []string {
	marketStrings := make([]string, len(marketTypes))
	for i, market := range marketTypes {
		marketStrings[i] = string(market)
	}
	return marketStrings
}
