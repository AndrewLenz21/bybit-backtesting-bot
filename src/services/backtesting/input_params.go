package backtesting

import (
	"fmt"
	"time"
)

// ====================================
// Input Parameters Normalization
// ====================================
// SetTimestamps parses StartDate/EndDate and stores them as Unix milliseconds.
func (b *BacktestParams) SetTimestamps() error {
	startTimestamp, err := parseDateToTimestamp(b.StartDate)
	if err != nil {
		return fmt.Errorf("invalid StartDate '%s': %w", b.StartDate, err)
	}

	endTimestamp, err := parseDateToTimestamp(b.EndDate)
	if err != nil {
		return fmt.Errorf("invalid EndDate '%s': %w", b.EndDate, err)
	}

	if endTimestamp <= startTimestamp {
		return fmt.Errorf("EndDate '%s' must be after StartDate '%s'", b.EndDate, b.StartDate)
	}

	b.StartTimestamp = startTimestamp
	b.EndTimestamp = endTimestamp

	return nil
}

// parseDateToTimestamp parses a dd/mm/yyyy date into Unix milliseconds.
func parseDateToTimestamp(date string) (int64, error) {
	layout := "02/01/2006"
	parsedTime, err := time.Parse(layout, date)
	if err != nil {
		return 0, err
	}

	return parsedTime.Unix() * 1000, nil
}
