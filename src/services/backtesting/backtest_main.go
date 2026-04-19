package backtesting

import (
	chart_image "cripty-bot/src/services/chart"
	"cripty-bot/src/services/excel"
	"fmt"
	"log"
	"path/filepath"
	"strings"
)

// ====================================
// Backtest Orchestration
// ====================================
// ScalpingStrategyOneGPT executes the selected strategy,
// writes the full trade log to Excel, and generates chart artifacts.
func (b *BacktestParams) ScalpingStrategyOneGPT() (*BacktestResult, error) {
	// ====================================
	// Output Headers
	// ====================================
	headers := []string{
		"Nº",
		"Readable Start",
		"Readable End",
		"Position",
		"Entry Price",
		"Take Profit (%)",
		"Stop Loss (%)",
		"Take Profit (Price)",
		"Stop Loss (Price)",
		"Risk Reward Ratio",
		"Final Profit (USD)",
		"N. Contracts",
		"Position Value",
		"Account Value",
		"Timestamp Start",
		"Timestamp End",
		"Detected Markets",
	}

	// ====================================
	// Output Initialization
	// ====================================
	chart_image.CreateOrReplaceChartsFolder()
	excelFile, err := excel.CreateOrReplaceExcel(b.Coin, headers)
	if err != nil {
		return nil, err
	}

	// ====================================
	// Strategy Execution
	// ====================================
	positions, final_capital, total_invest, err := b.BT2_ObtainPositions()
	if err != nil {
		return nil, err
	}

	fmt.Println("Posiciones abiertas encontradas:")
	totalProfit := 0.0

	// ====================================
	// Aggregation Metrics
	// ====================================
	totalPositions := len(positions)
	totalLongPositions := 0
	totalShortPositions := 0
	totalPnlLong := 0.0
	totalPnlShort := 0.0

	totalRows := 7

	// ====================================
	// Excel Population
	// ====================================
	sheetName := "Analysis"
	_ = excelFile.SetCellValue(sheetName, "B1", b.Coin)
	for index, pos := range positions {
		fmt.Printf("\n[Position #%d]\n", index+1)
		fmt.Printf(" Candle #%d\n", pos.Time.CandleIndexStart+1)
		fmt.Printf("  Type: %s\n", pos.Type)
		fmt.Printf("  Entry Time: %s\n", pos.Time.ReadableStartTime)
		fmt.Printf("  Close Time: %s\n", pos.Time.ReadableEndTime)
		fmt.Printf("  Entry Price: %.2f\n", pos.Price.EntryPrice)
		fmt.Printf("  Take Profit: %.2f\n", pos.Price.TakeProfit)
		fmt.Printf("  Stop Loss: %.4f\n", pos.Price.StopLoss)
		fmt.Printf("  Risk Reward: %.2f\n", pos.Price.RiskRewardRatio)
		fmt.Printf("  Contracts: %.2f\n", pos.Contracts)
		fmt.Printf("  Position Value: %.2f\n", pos.Value)
		fmt.Printf("  Profit: %.2f\n", pos.AccountMetrics.Profit)

		totalProfit += pos.AccountMetrics.Profit

		fmt.Printf("  Profit (%%): %+f%%\n", pos.AccountMetrics.Profit/pos.Value*100)
		fmt.Printf("  Cumul Profit: %.2f\n", totalProfit)
		fmt.Println("-----------------------------------")

		if pos.Type == "Long" {
			totalLongPositions++
			totalPnlLong += pos.AccountMetrics.Profit
		} else if pos.Type == "Short" {
			totalShortPositions++
			totalPnlShort += pos.AccountMetrics.Profit
		}

		_ = excelFile.SetCellValue(sheetName, fmt.Sprintf("A%d", totalRows), index+1)
		_ = excelFile.SetCellValue(sheetName, fmt.Sprintf("B%d", totalRows), pos.Time.ReadableStartTime)
		_ = excelFile.SetCellValue(sheetName, fmt.Sprintf("C%d", totalRows), pos.Time.ReadableEndTime)
		_ = excelFile.SetCellValue(sheetName, fmt.Sprintf("D%d", totalRows), pos.Type)
		_ = excelFile.SetCellValue(sheetName, fmt.Sprintf("E%d", totalRows), pos.Price.EntryPrice)

		_ = excelFile.SetCellValue(sheetName, fmt.Sprintf("F%d", totalRows), pos.Price.TPPercentage)
		_ = excelFile.SetCellValue(sheetName, fmt.Sprintf("G%d", totalRows), pos.Price.SLPercentage)
		_ = excelFile.SetCellValue(sheetName, fmt.Sprintf("H%d", totalRows), pos.Price.TakeProfit)
		_ = excelFile.SetCellValue(sheetName, fmt.Sprintf("I%d", totalRows), pos.Price.StopLoss)
		_ = excelFile.SetCellValue(sheetName, fmt.Sprintf("J%d", totalRows), pos.Price.RiskRewardRatio)

		_ = excelFile.SetCellValue(sheetName, fmt.Sprintf("K%d", totalRows), pos.AccountMetrics.Profit)

		_ = excelFile.SetCellValue(sheetName, fmt.Sprintf("L%d", totalRows), pos.Contracts)
		_ = excelFile.SetCellValue(sheetName, fmt.Sprintf("M%d", totalRows), pos.Value)
		_ = excelFile.SetCellValue(sheetName, fmt.Sprintf("N%d", totalRows), pos.AccountMetrics.AccountValue)

		_ = excelFile.SetCellValue(sheetName, fmt.Sprintf("O%d", totalRows), pos.Time.StartTimestamp)
		_ = excelFile.SetCellValue(sheetName, fmt.Sprintf("P%d", totalRows), pos.Time.EndTimestamp)

		marketTypesStr := strings.Join(MapMarketTypesToString(pos.MarketType), ", ")
		_ = excelFile.SetCellValue(sheetName, fmt.Sprintf("Q%d", totalRows), marketTypesStr)

		red, _ := excel.GetRedStyle(excelFile)
		green, _ := excel.GetGreenStyle(excelFile)

		profitCell := fmt.Sprintf("K%d", totalRows)
		if pos.AccountMetrics.Profit < 0 {
			_ = excelFile.SetCellStyle(sheetName, profitCell, profitCell, red)
		} else {
			_ = excelFile.SetCellStyle(sheetName, profitCell, profitCell, green)
		}

		totalRows++
	}

	// ====================================
	// Final Summary and Save
	// ====================================
	fmt.Printf("\nTotal Invest: %.2f\n", total_invest)
	fmt.Printf("Pnl Long: %.2f\n", totalPnlLong)
	fmt.Printf("Pnl Short: %.2f\n", totalPnlShort)
	fmt.Printf("\nFinal Capital (PnL): %.2f\n\n\n", final_capital)

	excel.CompileAnalysisToExcel(excelFile,
		sheetName,
		parseTimestampToDate(b.StartTimestamp),
		parseTimestampToDate(b.EndTimestamp),
		totalPositions,

		totalLongPositions,
		totalShortPositions,
		b.Capital,
		b.CompInterest,

		total_invest,
		totalPnlLong,
		totalPnlShort,
		totalRows)
	if err := excelFile.SaveAs(filepath.Join("src", "excel_result", fmt.Sprintf("Cripty_analysis_scalping_%s.xlsx", b.Coin))); err != nil {
		log.Fatalf("Error saving Excel file: %v", err)
	}
	fmt.Println("Archivo Excel actualizado exitosamente.")
	return nil, nil
}
