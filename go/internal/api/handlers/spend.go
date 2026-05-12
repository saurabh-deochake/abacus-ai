package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/saurabh-deochake/abacus-ai/pkg/storage"
)

// HandleListSpend lists spend events
func HandleListSpend(c *gin.Context) {
	// TODO: delegate to engine layer
	c.JSON(200, gin.H{})
}

// HandleSpendSummary returns a spend summary
func HandleSpendSummary(c *gin.Context) {
	// TODO: delegate to engine layer
	c.JSON(200, gin.H{})
}

// HandleTeamSpend returns spend data for a specific team
func HandleTeamSpend(c *gin.Context) {
	// TODO: delegate to engine layer
	c.JSON(200, gin.H{})
}
