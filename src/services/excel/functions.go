package excel

import (
	"fmt"

	"github.com/xuri/excelize/v2"
)

// ====================================
// Excel Helpers
// ====================================
// getExcelColumnName converts a 1-based column index to Excel letters.
func getExcelColumnName(n int) string {
	columnName := ""
	for n > 0 {
		n--
		columnName = string(rune('A'+(n%26))) + columnName
		n /= 26
	}
	return columnName
}

// CompileAnalysisToExcel writes summary metrics and formulas in the analysis sheet.
func CompileAnalysisToExcel(
	excelFile *excelize.File,
	sheetName string,
	startDate string,
	endDate string,
	totalPositions,

	totalLongPositions int,
	totalShortPositions int,
	initialCapital float64,
	montlyInterest float64,

	totalInvested float64,
	totalPnlLong float64,
	totalPnlShort float64,

	totalRows int) error {
	_ = excelFile.SetCellValue(sheetName, "B2", startDate)
	_ = excelFile.SetCellValue(sheetName, "B3", endDate)
	_ = excelFile.SetCellValue(sheetName, "B4", totalPositions)

	_ = excelFile.SetCellValue(sheetName, "E1", totalLongPositions)
	_ = excelFile.SetCellValue(sheetName, "E2", totalShortPositions)
	_ = excelFile.SetCellValue(sheetName, "E3", initialCapital)
	_ = excelFile.SetCellValue(sheetName, "E4", montlyInterest)

	// Summary PnL values.
	_ = excelFile.SetCellValue(sheetName, "H1", totalInvested)
	_ = excelFile.SetCellValue(sheetName, "H2", totalPnlLong)
	_ = excelFile.SetCellValue(sheetName, "H3", totalPnlShort)

	// Formula: total PnL from position rows.
	formula := fmt.Sprintf("SUM(K6:K%d)", totalRows)
	err := excelFile.SetCellFormula(sheetName, "H4", formula)
	if err != nil {
		return fmt.Errorf("error setting formula in cell H4: %v", err)
	}

	return nil
}

// setAnalysisValue writes static summary labels and applies styles.
func setAnalysisValue(f *excelize.File, sheetName string) error {
	// Styles
	Borders, _ := GetBordersStyle(f)
	YellowBorders, _ := GetYellowBordersStyle(f)

	// Summary block A/B
	f.SetCellValue(sheetName, "A1", "Currency")
	f.SetCellValue(sheetName, "A2", "Start Date")
	f.SetCellValue(sheetName, "A3", "End Date")
	f.SetCellValue(sheetName, "A4", "Total Positions")
	if err := f.SetCellStyle(sheetName, "A1", "A4", YellowBorders); err != nil {
		return fmt.Errorf("error applying style to A1:A4: %w", err)
	}
	if err := f.SetCellStyle(sheetName, "B1", "B4", Borders); err != nil {
		return fmt.Errorf("error applying style to B1:B4: %w", err)
	}

	// Summary block D/E
	f.SetCellValue(sheetName, "D1", "Total Long Positions")
	f.SetCellValue(sheetName, "D2", "Total Short Positions")
	f.SetCellValue(sheetName, "D3", "Initial Capital")
	f.SetCellValue(sheetName, "D4", "Monthly Interest")
	if err := f.SetCellStyle(sheetName, "D1", "D4", YellowBorders); err != nil {
		return fmt.Errorf("error applying style to D1:D4: %w", err)
	}
	if err := f.SetCellStyle(sheetName, "E1", "E4", Borders); err != nil {
		return fmt.Errorf("error applying style to E1:E4: %w", err)
	}

	// Summary block G/H
	f.SetCellValue(sheetName, "G1", "Total Invested")
	f.SetCellValue(sheetName, "G2", "Total Pnl Long")
	f.SetCellValue(sheetName, "G3", "Total Pnl Short")
	f.SetCellValue(sheetName, "G4", "Total Pnl")
	if err := f.SetCellStyle(sheetName, "G1", "G4", YellowBorders); err != nil {
		return fmt.Errorf("error applying style to G1:G4: %w", err)
	}
	if err := f.SetCellStyle(sheetName, "H1", "H4", Borders); err != nil {
		return fmt.Errorf("error applying style to H1:H4: %w", err)
	}

	return nil
}

// SetAnalysisHeaders writes row-6 headers and applies width/style.
func SetAnalysisHeaders(f *excelize.File, sheetName string, headers []string) error {
	// Styles
	YellowBorders, _ := GetYellowBordersStyle(f)

	for i, header := range headers {
		columnName := getExcelColumnName(i + 1)
		cell := fmt.Sprintf("%s6", columnName)

		// Header text.
		if err := f.SetCellValue(sheetName, cell, header); err != nil {
			return fmt.Errorf("error setting headers: %w", err)
		}

		// Column width: narrower for index column.
		var columnWidth float64
		if i == 0 {
			columnWidth = 7
		} else {
			columnWidth = 25
		}

		if err := f.SetColWidth(sheetName, columnName, columnName, columnWidth); err != nil {
			return fmt.Errorf("error setting width for column %s: %v", columnName, err)
		}

		// Apply header style.
		if err := f.SetCellStyle(sheetName, cell, cell, YellowBorders); err != nil {
			return fmt.Errorf("error applying style to cell %s: %w", cell, err)
		}
	}

	return nil
}
