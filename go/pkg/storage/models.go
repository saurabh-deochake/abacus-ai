package storage

import (
	"time"
)

// SpendEvent represents a single cloud/AI resource usage event
type SpendEvent struct {
	ID           string    `json:"id" gorm:"primaryKey"`
	Provider     string    `json:"provider"` // aws, gcp, datacenter
	Service      string    `json:"service"`  // ec2, s3, gce, bigquery, etc.
	TeamID       string    `json:"team_id"`
	Model        string    `json:"model"` // if AI-related
	Tokens       int64     `json:"tokens"`
	ComputeTime  float64   `json:"compute_time"` // hours
	CostUSD      float64   `json:"cost_usd"`
	Region       string    `json:"region"`
	OccurredAt   time.Time `json:"occurred_at"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// Budget represents a cloud resource budget
type Budget struct {
	ID                string    `json:"id" gorm:"primaryKey"`
	Name              string    `json:"name"`
	TeamID            string    `json:"team_id"`
	AmountUSD         float64   `json:"amount_usd"`
	Period            string    `json:"period"` // monthly, quarterly, yearly
	StartDate         time.Time `json:"start_date"`
	EndDate           time.Time `json:"end_date"`
	GrowthFactor      float64   `json:"growth_factor"`
	CostControlFactor float64   `json:"cost_control_factor"`
	VariabilityFactor float64   `json:"variability_factor"`
	HistoricalSpend  []float64 `json:"historical_spend" gorm:"type:decimal[]"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// RoutingConfig represents model routing configuration
type RoutingConfig struct {
	ID              string    `json:"id" gorm:"primaryKey"`
	TeamID          string    `json:"team_id"`
	ModelName       string    `json:"model_name"`
	AllocationPct   float64   `json:"allocation_pct"`
	MaxCostPerReq   float64   `json:"max_cost_per_request"`
	MaxLatencyMs    int64     `json:"max_latency_ms"`
	Enabled         bool      `json:"enabled"`
	Epsilon         float64   `json:"epsilon"` // exploration rate for bandit
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// Anomaly represents a detected spend anomaly
type Anomaly struct {
	ID            string    `json:"id" gorm:"primaryKey"`
	TeamID        string    `json:"team_id"`
	Model         string    `json:"model"`
	EventType     string    `json:"event_type"`
	Score         float64   `json:"score"`
	Description   string    `json:"description"`
	Dismissed     bool      `json:"dismissed"`
	DismissedAt   time.Time `json:"dismissed_at"`
	DismissedBy   string    `json:"dismissed_by"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// ForecastPoint represents a single point in a spend forecast
type ForecastPoint struct {
	Date     time.Time `json:"date"`
	Predicted float64  `json:"predicted"`
	UpperBound float64 `json:"upper_bound"`
	LowerBound float64 `json:"lower_bound"`
}
