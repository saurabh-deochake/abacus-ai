package routing

import (
	"testing"

	"github.com/saurabh-deochake/abacus-ai/go/internal/bandit"
	"github.com/saurabh-deochake/abacus-ai/go/pkg/storage"
)

// mockConfigRepo implements ConfigRepository for testing.
type mockConfigRepo struct {
	configs []storage.RoutingConfig
}

func (m *mockConfigRepo) GetEnabledConfigs(teamID string) ([]storage.RoutingConfig, error) {
	var result []storage.RoutingConfig
	for _, c := range m.configs {
		if c.TeamID == teamID && c.Enabled {
			result = append(result, c)
		}
	}
	return result, nil
}

func TestNewEngine(t *testing.T) {
	b := bandit.NewEpsilonGreedy(0.1)
	repo := &mockConfigRepo{}
	engine := NewEngine(repo, b)

	if engine == nil {
		t.Fatal("Engine should not be nil")
	}
}

func TestRouteRequest_Success(t *testing.T) {
	b := bandit.NewEpsilonGreedy(0.0) // Pure exploitation for deterministic results
	repo := &mockConfigRepo{
		configs: []storage.RoutingConfig{
			{TeamID: "team-1", ModelName: "gpt-4-turbo", AllocationPct: 60, MaxCostPerReq: 0.01, MaxLatencyMs: 2000, Enabled: true, Epsilon: 0.1},
			{TeamID: "team-1", ModelName: "gpt-3.5-turbo", AllocationPct: 40, MaxCostPerReq: 0.002, MaxLatencyMs: 1000, Enabled: true, Epsilon: 0.05},
		},
	}
	engine := NewEngine(repo, b)

	req := RouteRequestInput{
		TeamID:           "team-1",
		RequestID:        "req-1",
		PromptComplexity: "moderate",
	}

	decision, err := engine.RouteRequest(req)
	if err != nil {
		t.Fatalf("RouteRequest failed: %v", err)
	}

	if decision.RequestID != "req-1" {
		t.Errorf("Expected request_id 'req-1', got %s", decision.RequestID)
	}

	if decision.TeamID != "team-1" {
		t.Errorf("Expected team_id 'team-1', got %s", decision.TeamID)
	}

	if decision.PromptComplexity != "moderate" {
		t.Errorf("Expected complexity 'moderate', got %s", decision.PromptComplexity)
	}

	if decision.SelectedModel == "" {
		t.Error("Selected model should not be empty")
	}

	if decision.CostEstimate <= 0 {
		t.Errorf("Cost estimate should be positive, got %.4f", decision.CostEstimate)
	}

	if decision.LatencyEstimate <= 0 {
		t.Errorf("Latency estimate should be positive, got %d", decision.LatencyEstimate)
	}

	if decision.Reason == "" {
		t.Error("Reason should not be empty")
	}
}

func TestRouteRequest_NoConfigs(t *testing.T) {
	b := bandit.NewEpsilonGreedy(0.1)
	repo := &mockConfigRepo{configs: []storage.RoutingConfig{}}
	engine := NewEngine(repo, b)

	req := RouteRequestInput{
		TeamID:           "team-1",
		RequestID:        "req-1",
		PromptComplexity: "simple",
	}

	_, err := engine.RouteRequest(req)
	if err == nil {
		t.Error("Expected error for no configs, got nil")
	}
}

func TestRouteRequest_DisabledConfigs(t *testing.T) {
	b := bandit.NewEpsilonGreedy(0.1)
	repo := &mockConfigRepo{
		configs: []storage.RoutingConfig{
			{ModelName: "gpt-4", AllocationPct: 100, Enabled: false, Epsilon: 0.1},
		},
	}
	engine := NewEngine(repo, b)

	req := RouteRequestInput{
		TeamID:           "team-1",
		RequestID:        "req-1",
		PromptComplexity: "simple",
	}

	_, err := engine.RouteRequest(req)
	if err == nil {
		t.Error("Expected error for all disabled configs, got nil")
	}
}

func TestEstimateCost(t *testing.T) {
	b := bandit.NewEpsilonGreedy(0.1)
	engine := NewEngine(&mockConfigRepo{}, b)

	// Simple request to gpt-4
	cost := engine.estimateCost("gpt-4", "simple", 0.05)
	if cost <= 0 {
		t.Errorf("Expected positive cost, got %.4f", cost)
	}

	// Complex request to gpt-4
	costComplex := engine.estimateCost("gpt-4", "complex", 0.05)
	if costComplex <= cost {
		t.Errorf("Complex cost %.4f should be > simple cost %.4f", costComplex, cost)
	}

	// Cap by maxCostPerReq
	capped := engine.estimateCost("gpt-4", "complex", 0.001)
	if capped > 0.001 {
		t.Errorf("Expected capped cost <= 0.001, got %.4f", capped)
	}
}

func TestEstimateLatency(t *testing.T) {
	b := bandit.NewEpsilonGreedy(0.1)
	engine := NewEngine(&mockConfigRepo{}, b)

	// Simple request
	latency := engine.estimateLatency("gpt-3.5-turbo", "simple", 5000)
	if latency <= 0 {
		t.Errorf("Expected positive latency, got %d", latency)
	}

	// Complex request
	latencyComplex := engine.estimateLatency("gpt-3.5-turbo", "complex", 5000)
	if latencyComplex <= latency {
		t.Errorf("Complex latency %d should be > simple latency %d", latencyComplex, latency)
	}

	// Cap by maxLatencyMs
	capped := engine.estimateLatency("gpt-3.5-turbo", "complex", 500)
	if capped > 500 {
		t.Errorf("Expected capped latency <= 500, got %d", capped)
	}
}

func TestUpdateReward(t *testing.T) {
	b := bandit.NewEpsilonGreedy(0.1)
	engine := NewEngine(&mockConfigRepo{}, b)

	engine.UpdateReward("gpt-4", 5.0)

	stats, exists := b.GetStats("gpt-4")
	if !exists {
		t.Fatal("Model stats should exist after update")
	}

	if stats.AverageReward != 5.0 {
		t.Errorf("Expected average reward 5.0, got %.4f", stats.AverageReward)
	}
}
