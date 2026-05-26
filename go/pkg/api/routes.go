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

// SetupRoutes registers all API routes on the given Gin engine with the provided app services.
func SetupRoutes(r *gin.Engine, app handlers.App) {
	// Spend endpoints
	r.GET("/api/v1/spend", handlers.HandleListSpend(app.Spend))
	r.GET("/api/v1/spend/summary", handlers.HandleSpendSummary(app.Spend))
	r.GET("/api/v1/spend/team/:id", handlers.HandleTeamSpend(app.Spend))

	// Budget endpoints
	r.GET("/api/v1/budgets", handlers.HandleListBudgets(app.Budget))
	r.POST("/api/v1/budgets", handlers.HandleCreateBudget(app.Budget))
	r.PUT("/api/v1/budgets/:id", handlers.HandleUpdateBudget(app.Budget))
	r.DELETE("/api/v1/budgets/:id", handlers.HandleDeleteBudget(app.Budget))
	r.POST("/api/v1/budgets/:id/calculate", handlers.HandleCalculateCRB(app.Budget))
	r.POST("/api/v1/budgets/:id/check-enforcement", handlers.HandleCheckBudgetEnforcement(app.Budget))

	// Routing endpoints
	r.GET("/api/v1/routing/config", handlers.HandleGetRoutingConfig(app.Routing))
	r.PUT("/api/v1/routing/config", handlers.HandleUpdateRoutingConfig(app.Routing))
	r.POST("/api/v1/routing/decide", handlers.HandleRouteRequest(app.Routing))
	r.GET("/api/v1/routing/bandit/stats", handlers.HandleBanditStats(app.Routing))

	// Anomaly endpoints
	r.GET("/api/v1/anomalies", handlers.HandleListAnomalies(app.Anomaly))
	r.POST("/api/v1/anomalies/dismiss", handlers.HandleDismissAnomaly(app.Anomaly))
	r.POST("/api/v1/anomalies/run-detection", handlers.HandleRunDetection(app.Anomaly))

	// Forecast endpoints
	r.POST("/api/v1/forecast/predict", handlers.HandlePredictSpend(app.Forecast))
	r.GET("/api/v1/forecast/:id", handlers.HandleGetForecast(app.Forecast))

	// Cache endpoints
	r.POST("/api/v1/cache/store", handlers.HandleCacheStore(app.CacheSvc))
	r.POST("/api/v1/cache/retrieve", handlers.HandleCacheRetrieve(app.CacheSvc))
	r.GET("/api/v1/cache/stats", handlers.HandleCacheStats(app.CacheSvc))
}
