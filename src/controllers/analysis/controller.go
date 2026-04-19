package analysis

import (
	"cripty-bot/src/services/backtesting"
	"fmt"
	"net/http"

	"github.com/labstack/echo/v4"
)

// ====================================
// Analysis Controller: Strategy One
// ====================================
// BacktestStrategyOne receives the backtesting input payload,
// normalizes the date range into timestamps, runs Strategy One,
// and returns a compact execution response.
func BacktestStrategyOne(c echo.Context) error {
	params, statusCode, err := parseBacktestParams(c)
	if err != nil {
		return c.JSON(statusCode, map[string]string{"error": err.Error()})
	}

	result, err := params.ScalpingStrategyOneGPT()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message": "Backtest executed successfully",
		"backtest_params": map[string]interface{}{
			"coin":              params.Coin,
			"start_date":        params.StartDate,
			"end_date":          params.EndDate,
			"start_timestamp":   params.StartTimestamp,
			"end_timestamp":     params.EndTimestamp,
			"capital":           params.Capital,
			"position_value":    params.PositionValue,
			"comp_interest":     params.CompInterest,
			"capital_mode_hint": capitalModeHint(params.CompInterest),
		},
		"result": result,
	})
}

// ====================================
// Request Binding and Validation
// ====================================
// parseBacktestParams binds and normalizes the request body into BacktestParams.
//
// BacktestParams is the initial setup for the simulation:
// - It defines date range and timestamps for historical candles.
// - It defines money/risk controls (capital, leverage, stop-loss, take-profit).
// - It includes comp_interest to run with fixed capital or compounding behavior.
// - Indicator selection is strategy-defined for now (not request-driven yet).
func parseBacktestParams(c echo.Context) (*backtesting.BacktestParams, int, error) {
	var params backtesting.BacktestParams

	if err := c.Bind(&params); err != nil {
		return nil, http.StatusBadRequest, fmt.Errorf("invalid input payload")
	}

	if err := params.SetTimestamps(); err != nil {
		return nil, http.StatusBadRequest, err
	}

	return &params, http.StatusOK, nil
}

// ====================================
// Response Helpers
// ====================================
func capitalModeHint(compInterest float64) string {
	if compInterest > 0 {
		return "Compounding capital mode"
	}

	return "Fixed capital mode"
}
