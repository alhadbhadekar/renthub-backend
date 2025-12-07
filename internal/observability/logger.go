package observability

import (
	"encoding/json"
	"os"
	"time"

	"github.com/gin-gonic/gin"
)

/*
====================================
✅ STANDARD LOG EVENT (KIBANA SAFE)
====================================
✅ Emits PURE JSON ONLY
✅ No prefixes
✅ No timestamps injected by Go
✅ Filebeat-safe
*/

type LogEvent struct {
	Timestamp     string `json:"timestamp"`
	Level         string `json:"level"`
	Service       string `json:"service"`
	TransactionID string `json:"transaction_id"`
	Method        string `json:"method"`
	Path          string `json:"path"`
	Status        int    `json:"status,omitempty"`
	Latency       string `json:"latency,omitempty"`
	IP            string `json:"ip,omitempty"`
	Code          string `json:"code,omitempty"`
	Message       string `json:"message"`
}

const ServiceName = "rental-backend"

/*
====================================
✅ CORE LOGGING FUNCTIONS
====================================
*/

func Info(c *gin.Context, message string) {
	logEvent("INFO", c, 0, "", message, "")
}

func Success(c *gin.Context, status int, latency string, message string) {
	logEvent("SUCCESS", c, status, "", message, latency)
}

func Error(c *gin.Context, status int, code string, message string) {
	logEvent("ERROR", c, status, code, message, "")
}

func Security(c *gin.Context, status int, code string, message string) {
	logEvent("SECURITY", c, status, code, message, "")
}

/*
====================================
✅ INTERNAL PURE JSON LOGGER
====================================
✅ NO log.Printf
✅ NO timestamps added by Go
✅ NO formatting corruption
*/

func logEvent(level string, c *gin.Context, status int, code, message, latency string) {

	event := LogEvent{
		Timestamp:     time.Now().UTC().Format(time.RFC3339),
		Level:         level,
		Service:       ServiceName,
		TransactionID: GetTransactionID(c),
		Method:        c.Request.Method,
		Path:          c.FullPath(),
		Status:        status,
		Latency:       latency,
		IP:            c.ClientIP(),
		Code:          code,
		Message:       message,
	}

	encoder := json.NewEncoder(os.Stdout)
	encoder.SetEscapeHTML(false)

	_ = encoder.Encode(event) // ✅ PURE JSON PER LINE
}
