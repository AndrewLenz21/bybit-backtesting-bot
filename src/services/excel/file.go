package excel

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/xuri/excelize/v2"
)

// ====================================
// Excel File Creation
// ====================================
// CreateOrReplaceExcel recreates the analysis workbook for the selected coin.
func CreateOrReplaceExcel(coin string, headers []string) (*excelize.File, error) {
	// Build output file path.
	filename := fmt.Sprintf("Cripty_analysis_scalping_%s.xlsx", coin)
	excelPath := filepath.Join("src", "excel_result", filename)

	// Remove previous file if it exists.
	if _, err := os.Stat(excelPath); err == nil {
		if err := os.Remove(excelPath); err != nil {
			return nil, fmt.Errorf("error deleting existing file: %w", err)
		}
		fmt.Println("File deleted successfully")
	}

	// Create workbook and analysis sheet.
	f := excelize.NewFile()
	sheetName := "Analysis"
	index, err := f.NewSheet(sheetName)
	if err != nil {
		return nil, fmt.Errorf("error creating sheet: %w", err)
	}

	// Remove default sheet and set active sheet.
	if err := f.DeleteSheet("Sheet1"); err != nil {
		return nil, fmt.Errorf("error deleting Sheet1: %w", err)
	}
	f.SetActiveSheet(index)

	// Fill summary labels and headers.
	if err := setAnalysisValue(f, sheetName); err != nil {
		return nil, fmt.Errorf("error with Analysis Data: %w", err)
	}
	if err := SetAnalysisHeaders(f, sheetName, headers); err != nil {
		return nil, fmt.Errorf("error with Analysis Data: %w", err)
	}

	return f, nil
}
