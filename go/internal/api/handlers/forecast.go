package handlers

import (
	"math"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/saurabh-deochake/abacus-ai/go/pkg/storage"
	"github.com/saurabh-deochake/abacus-ai/go/pkg/storage/repo"
)

// ForecastService aggregates forecast data access.
type ForecastService struct {
	SpendRepo *repo.SpendRepo
}

// HandlePredictSpend triggers a spend forecast prediction using simple linear projection.
func HandlePredictSpend(svc *ForecastService) func(c *gin.Context) {
	return func(c *gin.Context) {
		var req struct {
			TeamID       string `json:"team_id"`
			HorizonDays  int    `json:"horizon_days"`
		}
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request", "code": 400})
			return
		}

		if req.HorizonDays <= 0 {
			req.HorizonDays = 30
		}

		// Get total spend
		totalSpend, err := svc.SpendRepo.TotalSpend()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error(), "code": 500})
			return
		}

		// Simple linear projection: assume current rate continues
		// Estimate daily rate from total spend (assume total is over ~30 days of data)
		dailyRate := totalSpend / 30.0
		predictedSpend := dailyRate * float64(req.HorizonDays)

		// Add 5% uncertainty band
		upperBound := math.Round((predictedSpend*1.05)*100) / 100
		lowerBound := math.Round((predictedSpend*0.95)*100) / 100

		forecastPoint := storage.ForecastPoint{
			TeamID:   req.TeamID,
			Date:     time.Now().AddDate(0, 0, req.HorizonDays),
			Predicted: predictedSpend,
			UpperBound: upperBound,
			LowerBound: lowerBound,
		}

		c.JSON(http.StatusOK, gin.H{
			"data":           forecastPoint,
			"daily_rate":     math.Round(dailyRate*100) / 100,
			"total_spend":    totalSpend,
			"method":         "linear_projection",
		})
	}
}

// HandleGetForecast retrieves a forecast by ID.
func HandleGetForecast(svc *ForecastService) func(c *gin.Context) {
	return func(c *gin.Context) {
		// For now, return a computed forecast based on current spend
		totalSpend, err := svc.SpendRepo.TotalSpend()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error(), "code": 500})
			return
		}

		dailyRate := totalSpend / 30.0
		predictedSpend := math.Round((dailyRate*30)*100) / 100

		c.JSON(http.StatusOK, gin.H{
			"data": gin.H{
				"total_spend":    totalSpend,
				"daily_rate":     math.Round(dailyRate*100) / 100,
				"predicted_30d":  predictedSpend,
				"method":         "linear_projection",
				"generated_at":   time.Now().Format(time.RFC3339),
			},
		})
	}
}
