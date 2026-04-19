# Cripty Backtest Bot

Backtesting engine for crypto technical strategies using historical Bybit candles.

It runs multi-timeframe simulations, computes indicators from OHLCV data, executes strategy rules, and exports results to Excel plus HTML charts.

## Project Reference

This project evolved from our earlier Golang learning project:

- https://github.com/AndrewLenz21/telegram-bybit-trading-bot

We reused part of the architecture patterns (especially in `config`) and applied them to a dedicated backtesting workflow.

## Project Flow

1. **Request entry**: `src/controllers/analysis/controller.go` receives `BacktestParams`.
2. **Input normalization**: `src/services/backtesting/input_params.go` converts dates into timestamps.
3. **Candle loading**: `src/services/bybit/client.go` and `src/services/bybit/market_kline.go` fetch Bybit candles.
4. **Indicator computation**: `src/services/bybit/indicators.go` calculates indicator values from fetched candles.
5. **Strategy execution**: `src/services/backtesting/bt_1.go` and `src/services/backtesting/bt_2.go` open/close positions.
6. **Position lifecycle and capital updates**: `src/services/backtesting/handle_positions.go`.
7. **Outputs**:
   - Excel report via `src/services/excel/*`
   - HTML chart files via `src/services/chart/*`

## Key Packages

```text
src/
  config/
    bybit/              # API keys/client initialization
    server/             # Echo server and route wiring
  controllers/
    analysis/           # Backtest endpoint(s)
  services/
    backtesting/        # Core strategy logic and execution loop
    bybit/              # Candle retrieval + indicator math + market regime helpers
    chart/              # Trade chart rendering (go-echarts HTML output)
    excel/              # Excel report creation, styles, summary formulas
  excel_result/
    images/             # Static images for docs/demo
    charts_images/      # Generated HTML charts
```

## Technical Indicators

Indicators are computed from historical candles (open, high, low, close, volume) after data retrieval.

- **EMA**: trend smoothing from close prices.
- **ATR**: volatility from True Range and smoothed ATR series.
- **RSI**: momentum from gains/losses, with optional EMA/SMA smoothing.
- **MACD**: fast/slow EMA spread + signal + histogram.
- **Stochastic**: %K/%D from rolling high-low windows.
- **Bollinger Bands**: moving average with standard deviation bands.
- **Ichimoku**: Tenkan, Kijun, Senkou A/B, Chikou, and favor classification.
- **Parabolic SAR**: trend-following stop/reversal points.
- **ADX (+DI/-DI)**: trend strength and directional movement.
- **VWMA**: volume-weighted moving average.

Main implementation: `src/services/bybit/indicators.go`

## Output Examples

Excel summary/report example:

![Excel Result](src/excel_result/images/excel_result.png)

Chart example:

![Chart Example](src/excel_result/images/chart_example.png)

## Notes

- Generated chart files are HTML (`src/excel_result/charts_images/*.html`).
- GitHub README does not render JS-interactive chart HTML inline; use images for inline previews.

## Final Outcome

After many strategy iterations and indicator combinations, we did not achieve consistent profitability.

- Some isolated periods reached around +30% in one year.
- The following year often turned negative.
- Across a 5-year scalping horizon, results were not robust enough.

Because of this, the project is now considered a learning project rather than an active trading system.
Its main value is improving our Golang skills through real-world architecture, data processing, and backtesting experimentation.
