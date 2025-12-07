package middleware

import (
	"net/http"
	"os"

	"rental-backend/internal/observability"

	"github.com/gin-gonic/gin"
)

func AdminOnly() gin.HandlerFunc {
	return func(c *gin.Context) {

		adminToken := c.GetHeader("X-Admin-Token")

		secret := os.Getenv("ADMIN_SECRET")
		if secret == "" {
			secret = "dev-secret"

			observability.Security(
				c,
				http.StatusInternalServerError,
				"ADMIN_SECRET_MISSING",
				"ADMIN_SECRET not set — using dev fallback",
			)
		}

		// ✅ MISSING TOKEN  → METRIC HERE
		if adminToken == "" {

			// ✅ PROMETHEUS METRIC
			observability.AdminAuthFailures.
				WithLabelValues("missing_token").
				Inc()

			observability.Security(
				c,
				http.StatusUnauthorized,
				"ADMIN_TOKEN_MISSING",
				"Admin token is required",
			)

			observability.RespondWithError(
				c,
				http.StatusUnauthorized,
				"ADMIN_TOKEN_MISSING",
				"Admin token is required",
			)
			return
		}

		// ✅ INVALID TOKEN  → METRIC HERE
		if adminToken != secret {

			// ✅ PROMETHEUS METRIC
			observability.AdminAuthFailures.
				WithLabelValues("invalid_token").
				Inc()

			observability.Security(
				c,
				http.StatusUnauthorized,
				"ADMIN_TOKEN_INVALID",
				"Invalid admin token",
			)

			observability.RespondWithError(
				c,
				http.StatusUnauthorized,
				"ADMIN_TOKEN_INVALID",
				"Invalid admin token",
			)
			return
		}

		// ✅ SUCCESS
		observability.Security(
			c,
			http.StatusOK,
			"ADMIN_ACCESS_GRANTED",
			"Admin access granted",
		)

		c.Next()
	}
}
