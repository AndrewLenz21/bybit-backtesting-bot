package chart_image

import (
	"fmt"
	"os"
	"path/filepath"
)

// ====================================
// Chart Output Folder Management
// ====================================
// CreateOrReplaceChartsFolder recreates the chart output folder.
func CreateOrReplaceChartsFolder() (string, error) {
	// Destination folder for generated chart files.
	targetFolder := filepath.Join("src", "excel_result", "charts_images")

	// Remove existing folder and contents when present.
	if _, err := os.Stat(targetFolder); !os.IsNotExist(err) {
		if err := os.RemoveAll(targetFolder); err != nil {
			return "", fmt.Errorf("error removing existing folder: %w", err)
		}
	}

	// Create a fresh folder.
	if err := os.MkdirAll(targetFolder, os.ModePerm); err != nil {
		return "", fmt.Errorf("error creating the folder: %w", err)
	}

	return targetFolder, nil
}
