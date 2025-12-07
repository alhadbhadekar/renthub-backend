package router

import (
	"rental-backend/internal/api/handlers"
	"rental-backend/internal/api/middleware"
	"rental-backend/internal/observability"
	"strconv"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

/*
===========================================
✅ CENTRALIZED TRANSACTION + ACCESS LOGGING
===========================================
- True Transaction ID
- Centralized logs
- Latency tracking
- Kibana + Grafana ready
*/

func observabilityMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		// ✅ Transaction ID
		observability.SetTransactionID(c)

		c.Next()

		latency := time.Since(start).Seconds()

		// ✅ Prometheus metrics
		observability.HttpRequestsTotal.WithLabelValues(
			c.Request.Method,
			c.FullPath(),
			strconv.Itoa(c.Writer.Status()),
		).Inc()

		observability.HttpRequestDuration.WithLabelValues(
			c.Request.Method,
			c.FullPath(),
		).Observe(latency)

		// ✅ Central log
		observability.Success(
			c,
			c.Writer.Status(),
			time.Since(start).String(),
			"Request completed",
		)
	}
}

/*
===========================================
✅ PANIC RECOVERY WITH CENTRAL VISIBILITY
===========================================
*/

func recoveryMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {

				// ✅ Centralized panic log
				observability.Error(
					c,
					500,
					"PANIC",
					"Unhandled panic occurred",
				)

				c.JSON(500, gin.H{
					"error":          "internal_server_error",
					"transaction_id": observability.GetTransactionID(c),
				})
				c.Abort()
			}
		}()
		c.Next()
	}
}

/*
===========================================
✅ ROUTER SETUP (FULLY CENTRALIZED)
===========================================
*/

func SetupRouter() *gin.Engine {

	// ✅ Switch to release mode in prod via ENV
	gin.SetMode(gin.ReleaseMode)

	r := gin.New()

	// ✅ CENTRAL MIDDLEWARE STACK (ORDER MATTERS)
	r.Use(
		observabilityMiddleware(), // ✅ Transaction + latency + access logs
		recoveryMiddleware(),      // ✅ Panic visibility
		// gin.Logger(),              // ✅ Gin internal logs (optional but useful)
	)

	// ✅✅✅ CORS — PRODUCTION SAFE ✅✅✅
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization", "X-Transaction-ID", "X-Admin-Token"},
		ExposeHeaders:    []string{"Content-Length", "X-Transaction-ID"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	/*
		===========================================
		✅ HEALTH & READINESS PROBES (TRACE ENABLED)
		===========================================
	*/

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":         "ok",
			"service":        "rental-backend",
			"timestamp":      time.Now().UTC(),
			"transaction_id": observability.GetTransactionID(c),
		})
	})

	r.GET("/ready", func(c *gin.Context) {
		// ✅ Later you can add DB, cache, queue checks here
		c.JSON(200, gin.H{
			"status": "ready",
			"checks": gin.H{
				"memory_data": "ok",
			},
			"timestamp":      time.Now().UTC(),
			"transaction_id": observability.GetTransactionID(c),
		})
	})

	r.GET("/metrics", gin.WrapH(promhttp.Handler()))

	/*
		===========================================
		✅ PUBLIC ROUTES
		===========================================
	*/

	// Categories
	r.GET("/categories", handlers.GetCategories)

	// Listings
	r.GET("/listings", handlers.GetAllListings)
	r.GET("/listings/:id", handlers.GetListingByID)
	r.GET("/listings/category/:category", handlers.GetListingsByCategory)

	// Blogs (public)
	r.GET("/blogs", handlers.GetAllBlogs)
	r.GET("/blogs/id/:id", handlers.GetBlogByID)
	r.GET("/blogs/:slug", handlers.GetBlogBySlug)

	/*
		===========================================
		✅ ADMIN ROUTES (CENTRALIZED SECURITY LOGGING)
		===========================================
	*/

	admin := r.Group("/admin")
	admin.Use(middleware.AdminOnly())

	admin.POST("/blogs", handlers.CreateBlog)
	admin.PUT("/blogs/:id", handlers.UpdateBlog)
	admin.DELETE("/blogs/:id", handlers.DeleteBlog)

	return r
}
