package observability

import (
	"time"

	"github.com/gin-gonic/gin"
)

type APIError struct {
	Timestamp     string `json:"timestamp"`
	Path          string `json:"path"`
	Method        string `json:"method"`
	Status        int    `json:"status"`
	ErrorCode     string `json:"error_code"`
	Message       string `json:"message"`
	TransactionID string `json:"transaction_id"`
}

func RespondWithError(c *gin.Context, status int, code, message string) {

	errResp := APIError{
		Timestamp:     time.Now().UTC().Format(time.RFC3339),
		Path:          c.FullPath(),
		Method:        c.Request.Method,
		Status:        status,
		ErrorCode:     code,
		Message:       message,
		TransactionID: GetTransactionID(c),
	}

	Error(c, status, code, message)

	c.JSON(status, errResp)
	c.Abort()
}

func RespondOK(c *gin.Context, status int, payload any, message string, latency string) {
	Success(c, status, latency, message)
	c.JSON(status, payload)
}
