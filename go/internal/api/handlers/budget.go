package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/saurabh-deochake/abacus-ai/go/pkg/storage"
)

// HandleListBudgets lists budgets
func HandleListBudgets(c *gin.Context) {
	// TODO: delegate to engine layer
	c.JSON(200, gin.H{})
}

// HandleCreateBudget creates a new budget
func HandleCreateBudget(c *gin.Context) {
	var budget storage.Budget
	if err := c.ShouldBindJSON(&budget); err != nil {
		c.JSON(400, gin.H{"error": err.Error(), "code": 400})
		return
	}
	// TODO: delegate to engine layer
	c.JSON(201, gin.H{})
}

// HandleUpdateBudget updates an existing budget
func HandleUpdateBudget(c *gin.Context) {
	var budget storage.Budget
	if err := c.ShouldBindJSON(&budget); err != nil {
		c.JSON(400, gin.H{"error": err.Error(), "code": 400})
		return
	}
	// TODO: delegate to engine layer
	c.JSON(200, gin.H{})
}

// HandleDeleteBudget deletes a budget
func HandleDeleteBudget(c *gin.Context) {
	// TODO: delegate to engine layer
	c.JSON(200, gin.H{})
}

// HandleCalculateCRB computes the Controlled Recommended Budget
func HandleCalculateCRB(c *gin.Context) {
	// TODO: delegate to budget engine
	c.JSON(200, gin.H{})
}

// HandleCheckBudgetEnforcement evaluates budget enforcement
func HandleCheckBudgetEnforcement(c *gin.Context) {
	// TODO: delegate to budget engine
	c.JSON(200, gin.H{})
}
