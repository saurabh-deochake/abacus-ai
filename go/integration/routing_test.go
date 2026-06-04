package integration

import (
	"testing"
	"time"

	"github.com/saurabh-deochake/abacus-ai/go/internal/bandit"
	"github.com/saurabh-deochake/abacus-ai/go/integration/testutil"
	"github.com/saurabh-deochake/abacus-ai/go/pkg/engine/routing"
	"github.com/saurabh-deochake/abacus-ai/go/pkg/storage"
	"github.com/saurabh-deochake/abacus-ai/go/pkg/storage/repo"
)

func TestRoutingFlow_InsertConfigsAndRoute(t *testing.T) {
	db, cleanup := testutil.NewTestDB(t)
	defer cleanup()

	routingRepo := repo.NewRoutingRepo(db)
	banditEngine := bandit.NewEpsilonGreedy(0.0) // pure exploitation for deterministic results
	engine := routing.NewEngine(routingRepo, banditEngine)

	// Insert routing configs
	configs := testutil.GenerateRoutingConfigs("team-routing-test")
	for _, c := range configs {
		if err := routingRepo.Update(&c); err != nil {
			t.Fatalf("failed to insert routing config: %v", err)
		}
	}

	// Route a request
	decision, err := engine.RouteRequest(struct {
		TeamID           string `json:"team_id"`
		RequestID        string `json:"request_id"`
		PromptComplexity string `json:"prompt_complexity"`
	}{
		TeamID:           "team-routing-test",
		RequestID:        "req-routing-1",
		PromptComplexity: "moderate",
	})
	if err != nil {
		t.Fatalf("RouteRequest failed: %v", err)
	}

	if decision.SelectedModel == "" {
		t.Error("selected model should not be empty")
	}

	if decision.CostEstimate <= 0 {
		t.Errorf("cost estimate should be positive, got %.4f", decision.CostEstimate)
	}

	if decision.LatencyEstimate <= 0 {
		t.Errorf("latency estimate should be positive, got %d", decision.LatencyEstimate)
	}

	if decision.Reason == "" {
		t.Error("reason should not be empty")
	}
}

func TestRoutingFlow_ScoreByCostPerformance(t *testing.T) {
	db, cleanup := testutil.NewTestDB(t)
	defer cleanup()

	routingRepo := repo.NewRoutingRepo(db)

	// Set up configs where gpt-3.5-turbo should win (cheapest with decent reward)
	configs := []storage.RoutingConfig{
		{
			ID:              "rc-gpt4",
			TeamID:          "team-score-test",
			ModelName:       "gpt-4",
			AllocationPct:   30,
			MaxCostPerReq:   0.03,
			MaxLatencyMs:    3000,
			Enabled:         true,
			Epsilon:         0.0,
			CreatedAt:       time.Now(),
			UpdatedAt:       time.Now(),
		},
		{
			ID:              "rc-gpt35",
			TeamID:          "team-score-test",
			ModelName:       "gpt-3.5-turbo",
			AllocationPct:   70,
			MaxCostPerReq:   0.002,
			MaxLatencyMs:    1000,
			Enabled:         true,
			Epsilon:         0.0,
			CreatedAt:       time.Now(),
			UpdatedAt:       time.Now(),
		},
	}
	for _, c := range configs {
		if err := routingRepo.Update(&c); err != nil {
			t.Fatalf("failed to insert routing config: %v", err)
		}
	}

	banditEngine := bandit.NewEpsilonGreedy(0.0)
	engine := routing.NewEngine(routingRepo, banditEngine)

	// Give gpt-3.5-turbo a higher reward so it wins
	banditEngine.UpdateReward("gpt-3.5-turbo", 10.0)
	banditEngine.UpdateReward("gpt-4", 2.0)

	decision, err := engine.RouteRequest(struct {
		TeamID           string `json:"team_id"`
		RequestID        string `json:"request_id"`
		PromptComplexity string `json:"prompt_complexity"`
	}{
		TeamID:           "team-score-test",
		RequestID:        "req-score-1",
		PromptComplexity: "simple",
	})
	if err != nil {
		t.Fatalf("RouteRequest failed: %v", err)
	}

	// With pure exploitation and gpt-3.5-turbo having higher reward, it should be selected
	if decision.SelectedModel != "gpt-3.5-turbo" {
		t.Errorf("expected gpt-3.5-turbo (highest reward), got %s", decision.SelectedModel)
	}
}

func TestRoutingFlow_BanditStatsUpdated(t *testing.T) {
	db, cleanup := testutil.NewTestDB(t)
	defer cleanup()

	routingRepo := repo.NewRoutingRepo(db)
	banditEngine := bandit.NewEpsilonGreedy(0.0)
	engine := routing.NewEngine(routingRepo, banditEngine)

	configs := testutil.GenerateRoutingConfigs("team-stats-test")
	for _, c := range configs {
		if err := routingRepo.Update(&c); err != nil {
			t.Fatalf("failed to insert routing config: %v", err)
		}
	}

	// Route multiple requests
	for i := 0; i < 10; i++ {
		_, err := engine.RouteRequest(struct {
			TeamID           string `json:"team_id"`
			RequestID        string `json:"request_id"`
			PromptComplexity string `json:"prompt_complexity"`
		}{
			TeamID:           "team-stats-test",
			RequestID:        "req-stats-" + string(rune('0'+i)),
			PromptComplexity: "moderate",
		})
		if err != nil {
			t.Fatalf("RouteRequest %d failed: %v", i, err)
		}
	}

	// Update rewards
	banditEngine.UpdateReward("gpt-4", 5.0)
	banditEngine.UpdateReward("gpt-4-turbo", 3.0)
	banditEngine.UpdateReward("gpt-3.5-turbo", 4.0)

	stats := banditEngine.GetAllStats()

	// Verify stats were updated
	if len(stats) < 3 {
		t.Errorf("expected at least 3 model stats, got %d", len(stats))
	}

	gpt4Stats, exists := banditEngine.GetStats("gpt-4")
	if !exists {
		t.Error("gpt-4 stats should exist")
	}
	if gpt4Stats.AverageReward != 5.0 {
		t.Errorf("gpt-4 avg reward: expected 5.0, got %.4f", gpt4Stats.AverageReward)
	}
}

func TestRoutingFlow_RoutingDecisionLogged(t *testing.T) {
	db, cleanup := testutil.NewTestDB(t)
	defer cleanup()

	routingRepo := repo.NewRoutingRepo(db)
	routingDecisionRepo := repo.NewRoutingDecisionRepo(db)
	banditEngine := bandit.NewEpsilonGreedy(0.0)
	engine := routing.NewEngine(routingRepo, banditEngine)

	configs := testutil.GenerateRoutingConfigs("team-decision-test")
	for _, c := range configs {
		if err := routingRepo.Update(&c); err != nil {
			t.Fatalf("failed to insert routing config: %v", err)
		}
	}

	// Route a request (this should create a decision record via the handler)
	decision, err := engine.RouteRequest(struct {
		TeamID           string `json:"team_id"`
		RequestID        string `json:"request_id"`
		PromptComplexity string `json:"prompt_complexity"`
	}{
		TeamID:           "team-decision-test",
		RequestID:        "req-decision-1",
		PromptComplexity: "complex",
	})
	if err != nil {
		t.Fatalf("RouteRequest failed: %v", err)
	}

	// Verify decision fields are populated
	if decision.RequestID != "req-decision-1" {
		t.Errorf("expected request_id 'req-decision-1', got %s", decision.RequestID)
	}

	if decision.SelectedModel == "" {
		t.Error("selected model should not be empty")
	}

	if decision.BanditReward < 0 {
		t.Errorf("bandit reward should be >= 0, got %.4f", decision.BanditReward)
	}

	// Verify decision record can be created
	record := storage.RoutingDecisionRecord{
		ID:               "dec-1",
		TeamID:           "team-decision-test",
		RequestID:        decision.RequestID,
		PromptComplexity: decision.PromptComplexity,
		SelectedModel:    decision.SelectedModel,
		CostEstimate:     decision.CostEstimate,
		LatencyEstimate:  decision.LatencyEstimate,
		Reason:           decision.Reason,
		BanditReward:     decision.BanditReward,
		OccurredAt:       time.Now(),
	}

	if err := routingDecisionRepo.Create(&record); err != nil {
		t.Fatalf("failed to create routing decision record: %v", err)
	}

	// Verify decision was logged
	decisions, err := routingDecisionRepo.ListByTeam("team-decision-test", 10)
	if err != nil {
		t.Fatalf("failed to list routing decisions: %v", err)
	}

	if len(decisions) != 1 {
		t.Errorf("expected 1 routing decision, got %d", len(decisions))
	}

	if decisions[0].SelectedModel != decision.SelectedModel {
		t.Errorf("expected selected model %s, got %s", decision.SelectedModel, decisions[0].SelectedModel)
	}
}

func TestRoutingFlow_NoEnabledConfigs(t *testing.T) {
	db, cleanup := testutil.NewTestDB(t)
	defer cleanup()

	routingRepo := repo.NewRoutingRepo(db)
	banditEngine := bandit.NewEpsilonGreedy(0.1)
	engine := routing.NewEngine(routingRepo, banditEngine)

	// No configs inserted
	_, err := engine.RouteRequest(struct {
		TeamID           string `json:"team_id"`
		RequestID        string `json:"request_id"`
		PromptComplexity string `json:"prompt_complexity"`
	}{
		TeamID:           "team-empty",
		RequestID:        "req-empty",
		PromptComplexity: "simple",
	})
	if err == nil {
		t.Error("expected error for no configs, got nil")
	}
}

func TestRoutingFlow_DisabledConfigs(t *testing.T) {
	db, cleanup := testutil.NewTestDB(t)
	defer cleanup()

	routingRepo := repo.NewRoutingRepo(db)
	banditEngine := bandit.NewEpsilonGreedy(0.1)
	engine := routing.NewEngine(routingRepo, banditEngine)

	// Insert only disabled configs
	disabledConfigs := []storage.RoutingConfig{
		{
			ID:          "rc-disabled",
			TeamID:      "team-disabled",
			ModelName:   "gpt-4",
			Enabled:     false,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
	}
	for _, c := range disabledConfigs {
		if err := routingRepo.Update(&c); err != nil {
			t.Fatalf("failed to insert disabled config: %v", err)
		}
	}

	_, err := engine.RouteRequest(struct {
		TeamID           string `json:"team_id"`
		RequestID        string `json:"request_id"`
		PromptComplexity string `json:"prompt_complexity"`
	}{
		TeamID:           "team-disabled",
		RequestID:        "req-disabled",
		PromptComplexity: "simple",
	})
	if err == nil {
		t.Error("expected error for all disabled configs, got nil")
	}
}

func TestRoutingFlow_UpdateReward(t *testing.T) {
	db, cleanup := testutil.NewTestDB(t)
	defer cleanup()

	routingRepo := repo.NewRoutingRepo(db)
	banditEngine := bandit.NewEpsilonGreedy(0.1)
	engine := routing.NewEngine(routingRepo, banditEngine)

	// Route a request first to register models
	configs := testutil.GenerateRoutingConfigs("team-reward-test")
	for _, c := range configs {
		if err := routingRepo.Update(&c); err != nil {
			t.Fatalf("failed to insert config: %v", err)
		}
	}

	_, err := engine.RouteRequest(struct {
		TeamID           string `json:"team_id"`
		RequestID        string `json:"request_id"`
		PromptComplexity string `json:"prompt_complexity"`
	}{
		TeamID:           "team-reward-test",
		RequestID:        "req-reward-1",
		PromptComplexity: "simple",
	})
	if err != nil {
		t.Fatalf("RouteRequest failed: %v", err)
	}

	// Update reward
	engine.UpdateReward("gpt-4", 7.5)

	stats, exists := banditEngine.GetStats("gpt-4")
	if !exists {
		t.Fatal("gpt-4 stats should exist after reward update")
	}

	if stats.AverageReward != 7.5 {
		t.Errorf("expected avg reward 7.5, got %.4f", stats.AverageReward)
	}
}

func TestRoutingFlow_CacheEndpoint(t *testing.T) {
	db, cleanup := testutil.NewTestDB(t)
	defer cleanup()

	routingRepo := repo.NewRoutingRepo(db)

	configs := testutil.GenerateRoutingConfigs("team-cache-test")
	for _, c := range configs {
		if err := routingRepo.Update(&c); err != nil {
			t.Fatalf("failed to insert config: %v", err)
		}
	}

	// Get all configs
	allConfigs, err := routingRepo.GetAllConfigs()
	if err != nil {
		t.Fatalf("failed to get all configs: %v", err)
	}

	if len(allConfigs) != 3 {
		t.Errorf("expected 3 configs, got %d", len(allConfigs))
	}

	// Get enabled configs for team
	enabledConfigs, err := routingRepo.GetEnabledConfigs("team-cache-test")
	if err != nil {
		t.Fatalf("failed to get enabled configs: %v", err)
	}

	if len(enabledConfigs) != 3 {
		t.Errorf("expected 3 enabled configs, got %d", len(enabledConfigs))
	}
}
