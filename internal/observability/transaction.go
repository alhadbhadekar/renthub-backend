package observability

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const TransactionHeader = "X-Transaction-ID"

func SetTransactionID(c *gin.Context) {
	tx := c.GetHeader(TransactionHeader)
	if tx == "" {
		tx = uuid.New().String()
	}
	c.Set(TransactionHeader, tx)
	c.Writer.Header().Set(TransactionHeader, tx)
}

func GetTransactionID(c *gin.Context) string {
	if val, exists := c.Get(TransactionHeader); exists {
		if tx, ok := val.(string); ok {
			return tx
		}
	}
	return "unknown"
}
