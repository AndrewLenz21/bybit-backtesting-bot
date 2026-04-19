package excel

import (
	"fmt"

	"github.com/xuri/excelize/v2"
)

const (
	colorBorder = "000000"
	colorYellow = "F0F797"
	colorGreen  = "B0F896"
	colorRed    = "F6AE8E"
)

// ====================================
// Excel Style Builders
// ====================================
func borderedStyle(fillColor string, bold bool) *excelize.Style {
	style := &excelize.Style{
		Font: &excelize.Font{
			Bold: bold,
			Size: 12,
		},
		Alignment: &excelize.Alignment{
			Horizontal: "center",
			Vertical:   "center",
		},
		Border: []excelize.Border{
			{Type: "left", Color: colorBorder, Style: 1},
			{Type: "right", Color: colorBorder, Style: 1},
			{Type: "top", Color: colorBorder, Style: 1},
			{Type: "bottom", Color: colorBorder, Style: 1},
		},
	}

	if fillColor != "" {
		style.Fill = excelize.Fill{
			Type:    "pattern",
			Color:   []string{fillColor},
			Pattern: 1,
		}
	}

	return style
}

func fillOnlyStyle(fillColor string) *excelize.Style {
	return &excelize.Style{
		Fill: excelize.Fill{
			Type:    "pattern",
			Color:   []string{fillColor},
			Pattern: 1,
		},
		Font: &excelize.Font{Size: 12},
	}
}

// GetBordersStyle returns a centered text style with borders.
func GetBordersStyle(f *excelize.File) (int, error) {
	style, err := f.NewStyle(borderedStyle("", false))
	if err != nil {
		return 0, fmt.Errorf("error creating border style: %w", err)
	}
	return style, nil
}

// GetYellowBordersStyle returns yellow header style with borders.
func GetYellowBordersStyle(f *excelize.File) (int, error) {
	style, err := f.NewStyle(borderedStyle(colorYellow, true))
	if err != nil {
		return 0, fmt.Errorf("error creating yellow border style: %w", err)
	}
	return style, nil
}

// GetGreenBordersStyle returns green style with borders.
func GetGreenBordersStyle(f *excelize.File) (int, error) {
	style, err := f.NewStyle(borderedStyle(colorGreen, true))
	if err != nil {
		return 0, fmt.Errorf("error creating green border style: %w", err)
	}
	return style, nil
}

// GetRedBordersStyle returns red style with borders.
func GetRedBordersStyle(f *excelize.File) (int, error) {
	style, err := f.NewStyle(borderedStyle(colorRed, true))
	if err != nil {
		return 0, fmt.Errorf("error creating red border style: %w", err)
	}
	return style, nil
}

// GetGreenStyle returns a plain green fill style.
func GetGreenStyle(f *excelize.File) (int, error) {
	style, err := f.NewStyle(fillOnlyStyle(colorGreen))
	if err != nil {
		return 0, fmt.Errorf("error creating green style: %w", err)
	}
	return style, nil
}

// GetRedStyle returns a plain red fill style.
func GetRedStyle(f *excelize.File) (int, error) {
	style, err := f.NewStyle(fillOnlyStyle(colorRed))
	if err != nil {
		return 0, fmt.Errorf("error creating red style: %w", err)
	}
	return style, nil
}
