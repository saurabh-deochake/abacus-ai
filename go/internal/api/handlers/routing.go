package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/saurabh-deochake/abacus-ai/go/internal/bandit"
	"github.com/saurabh-deochake/abacus-ai/go/pkg/engine/routing"
	"github.com/saurabh-deochake/abacus-ai/go/pkg/storage"
	"github.com/saurabh-deochake/abacus-ai/go/pkg/storage/repo"
)

// RoutingService aggregates routing data access and computation.
type RoutingService struct {
	RoutingRepo         *repo.RoutingRepo
	RoutingDecisionRepo *repo.RoutingDecisionRepo
	Engine              *routing.Engine
	Bandit              routing.Bandit
}

// HandleGetRoutingConfig returns the current routing configuration.
func HandleGetRoutingConfig(svc *RoutingService) func(c *gin.Context) {
	return func(c *gin.Context) {
		teamID := c.Query("team_id")

		var configs []storage.RoutingConfig
		var err error
		if teamID != "" {
			configs, err = svc.RoutingRepo.GetEnabledConfigs(teamID)
		} else {
			configs, err = svc.RoutingRepo.GetAllConfigs()
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error(), "code": 500})
			return
		}

		c.JSON(http.StatusOK, gin.H{"data": configs})
	}
}

// HandleUpdateRoutingConfig updates the routing configuration.
func HandleUpdateRoutingConfig(svc *RoutingService) func(c *gin.Context) {
	return func(c *gin.Context) {
		var configs []storage.RoutingConfig
		if err := c.ShouldBindJSON(&configs); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error(), "code": 400})
			return
		}

		for i := range configs {
			if err := svc.RoutingRepo.Update(&configs[i]); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error(), "code": 500})
				return
			}
		}

		c.JSON(http.StatusOK, gin.H{"data": configs})
	}
}

// HandleRouteRequest makes a routing decision for an incoming request.
func HandleRouteRequest(svc *RoutingService) func(c *gin.Context) {
	return func(c *gin.Context) {
		var req routing.RouteRequestInput
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error(), "code": 400})
			return
		}

		if req.TeamID == "" || req.RequestID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "team_id and request_id are required", "code": 400})
			return
		}

		decision, err := svc.Engine.RouteRequest(req)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": err.Error(), "code": 404})
			return
		}

		// Log decision to repo
		record := storage.RoutingDecisionRecord{
			RequestID:        decision.RequestID,
			TeamID:           decision.TeamID,
			SelectedModel:    decision.SelectedModel,
			CostEstimate:     decision.CostEstimate,
			LatencyEstimate:  decision.LatencyEstimate,
			Reason:           decision.Reason,
		}
		_ = svc.RoutingDecisionRepo.Create(&record)

		c.JSON(http.StatusOK, gin.H{"data": decision})
	}
}

// HandleBanditStats returns bandit algorithm statistics.
func HandleBanditStats(svc *RoutingService) func(c *gin.Context) {
	return func(c *gin.Context) {
		allStats := svc.Bandit.GetAllStats()

		statsArray := make([]bandit.ModelStats, 0, len(allStats))
		for _, stats := range allStats {
			statsArray = append(statsArray, stats)
		}

		c.JSON(http.StatusOK, gin.H{"data": statsArray})
	}
}
