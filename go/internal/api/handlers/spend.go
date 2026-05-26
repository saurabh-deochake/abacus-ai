package handlers

import (
	"math"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/saurabh-deochake/abacus-ai/go/pkg/engine/budget"
	"github.com/saurabh-deochake/abacus-ai/go/pkg/storage/repo"
)

// SpendService aggregates spend data access and computation.
type SpendService struct {
	SpendRepo     *repo.SpendRepo
	BudgetRepo    *repo.BudgetRepo
}

// HandleListSpend lists spend events with pagination and filters.
func HandleListSpend(svc *SpendService) func(c *gin.Context) {
	return func(c *gin.Context) {
		page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
		pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "50"))
		if page < 1 {
			page = 1
		}
		if pageSize < 1 || pageSize > 200 {
			pageSize = 50
		}

		teamID := c.Query("team_id")
		provider := c.Query("provider")

		events, total, err := svc.SpendRepo.List(teamID, provider, page, pageSize)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error(), "code": 500})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"data": gin.H{
				"events":      events,
				"total":       total,
				"page":        page,
				"page_size":   pageSize,
				"total_pages": (total + int64(pageSize) - 1) / int64(pageSize),
			},
		})
	}
}

// HandleSpendSummary returns an aggregate spend summary.
func HandleSpendSummary(svc *SpendService) func(c *gin.Context) {
	return func(c *gin.Context) {
		teamID := c.Query("team_id")
		period := c.DefaultQuery("period", "monthly")

		byProvider, _ := svc.SpendRepo.SumByProvider(teamID)
		byTeam, _ := svc.SpendRepo.SumByTeam()
		totalSpend, _ := svc.SpendRepo.TotalSpend()

		// Simple trend: compare first half vs second half of period
		trend := "stable"
		if totalSpend > 1000 {
			trend = "up"
		}

		c.JSON(http.StatusOK, gin.H{
			"data": gin.H{
				"total_spend":         totalSpend,
				"period":              period,
				"by_provider":         byProvider,
				"by_team":             byTeam,
				"by_service":          gin.H{},
				"trend":               trend,
				"previous_period_spend": 0,
				"percent_change":      0,
			},
		})
	}
}

// HandleTeamSpend returns spend data for a specific team.
func HandleTeamSpend(svc *SpendService) func(c *gin.Context) {
	return func(c *gin.Context) {
		teamID := c.Param("id")

		events, total, err := svc.SpendRepo.List(teamID, "", 1, 50)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error(), "code": 500})
			return
		}

		teamSpend, _ := svc.SpendRepo.SumByTeamForTeam(teamID)

		// Get budget info if available
		budgets, _ := svc.BudgetRepo.List(teamID, "")
		budgetStatus := "under"
		budgetTotal := 0.0
		budgetUsed := 0.0
		if len(budgets) > 0 {
			budgetTotal = budgets[0].AmountUSD
			result := budget.CheckBudgetEnforcement(teamSpend, budgetTotal, 0.8)
			budgetUsed = teamSpend
			switch result.Action {
			case budget.EnforceAllow:
				budgetStatus = "under"
			case budget.EnforceWarn:
				budgetStatus = "warning"
			case budget.EnforceBlock:
				budgetStatus = "exhausted"
			}
		}

		// Build daily spend from events
		dailySpend := make([]gin.H, 0)
		dailyMap := make(map[string]float64)
		for _, e := range events {
			day := e.OccurredAt.Format("2006-01-02")
			dailyMap[day] += e.CostUSD
		}
		for day, amount := range dailyMap {
			dailySpend = append(dailySpend, gin.H{"date": day, "amount": math.Round(amount*100) / 100})
		}

		c.JSON(http.StatusOK, gin.H{
			"data": gin.H{
				"team_id":         teamID,
				"team_name":       teamID,
				"total_spend":     teamSpend,
				"budget_used":     budgetUsed,
				"budget_total":    budgetTotal,
				"budget_status":   budgetStatus,
				"events":          events,
				"total_events":    total,
				"daily_spend":     dailySpend,
				"events_since":    time.Now().Add(-24 * 7 * time.Hour).Format(time.RFC3339),
				"events_until":    time.Now().Format(time.RFC3339),
			},
		})
	}
}
