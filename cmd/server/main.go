package main

import (
	"encoding/json"
	"os"
	"time"

	"rental-backend/internal/api/router"
	"rental-backend/internal/observability"
)

func logStartup(event map[string]any) {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetEscapeHTML(false)
	_ = encoder.Encode(event)
}

func main() {

	// ❌ REMOVE ALL log.SetPrefix / log.SetFlags
	// log.SetFlags(0)
	// log.SetPrefix("")
	// ✅ We only emit PURE JSON now

	// ✅ Read port from ENV (production safe)
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// ✅ Centralized startup log (PURE JSON)
	logStartup(map[string]any{
		"timestamp": time.Now().UTC().Format(time.RFC3339),
		"level":     "INFO",
		"service":   "rental-backend",
		"event":     "startup",
		"port":      port,
		"message":   "Server starting",
	})

	// ✅ Init Prometheus metrics
	observability.InitMetrics()

	// ✅ Setup router (with tracing, request IDs, logging, security)
	r := router.SetupRouter()

	// ✅ Startup complete log (PURE JSON)
	logStartup(map[string]any{
		"timestamp": time.Now().UTC().Format(time.RFC3339),
		"level":     "SUCCESS",
		"service":   "rental-backend",
		"event":     "startup_complete",
		"url":       "http://localhost:" + port,
		"message":   "Server is ready",
	})

	// ✅ Run server
	if err := r.Run(":" + port); err != nil {
		logStartup(map[string]any{
			"timestamp": time.Now().UTC().Format(time.RFC3339),
			"level":     "FATAL",
			"service":   "rental-backend",
			"event":     "startup_failed",
			"error":     err.Error(),
		})
		os.Exit(1)
	}
}
