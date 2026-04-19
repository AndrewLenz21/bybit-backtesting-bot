package chart_image

import (
	bybit_service "cripty-bot/src/services/bybit"
	"fmt"
	"math"
	"os"
	"strings"

	"github.com/go-echarts/go-echarts/v2/charts"
	"github.com/go-echarts/go-echarts/v2/opts"
)

// ====================================
// KLine Chart Rendering
// ====================================
func GenerateKLineChart(
	candles []bybit_service.Candle,
	positionType string,
	entryPrice, takeProfit, stopLoss float64,
	readableStartDate string,
	support15m, resistance15m, support1h, resistance1h float64,
	outputFolder string,
	positionNumber int,
) error {
	_ = support15m
	_ = resistance15m
	_ = support1h
	_ = resistance1h

	// Build K-line data and X axis labels.
	klineData := make([]opts.KlineData, len(candles))
	xAxis := make([]string, len(candles))

	for i, candle := range candles {
		klineData[i] = opts.KlineData{
			Value: [4]float64{candle.OpenPrice, candle.ClosePrice, candle.LowPrice, candle.HighPrice},
		}
		xAxis[i] = timestampToDateTime(candle.StartTime)
	}

	// Configure base K-line chart.
	kline := charts.NewKLine()
	kline.SetGlobalOptions(
		charts.WithTitleOpts(opts.Title{
			Title: fmt.Sprintf("%s-%s", positionType, readableStartDate),
		}),
		charts.WithXAxisOpts(opts.XAxis{
			Type:        "category",
			SplitNumber: 20,
		}),
		charts.WithYAxisOpts(opts.YAxis{
			Type:  "value",
			Scale: opts.Bool(true),
		}),
		charts.WithDataZoomOpts(opts.DataZoom{
			Start:      10,
			End:        100,
			XAxisIndex: []int{0},
		}),
	)

	// Add candlestick series.
	kline.SetXAxis(xAxis).AddSeries("Candlestick", klineData, charts.WithItemStyleOpts(opts.ItemStyle{Color: "#00da3c", Color0: "#ec0000", BorderColor: "#00a328", BorderColor0: "#9c0000"}))

	// Build entry/TP/SL horizontal lines starting from detected entry index.
	entryPriceData := make([]opts.LineData, 0, len(candles))
	takeProfitData := make([]opts.LineData, 0, len(candles))
	stopLossData := make([]opts.LineData, 0, len(candles))
	startedIndex := -1
	for i, candle := range candles {
		if startedIndex == -1 && math.Abs(candle.OpenPrice-entryPrice) < 0.0001 {
			startedIndex = i
		}

		if startedIndex != -1 && i >= startedIndex {
			entryPriceData = append(entryPriceData, lineDataPoint(candle.StartTime, entryPrice))
			takeProfitData = append(takeProfitData, lineDataPoint(candle.StartTime, takeProfit))
			stopLossData = append(stopLossData, lineDataPoint(candle.StartTime, stopLoss))
		} else {
			entryPriceData = append(entryPriceData, lineDataPoint(candle.StartTime, nil))
			takeProfitData = append(takeProfitData, lineDataPoint(candle.StartTime, nil))
			stopLossData = append(stopLossData, lineDataPoint(candle.StartTime, nil))
		}
	}

	// Overlay position lines on top of the candlestick chart.
	entryPriceLine := createLineSeries("Entry Price", entryPriceData, "blue")
	takeProfitLine := createLineSeries("Take Profit", takeProfitData, "green")
	stopLossLine := createLineSeries("Stop Loss", stopLossData, "red")

	kline.Overlap(entryPriceLine)
	kline.Overlap(takeProfitLine)
	kline.Overlap(stopLossLine)

	// Sanitize timestamp for a valid filename.
	sanitizedStartDate := readableStartDate
	sanitizedStartDate = strings.ReplaceAll(sanitizedStartDate, ":", "-")
	sanitizedStartDate = strings.ReplaceAll(sanitizedStartDate, " ", "_")

	// Render chart to HTML file.
	fileName := fmt.Sprintf("%d.%s_%s.html", positionNumber, positionType, sanitizedStartDate)
	outputPath := fmt.Sprintf("%s/%s", outputFolder, fileName)

	f, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("error creating file: %w", err)
	}
	defer f.Close()

	return kline.Render(f)
}

func lineDataPoint(timestamp int64, value interface{}) opts.LineData {
	return opts.LineData{
		Name:  timestampToDateTime(timestamp),
		Value: value,
	}
}

func createLineSeries(seriesName string, data []opts.LineData, color string) *charts.Line {
	line := charts.NewLine()
	line.AddSeries(seriesName, data).SetSeriesOptions(
		charts.WithLineChartOpts(opts.LineChart{
			ShowSymbol:   opts.Bool(true),
			Smooth:       opts.Bool(true),
			ConnectNulls: opts.Bool(true),
		}),
		charts.WithItemStyleOpts(opts.ItemStyle{Color: color}),
	)

	return line
}
