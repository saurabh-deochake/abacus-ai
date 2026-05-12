package api

import (
	"net/http"
)

// Route defines an API endpoint
type Route struct {
	Method      string
	Path        string
	Handler     http.HandlerFunc
	Description string
}

// GetAllRoutes returns all API route definitions
func GetAllRoutes() []Route {
	return []Route{
		// Spend endpoints
		{Method: "GET", Path: "/api/v1/spend", Handler: handleListSpend, Description: "List spend events"},
		{Method: "GET", Path: "/api/v1/spend/summary", Handler: handleSpendSummary, Description: "Get spend summary"},
		{Method: "GET", Path: "/api/v1/spend/team/:id", Handler: handleTeamSpend, Description: "Get team spend"},

		// Budget endpoints
		{Method: "GET", Path: "/api/v1/budgets", Handler: handleListBudgets, Description: "List budgets"},
		{Method: "POST", Path: "/api/v1/budgets", Handler: handleCreateBudget, Description: "Create budget"},
		{Method: "PUT", Path: "/api/v1/budgets/:id", Handler: handleUpdateBudget, Description: "Update budget"},
		{Method: "DELETE", Path: "/api/v1/budgets/:id", Handler: handleDeleteBudget, Description: "Delete budget"},

		// Routing endpoints
		{Method: "GET", Path: "/api/v1/routing/config", Handler: handleGetRoutingConfig, Description: "Get routing config"},
		{Method: "PUT", Path: "/api/v1/routing/config", Handler: handleUpdateRoutingConfig, Description: "Update routing config"},

		// Anomaly endpoints
		{Method: "GET", Path: "/api/v1/anomalies", Handler: handleListAnomalies, Description: "List anomalies"},
		{Method: "POST", Path: "/api/v1/anomalies/dismiss", Handler: handleDismissAnomaly, Description: "Dismiss anomaly"},

		// Forecast endpoints
		{Method: "POST", Path: "/api/v1/forecast/predict", Handler: handlePredictSpend, Description: "Trigger forecast"},
	}
}

// Empty handler stubs - to be implemented by backend-api agent
func handleListSpend(w http.ResponseWriter, r *http.Request) {}
func handleSpendSummary(w http.ResponseWriter, r *http.Request) {}
func handleTeamSpend(w http.ResponseWriter, r *http.Request) {}
func handleListBudgets(w http.ResponseWriter, r *http.Request) {}
func handleCreateBudget(w http.ResponseWriter, r *http.Request) {}
func handleUpdateBudget(w http.ResponseWriter, r *http.Request) {}
func handleDeleteBudget(w http.ResponseWriter, r *http.Request) {}
func handleGetRoutingConfig(w http.ResponseWriter, r *http.Request) {}
func handleUpdateRoutingConfig(w http.ResponseWriter, r *http.Request) {}
func handleListAnomalies(w http.ResponseWriter, r *http.Request) {}
func handleDismissAnomaly(w http.ResponseWriter, r *http.Request) {}
func handlePredictSpend(w http.ResponseWriter, r *http.Request) {}
