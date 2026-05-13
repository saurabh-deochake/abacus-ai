package api

import (
	"github.com/gin-gonic/gin"
	"github.com/saurabh-deochake/abacus-ai/go/internal/api/handlers"
)

// Route defines an API endpoint
type Route struct {
	Method      string
	Path        string
	Handler     gin.HandlerFunc
	Description string
}

// SetupRoutes registers all API routes on the given Gin engine
func SetupRoutes(r *gin.Engine) {
	// Spend endpoints
	r.GET("/api/v1/spend", handlers.HandleListSpend)
	r.GET("/api/v1/spend/summary", handlers.HandleSpendSummary)
	r.GET("/api/v1/spend/team/:id", handlers.HandleTeamSpend)

	// Budget endpoints
	r.GET("/api/v1/budgets", handlers.HandleListBudgets)
	r.POST("/api/v1/budgets", handlers.HandleCreateBudget)
	r.PUT("/api/v1/budgets/:id", handlers.HandleUpdateBudget)
	r.DELETE("/api/v1/budgets/:id", handlers.HandleDeleteBudget)
	r.POST("/api/v1/budgets/:id/calculate", handlers.HandleCalculateCRB)
	r.POST("/api/v1/budgets/:id/check-enforcement", handlers.HandleCheckBudgetEnforcement)

	// Routing endpoints
	r.GET("/api/v1/routing/config", handlers.HandleGetRoutingConfig)
	r.PUT("/api/v1/routing/config", handlers.HandleUpdateRoutingConfig)
	r.POST("/api/v1/routing/decide", handlers.HandleRouteRequest)
	r.GET("/api/v1/routing/bandit/stats", handlers.HandleBanditStats)

	// Anomaly endpoints
	r.GET("/api/v1/anomalies", handlers.HandleListAnomalies)
	r.POST("/api/v1/anomalies/dismiss", handlers.HandleDismissAnomaly)
	r.POST("/api/v1/anomalies/run-detection", handlers.HandleRunDetection)

	// Forecast endpoints
	r.POST("/api/v1/forecast/predict", handlers.HandlePredictSpend)
	r.GET("/api/v1/forecast/:id", handlers.HandleGetForecast)

	// Cache endpoints
	r.POST("/api/v1/cache/store", handlers.HandleCacheStore)
	r.POST("/api/v1/cache/retrieve", handlers.HandleCacheRetrieve)
	r.GET("/api/v1/cache/stats", handlers.HandleCacheStats)
}
