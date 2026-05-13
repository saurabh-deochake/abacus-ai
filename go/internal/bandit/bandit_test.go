package bandit

import (
	"testing"
)

func TestNewEpsilonGreedy(t *testing.T) {
	b := NewEpsilonGreedy(0.1)

	if b.epsilon != 0.1 {
		t.Errorf("Expected epsilon 0.1, got %.4f", b.epsilon)
	}

	if b.models == nil {
		t.Error("Models map should not be nil")
	}
}

func TestRegisterModel(t *testing.T) {
	b := NewEpsilonGreedy(0.1)
	b.RegisterModel("gpt-4", 0.1)

	stats, exists := b.GetStats("gpt-4")
	if !exists {
		t.Fatal("Model should exist after registration")
	}

	if stats.NumSelections != 0 {
		t.Errorf("Expected 0 selections, got %d", stats.NumSelections)
	}

	if stats.AverageReward != 0 {
		t.Errorf("Expected 0 average reward, got %.4f", stats.AverageReward)
	}
}

func TestSelectAction_SingleModel(t *testing.T) {
	b := NewEpsilonGreedy(0.1)
	b.RegisterModel("gpt-4", 0.1)

	model := b.SelectAction([]string{"gpt-4"})
	if model != "gpt-4" {
		t.Errorf("Expected gpt-4, got %s", model)
	}
}

func TestSelectAction_Empty(t *testing.T) {
	b := NewEpsilonGreedy(0.1)

	model := b.SelectAction([]string{})
	if model != "" {
		t.Errorf("Expected empty string for no models, got %s", model)
	}
}

func TestSelectAction_Exploitation(t *testing.T) {
	b := NewEpsilonGreedy(0.0) // Pure exploitation
	b.RegisterModel("model-a", 0.0)
	b.RegisterModel("model-b", 0.0)

	// Give model-a a high reward
	b.UpdateReward("model-a", 10.0)
	// Give model-b a low reward
	b.UpdateReward("model-b", 1.0)

	// With epsilon=0, should always pick the best model
	for i := 0; i < 100; i++ {
		model := b.SelectAction([]string{"model-a", "model-b"})
		if model != "model-a" {
			t.Errorf("Expected model-a (highest reward), got %s (iteration %d)", model, i)
		}
	}
}

func TestSelectAction_Epsilon(t *testing.T) {
	b := NewEpsilonGreedy(1.0) // Pure exploration
	b.RegisterModel("model-a", 1.0)
	b.RegisterModel("model-b", 1.0)

	seen := make(map[string]bool)
	for i := 0; i < 200; i++ {
		model := b.SelectAction([]string{"model-a", "model-b"})
		seen[model] = true
	}

	if len(seen) != 2 {
		t.Errorf("With epsilon=1.0, expected both models to be seen, got %v", seen)
	}
}

func TestUpdateReward(t *testing.T) {
	b := NewEpsilonGreedy(0.1)
	b.RegisterModel("gpt-4", 0.1)

	b.UpdateReward("gpt-4", 5.0)
	stats, _ := b.GetStats("gpt-4")

	if stats.NumSelections != 1 {
		t.Errorf("Expected 1 selection, got %d", stats.NumSelections)
	}

	if stats.AverageReward != 5.0 {
		t.Errorf("Expected 5.0 average reward, got %.4f", stats.AverageReward)
	}

	b.UpdateReward("gpt-4", 15.0)
	stats, _ = b.GetStats("gpt-4")

	if stats.NumSelections != 2 {
		t.Errorf("Expected 2 selections, got %d", stats.NumSelections)
	}

	if stats.AverageReward != 10.0 {
		t.Errorf("Expected 10.0 average reward, got %.4f", stats.AverageReward)
	}
}

func TestUpdateReward_AutoRegister(t *testing.T) {
	b := NewEpsilonGreedy(0.1)

	// Update reward for a model that hasn't been registered
	b.UpdateReward("new-model", 7.5)

	stats, exists := b.GetStats("new-model")
	if !exists {
		t.Fatal("Auto-registered model should exist")
	}

	if stats.NumSelections != 1 {
		t.Errorf("Expected 1 selection, got %d", stats.NumSelections)
	}

	if stats.AverageReward != 7.5 {
		t.Errorf("Expected 7.5 average reward, got %.4f", stats.AverageReward)
	}
}

func TestGetAllStats(t *testing.T) {
	b := NewEpsilonGreedy(0.1)
	b.RegisterModel("model-a", 0.1)
	b.RegisterModel("model-b", 0.1)
	b.RegisterModel("model-c", 0.1)

	b.UpdateReward("model-a", 10.0)
	b.UpdateReward("model-b", 5.0)

	stats := b.GetAllStats()

	if len(stats) != 3 {
		t.Errorf("Expected 3 models, got %d", len(stats))
	}

	if stats["model-a"].AverageReward != 10.0 {
		t.Errorf("Expected model-a avg 10.0, got %.4f", stats["model-a"].AverageReward)
	}

	if stats["model-b"].AverageReward != 5.0 {
		t.Errorf("Expected model-b avg 5.0, got %.4f", stats["model-b"].AverageReward)
	}

	if stats["model-c"].AverageReward != 0.0 {
		t.Errorf("Expected model-c avg 0.0, got %.4f", stats["model-c"].AverageReward)
	}
}

func TestSetEpsilon(t *testing.T) {
	b := NewEpsilonGreedy(0.1)

	b.SetEpsilon(0.5)
	if b.epsilon != 0.5 {
		t.Errorf("Expected epsilon 0.5, got %.4f", b.epsilon)
	}
}

func TestSelectAction_UnseenModel(t *testing.T) {
	b := NewEpsilonGreedy(0.0) // Pure exploitation
	b.RegisterModel("known", 0.0)
	b.UpdateReward("known", 5.0)

	// Unseen model should be picked to encourage exploration
	model := b.SelectAction([]string{"known", "unseen"})
	if model != "unseen" {
		t.Errorf("Expected unseen model (infinite reward), got %s", model)
	}
}
