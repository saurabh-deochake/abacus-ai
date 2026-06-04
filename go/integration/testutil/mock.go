package testutil

import (
	"math/rand"
	"time"

	"github.com/saurabh-deochake/abacus-ai/go/pkg/storage"
)

// GenerateSpendEvents creates count synthetic spend events for the given team.
// Events span the last N days with increasing costs to simulate growth.
func GenerateSpendEvents(count int, teamID string) []storage.SpendEvent {
	events := make([]storage.SpendEvent, 0, count)

	providers := []string{"aws", "gcp", "datacenter"}
	services := []string{"ec2", "s3", "gce", "bigquery", "lambda", "vertex"}
	models := []string{"gpt-4", "gpt-4-turbo", "gpt-3.5-turbo", "claude-2", "claude-instant"}
	regions := []string{"us-east-1", "us-west-2", "eu-west-1", "ap-southeast-1"}

	now := time.Now()
	rng := rand.New(rand.NewSource(42))

	for i := 0; i < count; i++ {
		// Simulate increasing spend over time
		dayOffset := i / 5 // one event every 5 iterations
		occurredAt := now.AddDate(0, 0, -dayOffset).Add(
			time.Duration(rng.Intn(24)) * time.Hour,
		)

		baseCost := 10.0 + float64(dayOffset)*2.0 // increasing trend
		cost := baseCost + rng.Float64()*20.0

		event := storage.SpendEvent{
			ID:         generateID(i),
			Provider:   providers[rng.Intn(len(providers))],
			Service:    services[rng.Intn(len(services))],
			TeamID:     teamID,
			Model:      models[rng.Intn(len(models))],
			Tokens:     int64(1000 + rng.Intn(50000)),
			ComputeTime: float64(0.5 + rng.Float64()*5.0),
			CostUSD:    cost,
			Region:     regions[rng.Intn(len(regions))],
			OccurredAt: occurredAt,
			CreatedAt:  now,
			UpdatedAt:  now,
		}
		events = append(events, event)
	}

	return events
}

// GenerateBudget creates a synthetic budget for the given team.
func GenerateBudget(teamID string) *storage.Budget {
	now := time.Now()
	return &storage.Budget{
		ID:                "budget-" + teamID,
		Name:              teamID + " monthly budget",
		TeamID:            teamID,
		AmountUSD:         10000.0,
		Period:            "monthly",
		StartDate:         now.AddDate(0, -1, 0),
		EndDate:           now.AddDate(0, 0, 30),
		GrowthFactor:      0.05,
		CostControlFactor: 0.10,
		VariabilityFactor: 0.15,
		HistoricalSpend:   []float64{800, 850, 900, 920, 950, 980},
		CreatedAt:         now,
		UpdatedAt:         now,
	}
}

// GenerateRoutingConfig creates synthetic routing configs for a team.
func GenerateRoutingConfigs(teamID string) []storage.RoutingConfig {
	return []storage.RoutingConfig{
		{
			ID:               "rc-gpt4-" + teamID,
			TeamID:           teamID,
			ModelName:        "gpt-4",
			AllocationPct:    40,
			MaxCostPerReq:    0.03,
			MaxLatencyMs:     3000,
			Enabled:          true,
			Epsilon:          0.1,
			CreatedAt:        time.Now(),
			UpdatedAt:        time.Now(),
		},
		{
			ID:               "rc-gpt4t-" + teamID,
			TeamID:           teamID,
			ModelName:        "gpt-4-turbo",
			AllocationPct:    35,
			MaxCostPerReq:    0.01,
			MaxLatencyMs:     2000,
			Enabled:          true,
			Epsilon:          0.05,
			CreatedAt:        time.Now(),
			UpdatedAt:        time.Now(),
		},
		{
			ID:               "rc-gpt35-" + teamID,
			TeamID:           teamID,
			ModelName:        "gpt-3.5-turbo",
			AllocationPct:    25,
			MaxCostPerReq:    0.002,
			MaxLatencyMs:     1000,
			Enabled:          true,
			Epsilon:          0.02,
			CreatedAt:        time.Now(),
			UpdatedAt:        time.Now(),
		},
	}
}

// GenerateAnomalyEvents creates events with known anomalies injected.
// Returns (normalEvents, anomalousEvents) split.
func GenerateAnomalyEvents(teamID string) (normalEvents []storage.SpendEvent, anomalousEvents []storage.SpendEvent) {
	rng := rand.New(rand.NewSource(123))
	now := time.Now()

	// 20 normal events with cost around $10-15
	for i := 0; i < 20; i++ {
		normalEvents = append(normalEvents, storage.SpendEvent{
			ID:          "anomaly-normal-" + string(rune(i)),
			TeamID:      teamID,
			Provider:    "aws",
			Service:     "ec2",
			Model:       "gpt-4",
			Tokens:      1000,
			ComputeTime: 1.0,
			CostUSD:     10.0 + rng.Float64()*5.0,
			Region:      "us-east-1",
			OccurredAt:  now.AddDate(0, 0, -i),
			CreatedAt:   now,
			UpdatedAt:   now,
		})
	}

	// 3 anomalous events with extreme costs
	for i := 0; i < 3; i++ {
		anomalousEvents = append(anomalousEvents, storage.SpendEvent{
			ID:          "anomaly-abnormal-" + string(rune(i)),
			TeamID:      teamID,
			Provider:    "aws",
			Service:     "ec2",
			Model:       "gpt-4",
			Tokens:      1000,
			ComputeTime: 1.0,
			CostUSD:     500.0 + float64(i)*200.0, // extreme spike
			Region:      "us-east-1",
			OccurredAt:  now.AddDate(0, 0, -i),
			CreatedAt:   now,
			UpdatedAt:   now,
		})
	}

	return normalEvents, anomalousEvents
}

func generateID(i int) string {
	return "evt-" + string(rune('0'+i%10)) + string(rune('a'+i%26))
}
