package handlers

import (
	"github.com/gin-gonic/gin"
	"github.com/saurabh-deochake/abacus-ai/go/pkg/storage"
)

// HandlePredictSpend triggers a spend forecast prediction
func HandlePredictSpend(c *gin.Context) {
	var forecast storage.ForecastPoint
	if err := c.ShouldBindJSON(&forecast); err != nil {
		c.JSON(400, gin.H{"error": err.Error(), "code": 400})
		return
	}
	// TODO: delegate to engine layer
	c.JSON(200, gin.H{})
}

// HandleGetForecast retrieves a forecast by ID
func HandleGetForecast(c *gin.Context) {
	// TODO: delegate to forecaster
	c.JSON(200, gin.H{})
}
