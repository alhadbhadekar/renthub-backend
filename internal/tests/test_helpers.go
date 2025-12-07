package tests

import (
	apiRouter "rental-backend/internal/api/router"

	"github.com/gin-gonic/gin"
)

func TestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	return apiRouter.SetupRouter()
}
