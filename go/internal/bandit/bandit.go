package bandit

import (
	"math"
	"math/rand"
	"sync"
	"time"
)

// ModelStats holds the running statistics for a single model in the bandit.
type ModelStats struct {
	TotalRewards  float64 `json:"total_rewards"`
	NumSelections int     `json:"num_selections"`
	AverageReward float64 `json:"average_reward"`
	Epsilon       float64 `json:"epsilon"`
}

// EpsilonGreedy implements the epsilon-greedy multi-armed bandit algorithm.
// It maintains per-model statistics and selects actions based on
// exploration (random) vs exploitation (highest average reward).
type EpsilonGreedy struct {
	mu      sync.RWMutex
	models  map[string]*ModelStats
	epsilon float64
	rng     *rand.Rand
}

// NewEpsilonGreedy creates a new EpsilonGreedy bandit.
// epsilon controls the exploration rate (0.0 = pure exploitation, 1.0 = pure exploration).
func NewEpsilonGreedy(epsilon float64) *EpsilonGreedy {
	return &EpsilonGreedy{
		models:  make(map[string]*ModelStats),
		epsilon: epsilon,
		rng:     rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// RegisterModel adds a model to the bandit with initial zero statistics.
func (b *EpsilonGreedy) RegisterModel(modelName string, epsilon float64) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if _, exists := b.models[modelName]; !exists {
		b.models[modelName] = &ModelStats{
			TotalRewards:  0,
			NumSelections: 0,
			AverageReward: 0,
			Epsilon:       epsilon,
		}
	}
}

// SelectAction chooses which model to use for the next request.
// With probability epsilon, selects a random model (exploration).
// Otherwise, selects the model with the highest average reward (exploitation).
func (b *EpsilonGreedy) SelectAction(availableModels []string) string {
	b.mu.RLock()
	defer b.mu.RUnlock()

	if len(availableModels) == 0 {
		return ""
	}

	if len(availableModels) == 1 {
		return availableModels[0]
	}

	// Exploration: pick random model
	if b.rng.Float64() < b.epsilon {
		return availableModels[b.rng.Intn(len(availableModels))]
	}

	// Exploitation: pick model with highest average reward
	bestModel := availableModels[0]
	bestReward := -math.MaxFloat64

	for _, model := range availableModels {
		stats, exists := b.models[model]
		if !exists {
			// Unseen model gets infinite reward to encourage exploration
			return model
		}
		if stats.AverageReward > bestReward {
			bestReward = stats.AverageReward
			bestModel = model
		}
	}

	return bestModel
}

// UpdateReward updates the reward for a model after an action is taken.
func (b *EpsilonGreedy) UpdateReward(modelName string, reward float64) {
	b.mu.Lock()
	defer b.mu.Unlock()

	stats, exists := b.models[modelName]
	if !exists {
		// Auto-register if not seen before
		b.models[modelName] = &ModelStats{
			TotalRewards:  reward,
			NumSelections: 1,
			AverageReward: reward,
			Epsilon:       b.epsilon,
		}
		return
	}

	stats.TotalRewards += reward
	stats.NumSelections++
	stats.AverageReward = stats.TotalRewards / float64(stats.NumSelections)
}

// GetStats returns the statistics for a specific model.
func (b *EpsilonGreedy) GetStats(modelName string) (*ModelStats, bool) {
	b.mu.RLock()
	defer b.mu.RUnlock()

	stats, exists := b.models[modelName]
	if !exists {
		return nil, false
	}

	// Return a copy to avoid race conditions
	copyStats := *stats
	return &copyStats, true
}

// GetAllStats returns a map of all model statistics.
func (b *EpsilonGreedy) GetAllStats() map[string]ModelStats {
	b.mu.RLock()
	defer b.mu.RUnlock()

	result := make(map[string]ModelStats, len(b.models))
	for name, stats := range b.models {
		result[name] = *stats
	}
	return result
}

// SetEpsilon updates the exploration rate.
func (b *EpsilonGreedy) SetEpsilon(epsilon float64) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.epsilon = epsilon
}
