package analysis

import (
	"github.com/labstack/echo/v4"
)

// ====================================
// Analysis Routes
// ====================================
// AnalysisController registers backtesting endpoints.
func AnalysisController(e *echo.Echo) {
	e.POST("/StrategyOneGPT", BacktestStrategyOne)
}
