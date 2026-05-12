package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/saurabh-deochake/abacus-ai/pkg/storage"
)

// HandleListAnomalies lists detected anomalies
func HandleListAnomalies(c *gin.Context) {
	// TODO: delegate to engine layer
	c.JSON(200, gin.H{})
}

// HandleDismissAnomaly dismisses a specific anomaly
func HandleDismissAnomaly(c *gin.Context) {
	var anomaly storage.Anomaly
	if err := c.ShouldBindJSON(&anomaly); err != nil {
		c.JSON(400, gin.H{"error": err.Error(), "code": 400})
		return
	}
	// TODO: delegate to engine layer
	c.JSON(200, gin.H{})
}
