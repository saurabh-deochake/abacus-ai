package handlers

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/saurabh-deochake/abacus-ai/go/pkg/storage"
	"github.com/saurabh-deochake/abacus-ai/go/pkg/storage/repo"
)

// AnomalyService aggregates anomaly data access.
type AnomalyService struct {
	AnomalyRepo *repo.AnomalyRepo
	SpendRepo   *repo.SpendRepo
}

// HandleListAnomalies lists detected anomalies with optional filters.
func HandleListAnomalies(svc *AnomalyService) func(c *gin.Context) {
	return func(c *gin.Context) {
		teamID := c.Query("team_id")
		dismissed := c.DefaultQuery("dismissed", "")
		model := c.Query("model")

		var dismissedFilter *bool
		if dismissed != "" {
			parsed, err := strconv.ParseBool(dismissed)
			if err == nil {
				dismissedFilter = &parsed
			}
		}

		anomalies, err := svc.AnomalyRepo.List(teamID, dismissedFilter)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error(), "code": 500})
			return
		}

		// Filter by model if specified
		if model != "" {
			filtered := make([]storage.Anomaly, 0)
			for _, a := range anomalies {
				if a.Model == model {
					filtered = append(filtered, a)
				}
			}
			anomalies = filtered
		}

		c.JSON(http.StatusOK, gin.H{"data": anomalies})
	}
}

// HandleDismissAnomaly dismisses a specific anomaly.
func HandleDismissAnomaly(svc *AnomalyService) func(c *gin.Context) {
	return func(c *gin.Context) {
		var req struct {
			ID          string `json:"id" binding:"required"`
			DismissedBy string `json:"dismissed_by"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "id is required", "code": 400})
			return
		}

		if err := svc.AnomalyRepo.Dismiss(req.ID, req.DismissedBy); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error(), "code": 500})
			return
		}

		c.JSON(http.StatusOK, gin.H{"data": gin.H{"id": req.ID, "dismissed": true}})
	}
}

// HandleRunDetection runs anomaly detection on spend data.
// For sprint 1, this is a stub that queries spend events and returns empty results.
// The Python ML detector will be wired in Sprint 2.
func HandleRunDetection(svc *AnomalyService) func(c *gin.Context) {
	return func(c *gin.Context) {
		var req struct {
			TeamID       string `json:"team_id" binding:"required"`
			LookbackDays int    `json:"lookback_days"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "team_id is required", "code": 400})
			return
		}

		if req.LookbackDays <= 0 {
			req.LookbackDays = 30
		}

		// Query spend events for the team
		events, _, err := svc.SpendRepo.List(req.TeamID, "", 1, 1000)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error(), "code": 500})
			return
		}

		if len(events) == 0 {
			c.JSON(http.StatusOK, gin.H{
				"data":          []storage.Anomaly{},
				"message":       "no spend events found for team",
				"events_scanned": 0,
			})
			return
		}

		// Sprint 1 stub: return events scanned, ML detection deferred to Sprint 2
		c.JSON(http.StatusOK, gin.H{
			"data":           []storage.Anomaly{},
			"message":        "anomaly detection deferred to Python ML engine (Sprint 2)",
			"events_scanned": len(events),
			"team_id":        req.TeamID,
			"lookback_days":  req.LookbackDays,
			"since":          time.Now().Add(-time.Duration(req.LookbackDays) * 24 * time.Hour).Format(time.RFC3339),
		})
	}
}
