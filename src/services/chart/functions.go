package chart_image

import "time"

// ====================================
// Time Formatting Helpers
// ====================================
func timestampToDateTime(timestamp int64) string {
	t := time.UnixMilli(timestamp).UTC()
	return t.Format("02/01/2006 15:04:05")
}
