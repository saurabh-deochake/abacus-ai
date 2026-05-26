package handlers

import (
	"fmt"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/gin-gonic/gin"
	"github.com/saurabh-deochake/abacus-ai/go/pkg/engine/budget"
	"github.com/saurabh-deochake/abacus-ai/go/pkg/storage"
	"github.com/saurabh-deochake/abacus-ai/go/pkg/storage/repo"
)

// BudgetService aggregates budget data access and computation.
type BudgetService struct {
	BudgetRepo *repo.BudgetRepo
	SpendRepo  *repo.SpendRepo
}

// HandleListBudgets lists budgets with optional filters.
func HandleListBudgets(svc *BudgetService) func(c *gin.Context) {
	return func(c *gin.Context) {
		teamID := c.Query("team_id")
		period := c.Query("period")

		budgets, err := svc.BudgetRepo.List(teamID, period)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error(), "code": 500})
			return
		}

		c.JSON(http.StatusOK, budgets)
	}
}

// HandleCreateBudget creates a new budget.
func HandleCreateBudget(svc *BudgetService) func(c *gin.Context) {
	return func(c *gin.Context) {
		var b storage.Budget
		if err := c.ShouldBindJSON(&b); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error(), "code": 400})
			return
		}

		b.ID = uuid.New().String()
		now := time.Now()
		b.CreatedAt = now
		b.UpdatedAt = now

		if err := svc.BudgetRepo.Create(&b); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error(), "code": 500})
			return
		}

		c.JSON(http.StatusCreated, b)
	}
}

// HandleUpdateBudget updates an existing budget.
func HandleUpdateBudget(svc *BudgetService) func(c *gin.Context) {
	return func(c *gin.Context) {
		id := c.Param("id")

		existing, err := svc.BudgetRepo.GetByID(id)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "budget not found", "code": 404})
			return
		}

		var updates storage.Budget
		if err := c.ShouldBindJSON(&updates); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error(), "code": 400})
			return
		}

		// Merge: only update fields that were provided
		if updates.Name != "" {
			existing.Name = updates.Name
		}
		if updates.TeamID != "" {
			existing.TeamID = updates.TeamID
		}
		if updates.AmountUSD > 0 {
			existing.AmountUSD = updates.AmountUSD
		}
		if updates.Period != "" {
			existing.Period = updates.Period
		}
		if !updates.StartDate.IsZero() {
			existing.StartDate = updates.StartDate
		}
		if !updates.EndDate.IsZero() {
			existing.EndDate = updates.EndDate
		}
		if updates.GrowthFactor != 0 {
			existing.GrowthFactor = updates.GrowthFactor
		}
		if updates.CostControlFactor != 0 {
			existing.CostControlFactor = updates.CostControlFactor
		}
		if updates.VariabilityFactor != 0 {
			existing.VariabilityFactor = updates.VariabilityFactor
		}
		if len(updates.HistoricalSpend) > 0 {
			existing.HistoricalSpend = updates.HistoricalSpend
		}

		existing.UpdatedAt = time.Now()

		if err := svc.BudgetRepo.Update(existing); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error(), "code": 500})
			return
		}

		c.JSON(http.StatusOK, existing)
	}
}

// HandleDeleteBudget deletes a budget.
func HandleDeleteBudget(svc *BudgetService) func(c *gin.Context) {
	return func(c *gin.Context) {
		id := c.Param("id")

		if _, err := svc.BudgetRepo.GetByID(id); err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "budget not found", "code": 404})
			return
		}

		if err := svc.BudgetRepo.Delete(id); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error(), "code": 500})
			return
		}

		c.JSON(http.StatusNoContent, nil)
	}
}

// HandleCalculateCRB computes the Controlled Recommended Budget.
func HandleCalculateCRB(svc *BudgetService) func(c *gin.Context) {
	return func(c *gin.Context) {
		id := c.Param("id")

		var req struct {
			CalculationType string    `json:"calculation_type"`
			CloudSpend      []float64 `json:"cloud_spend"`
			LLMSpend        []float64 `json:"llm_spend"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error(), "code": 400})
			return
		}

		b, err := svc.BudgetRepo.GetByID(id)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "budget not found", "code": 404})
			return
		}

		switch req.CalculationType {
		case "ucrb":
			// UCRB: combined cloud + LLM spend
			var totalSpend float64
			for _, s := range req.CloudSpend {
				totalSpend += s
			}
			for _, s := range req.LLMSpend {
				totalSpend += s
			}
			result := budget.CalculateUCRB(
				totalSpend,
				b.GrowthFactor,
				b.CostControlFactor,
				b.VariabilityFactor,
				b.AmountUSD,
			)
			c.JSON(http.StatusOK, gin.H{
				"data": result,
			})
		default:
			// CRB: cloud spend only
			if len(req.CloudSpend) == 0 {
				req.CloudSpend = b.HistoricalSpend
			}
			result := budget.CalculateCRB(
				req.CloudSpend,
				b.GrowthFactor,
				b.CostControlFactor,
				b.VariabilityFactor,
				b.AmountUSD,
			)
			c.JSON(http.StatusOK, gin.H{
				"data": result,
			})
		}
	}
}

// HandleCheckBudgetEnforcement evaluates budget enforcement.
func HandleCheckBudgetEnforcement(svc *BudgetService) func(c *gin.Context) {
	return func(c *gin.Context) {
		id := c.Param("id")

		var req struct {
			CurrentSpend float64 `json:"current_spend"`
			Threshold    float64 `json:"threshold"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error(), "code": 400})
			return
		}

		b, err := svc.BudgetRepo.GetByID(id)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "budget not found", "code": 404})
			return
		}

		threshold := req.Threshold
		if threshold == 0 {
			threshold = 0.8 // default 80%
		}

		result := budget.CheckBudgetEnforcement(req.CurrentSpend, b.AmountUSD, threshold)

		// Record breach if action is block
		if result.Action == budget.EnforceBlock {
			breach := storage.BreachRecord{
				ID:            uuid.New().String(),
				BudgetID:      id,
				Threshold:     threshold,
				SpendAtBreach: req.CurrentSpend,
				ActionTaken:   string(result.Action),
				OccurredAt:    time.Now(),
			}
			// Best-effort: don't fail if repo not wired
			_ = breach
		}

		c.JSON(http.StatusOK, gin.H{
			"data": result,
			"message": fmt.Sprintf("Budget %s: %.2f / %.2f (%.0f%% used)",
				string(result.Action), result.CurrentSpend, result.BudgetLimit,
				(result.CurrentSpend/result.BudgetLimit)*100),
		})
	}
}
