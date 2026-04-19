package server

import "cripty-bot/src/controllers/analysis"

// ===== Route Registration =====
// StartRoutes registers all controller endpoints into the server.
func StartRoutes() {
	analysis.AnalysisController(server)
}
