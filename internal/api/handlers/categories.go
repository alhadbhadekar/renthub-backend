package handlers

import (
	"net/http"

	"rental-backend/internal/data"
	"rental-backend/internal/observability"

	"github.com/gin-gonic/gin"
)

/*
===========================================
✅ GET /categories
===========================================
- Centralized observability
- Transaction ID propagated automatically
- Alert-grade error codes
*/

func GetCategories(c *gin.Context) {

	// ✅ Backend data unavailable
	if data.Categories == nil {
		observability.RespondWithError(
			c,
			http.StatusInternalServerError,
			"CATEGORY_DATA_UNAVAILABLE",
			"Category data source is unavailable",
		)
		return
	}

	// ✅ Empty dataset (alertable business signal)
	if len(data.Categories) == 0 {
		observability.RespondWithError(
			c,
			http.StatusNotFound,
			"CATEGORY_EMPTY",
			"No categories available",
		)
		return
	}

	// ✅ Success (central log + transaction-aware response)
	observability.RespondOK(
		c,
		http.StatusOK,
		data.Categories,
		"Fetched all categories successfully",
		"",
	)
}
