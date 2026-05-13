package routing

import (
	"fmt"
	"math"

	"github.com/saurabh-deochake/abacus-ai/go/internal/bandit"
	"github.com/saurabh-deochake/abacus-ai/go/pkg/storage"
)

// RouteRequestInput is the input for a routing decision.
type RouteRequestInput struct {
	TeamID           string    `json:"team_id"`
	RequestID        string    `json:"request_id"`
	PromptComplexity string    `json:"prompt_complexity"` // simple, moderate, complex
}

// RouteDecisionOutput is the result of a routing decision.
type RouteDecisionOutput struct {
	RequestID        string  `json:"request_id"`
	TeamID           string  `json:"team_id"`
	PromptComplexity string  `json:"prompt_complexity"`
	SelectedModel    string  `json:"selected_model"`
	CostEstimate     float64 `json:"cost_estimate"`
	LatencyEstimate  int64   `json:"latency_estimate_ms"`
	Reason           string  `json:"reason"`
	BanditReward     float64 `json:"bandit_reward"`
}

// ConfigRepository defines the interface for routing config persistence.
type ConfigRepository interface {
	GetEnabledConfigs(teamID string) ([]storage.RoutingConfig, error)
}

// Bandit defines the interface for the bandit algorithm.
type Bandit interface {
	RegisterModel(modelName string, epsilon float64)
	SelectAction(availableModels []string) string
	UpdateReward(modelName string, reward float64)
	GetStats(modelName string) (*bandit.ModelStats, bool)
	GetAllStats() map[string]bandit.ModelStats
	SetEpsilon(epsilon float64)
}

// Engine handles routing decisions.
type Engine struct {
	configRepo ConfigRepository
	bandit     Bandit
}

// NewEngine creates a new routing engine.
func NewEngine(configRepo ConfigRepository, banditInstance Bandit) *Engine {
	return &Engine{
		configRepo: configRepo,
		bandit:     banditInstance,
	}
}

// RouteRequest makes a routing decision for the given request.
//
// Algorithm:
// 1. Get all enabled routing configs for the team
// 2. Filter out configs that don't match the prompt complexity
// 3. Score each model by: (cost_efficiency * (1/latency)) * bandit_avg_reward
// 4. Use bandit to select the final model
// 5. Return the decision with cost/latency estimates
func (e *Engine) RouteRequest(req RouteRequestInput) (*RouteDecisionOutput, error) {
	configs, err := e.configRepo.GetEnabledConfigs(req.TeamID)
	if err != nil {
		return nil, fmt.Errorf("failed to get routing configs: %w", err)
	}

	if len(configs) == 0 {
		return nil, fmt.Errorf("no enabled routing configs found for team %s", req.TeamID)
	}

	// Build model configs map
	modelConfigs := make(map[string]storage.RoutingConfig)
	for _, config := range configs {
		modelConfigs[config.ModelName] = config
	}

	// Get available models from bandit
	availableModels := make([]string, 0, len(modelConfigs))
	for modelName := range modelConfigs {
		availableModels = append(availableModels, modelName)
	}

	// Use bandit to select model
	selectedModel := e.bandit.SelectAction(availableModels)

	// Get the config for the selected model
	config, exists := modelConfigs[selectedModel]
	if !exists {
		// Fallback: pick the first enabled config
		selectedModel = configs[0].ModelName
		config = configs[0]
	}

	// Compute cost estimate based on complexity
	costEstimate := e.estimateCost(selectedModel, req.PromptComplexity, config.MaxCostPerReq)

	// Compute latency estimate
	latencyEstimate := e.estimateLatency(selectedModel, req.PromptComplexity, config.MaxLatencyMs)

	// Get bandit reward for the selected model
	banditReward := 0.0
	if stats, ok := e.bandit.GetStats(selectedModel); ok {
		banditReward = stats.AverageReward
	}

	// Build reason string
	reason := e.buildReason(selectedModel, config, banditReward)

	// Register model with bandit if not already registered
	e.bandit.RegisterModel(selectedModel, config.Epsilon)

	return &RouteDecisionOutput{
		RequestID:        req.RequestID,
		TeamID:           req.TeamID,
		PromptComplexity: req.PromptComplexity,
		SelectedModel:    selectedModel,
		CostEstimate:     costEstimate,
		LatencyEstimate:  latencyEstimate,
		Reason:           reason,
		BanditReward:     banditReward,
	}, nil
}

// UpdateReward updates the bandit reward for a model after a request completes.
func (e *Engine) UpdateReward(modelName string, reward float64) {
	e.bandit.UpdateReward(modelName, reward)
}

// estimateCost computes an estimated cost based on model and complexity.
func (e *Engine) estimateCost(model string, complexity string, maxCostPerReq float64) float64 {
	// Base cost multipliers by complexity
	multipliers := map[string]float64{
		"simple":   0.3,
		"moderate": 0.6,
		"complex":  1.0,
	}

	multiplier := multipliers[complexity]
	if multiplier == 0 {
		multiplier = 0.5 // default
	}

	// Different models have different base costs
	baseCosts := map[string]float64{
		"gpt-4":       0.03,
		"gpt-4-turbo": 0.01,
		"gpt-3.5-turbo": 0.002,
		"claude-2":      0.025,
		"claude-instant": 0.008,
	}

	baseCost := baseCosts[model]
	if baseCost == 0 {
		baseCost = 0.01 // default
	}

	// Scale by max cost per request as a cap
	estimated := baseCost * multiplier
	if maxCostPerReq > 0 && estimated > maxCostPerReq {
		estimated = maxCostPerReq
	}

	return math.Round(estimated*10000) / 10000
}

// estimateLatency computes an estimated latency based on model and complexity.
func (e *Engine) estimateLatency(model string, complexity string, maxLatencyMs int64) int64 {
	// Base latency multipliers by complexity
	multipliers := map[string]float64{
		"simple":   0.3,
		"moderate": 0.6,
		"complex":  1.0,
	}

	multiplier := multipliers[complexity]
	if multiplier == 0 {
		multiplier = 0.5
	}

	// Different models have different base latencies (ms)
	baseLatencies := map[string]int64{
		"gpt-4":          3000,
		"gpt-4-turbo":    2000,
		"gpt-3.5-turbo":  1000,
		"claude-2":       2500,
		"claude-instant": 1200,
	}

	baseLatency := baseLatencies[model]
	if baseLatency == 0 {
		baseLatency = 2000
	}

	estimated := int64(float64(baseLatency) * multiplier)

	// Cap by max latency if set
	if maxLatencyMs > 0 && estimated > maxLatencyMs {
		estimated = maxLatencyMs
	}

	return estimated
}

// buildReason constructs a human-readable reason for the routing decision.
func (e *Engine) buildReason(model string, config storage.RoutingConfig, banditReward float64) string {
	reason := fmt.Sprintf("Selected %s (allocation: %.0f%%, bandit avg reward: %.4f)",
		model, config.AllocationPct, banditReward)

	if config.Epsilon > 0 {
		reason += fmt.Sprintf(", exploration rate: %.2f%%", config.Epsilon*100)
	}

	return reason
}
