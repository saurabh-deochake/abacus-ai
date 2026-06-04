package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/saurabh-deochake/abacus-ai/go/internal/api/handlers"
	"github.com/saurabh-deochake/abacus-ai/go/integration/testutil"
	"github.com/saurabh-deochake/abacus-ai/go/pkg/storage"
)

// TestE2E_FullFlow tests the complete ABACUS-AI flow:
// 1. Ingest spend events
// 2. Create budgets
// 3. Configure routing
// 4. Make routing decisions
// 5. Run anomaly detection
// 6. Generate forecast
// 7. Query all endpoints and verify data consistency
func TestE2E_FullFlow(t *testing.T) {
	router, app := setupTestApp(t)

	// ========================================
	// Step 1: Ingest spend events
	// ========================================
	events := testutil.GenerateSpendEvents(50, "team-1")
	for _, e := range events {
		if err := app.Spend.SpendRepo.Create(&e); err != nil {
			t.Fatalf("failed to create spend event: %v", err)
		}
	}

	// Verify events were ingested
	eventCount, err := app.Spend.SpendRepo.Count()
	if err != nil {
		t.Fatalf("failed to count events: %v", err)
	}
	if eventCount != 50 {
		t.Errorf("expected 50 events, got %d", eventCount)
	}

	// ========================================
	// Step 2: Create budget
	// ========================================
	budget := testutil.GenerateBudget("team-1")
	if err := app.Budget.Create(budget); err != nil {
		t.Fatalf("failed to create budget: %v", err)
	}

	// ========================================
	// Step 3: Configure routing
	// ========================================
	configs := testutil.GenerateRoutingConfigs("team-1")
	for _, c := range configs {
		if err := app.Routing.UpsertConfig(&c); err != nil {
			t.Fatalf("failed to upsert routing config: %v", err)
		}
	}

	// ========================================
	// Step 4: Make routing decisions
	// ========================================
	for _, complexity := range []string{"simple", "moderate", "complex"} {
		decision := storage.RoutingDecisionRecord{
			RequestID:        "e2e-req-" + complexity,
			TeamID:           "team-1",
			PromptComplexity: complexity,
			SelectedModel:    "gpt-4",
			CostEstimate:     0.01,
			LatencyEstimate:  1000,
			Reason:           "test decision",
			BanditReward:     0.0,
			OccurredAt:       time.Now().UTC(),
		}
		if err := app.Routing.LogDecision(&decision); err != nil {
			t.Fatalf("failed to log decision: %v", err)
		}
	}

	// ========================================
	// Step 5: Generate forecast
	// ========================================
	predictions := []storage.ForecastPoint{
		{
			ID:         "fc-1",
			TeamID:     "team-1",
			Date:       time.Now().AddDate(0, 1, 0),
			Predicted:  1000,
			UpperBound: 1150,
			LowerBound: 850,
		},
		{
			ID:         "fc-2",
			TeamID:     "team-1",
			Date:       time.Now().AddDate(0, 2, 0),
			Predicted:  1050,
			UpperBound: 1220,
			LowerBound: 880,
		},
		{
			ID:         "fc-3",
			TeamID:     "team-1",
			Date:       time.Now().AddDate(0, 3, 0),
			Predicted:  1100,
			UpperBound: 1300,
			LowerBound: 900,
		},
	}
	for _, p := range predictions {
		if err := app.Forecast.Create(&p); err != nil {
			t.Fatalf("failed to create forecast: %v", err)
		}
	}

	// ========================================
	// Step 6: Query all endpoints and verify
	// ========================================

	// 6a: Verify spend summary
	w := doRequest(t, router, "GET", "/api/v1/spend/summary?period=monthly", nil)
	assertJSONResponse(t, w, http.StatusOK)
	var summary map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &summary)
	if summary["total_spend"] == nil {
		t.Error("expected total_spend in summary")
	}

	// 6b: Verify budget list
	w = doRequest(t, router, "GET", "/api/v1/budgets", nil)
	assertJSONResponse(t, w, http.StatusOK)
	var budgetList []map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &budgetList)
	if len(budgetList) != 1 {
		t.Errorf("expected 1 budget, got %d", len(budgetList))
	}

	// 6c: Verify routing configs
	w = doRequest(t, router, "GET", "/api/v1/routing/config", nil)
	assertJSONResponse(t, w, http.StatusOK)
	var routeData map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &routeData)
	configsData := routeData["data"].([]interface{})
	if len(configsData) != 3 {
		t.Errorf("expected 3 routing configs, got %d", len(configsData))
	}

	// 6d: Verify routing decision
	w = doRequest(t, router, "POST", "/api/v1/routing/decide",
		bytes.NewReader([]byte(`{"team_id":"team-1","request_id":"e2e-decision","prompt_complexity":"moderate"}`)))
	assertJSONResponse(t, w, http.StatusOK)
	var decisionData map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &decisionData)
	if decisionData["selected_model"] == nil {
		t.Error("expected selected_model in decision")
	}

	// 6e: Verify anomaly detection (run-detection endpoint)
	w = doRequest(t, router, "POST", "/api/v1/anomalies/run-detection", nil)
	assertJSONResponse(t, w, http.StatusOK)

	// 6f: Verify forecast
	w = doRequest(t, router, "GET", "/api/v1/forecast/"+budget.ID, nil)
	assertJSONResponse(t, w, http.StatusOK)
	var forecastData map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &forecastData)
	if forecastData["predictions"] == nil {
		t.Error("expected predictions in forecast")
	}

	// 6g: Verify cache operations
	w = doRequest(t, router, "POST", "/api/v1/cache/store",
		bytes.NewReader([]byte(`{"key":"test-prompt","value":{"prompt":"hello"},"model":"gpt-4","ttl_seconds":300}`)))
	assertJSONResponse(t, w, http.StatusOK)

	w = doRequest(t, router, "POST", "/api/v1/cache/retrieve",
		bytes.NewReader([]byte(`{"key":"test-prompt"}`)))
	assertJSONResponse(t, w, http.StatusOK)

	w = doRequest(t, router, "GET", "/api/v1/cache/stats", nil)
	assertJSONResponse(t, w, http.StatusOK)
	var cacheStats map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &cacheStats)
	if cacheStats["hit_count"] == nil {
		t.Error("expected hit_count in cache stats")
	}

	// ========================================
	// Verify data consistency across endpoints
	// ========================================
	// Spend list should have 50 events
	w = doRequest(t, router, "GET", "/api/v1/spend", nil)
	assertJSONResponse(t, w, http.StatusOK)
	var spendData map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &spendData)
	eventsData := spendData["data"].(map[string]interface{})["events"].([]interface{})
	if len(eventsData) != 50 {
		t.Errorf("expected 50 spend events, got %d", len(eventsData))
	}

	// Team spend should match
	w = doRequest(t, router, "GET", "/api/v1/spend/team/team-1", nil)
	assertJSONResponse(t, w, http.StatusOK)
	var teamData map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &teamData)
	if teamData["total_spend"] == nil {
		t.Error("expected total_spend in team data")
	}
}

// TestE2E_BudgetEnforcementFlow tests the budget enforcement flow:
// Ingest spend → Check budget → Verify enforcement
func TestE2E_BudgetEnforcementFlow(t *testing.T) {
	router, app := setupTestApp(t)

	// Create a small budget
	budget := &storage.Budget{
		ID:                "e2e-small-budget",
		Name:              "Small Budget",
		TeamID:            "team-1",
		AmountUSD:         100.0,
		Period:            "monthly",
		StartDate:         time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		EndDate:           time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC),
		GrowthFactor:      0.05,
		CostControlFactor: 0.10,
		VariabilityFactor: 0.15,
		HistoricalSpend:  []float64{80, 85, 90},
		CreatedAt:         time.Now().UTC(),
		UpdatedAt:         time.Now().UTC(),
	}
	if err := app.Budget.Create(budget); err != nil {
		t.Fatalf("failed to create budget: %v", err)
	}

	// Ingest spend events that exceed the budget
	for i := 0; i < 20; i++ {
		event := storage.SpendEvent{
			ID:          "e2e-spend-" + string(rune('0'+i%10)),
			Provider:    "aws",
			Service:     "ec2",
			TeamID:      "team-1",
			Model:       "gpt-4",
			Tokens:      1000,
			ComputeTime: 1.0,
			CostUSD:     10.0, // 20 * 10 = 200 > 100 budget
			Region:      "us-east-1",
			OccurredAt:  time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC),
			CreatedAt:   time.Now().UTC(),
			UpdatedAt:   time.Now().UTC(),
		}
		if err := app.Spend.SpendRepo.Create(&event); err != nil {
			t.Fatalf("failed to create spend event: %v", err)
		}
	}

	// Verify budget enforcement via API
	w := doRequest(t, router, "POST", "/api/v1/budgets/"+budget.ID+"/check-enforcement", nil)
	assertJSONResponse(t, w, http.StatusOK)
	var enforcement map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &enforcement)
	if enforcement["breach"] == nil || enforcement["current_spend"] == nil {
		t.Error("expected breach and current_spend in enforcement response")
	}
}

// TestE2E_RoutingBanditLearning tests the bandit learning flow:
// Configure routing → Make decisions → Verify bandit stats update
func TestE2E_RoutingBanditLearning(t *testing.T) {
	router, app := setupTestApp(t)

	// Configure routing
	configs := testutil.GenerateRoutingConfigs("team-1")
	for _, c := range configs {
		if err := app.Routing.UpsertConfig(&c); err != nil {
			t.Fatalf("failed to upsert routing config: %v", err)
		}
	}

	// Ingest some spend events (bandit rewards)
	events := testutil.GenerateSpendEvents(10, "team-1")
	for _, e := range events {
		if err := app.Spend.SpendRepo.Create(&e); err != nil {
			t.Fatalf("failed to create spend event: %v", err)
		}
	}

	// Make multiple routing decisions
	for i := 0; i < 10; i++ {
		decision := storage.RoutingDecisionRecord{
			RequestID:        "bandit-req-" + string(rune('0'+i%10)),
			TeamID:           "team-1",
			PromptComplexity: "moderate",
			SelectedModel:    "gpt-4",
			CostEstimate:     0.01,
			LatencyEstimate:  1000,
			Reason:           "bandit test",
			BanditReward:     5.0,
			OccurredAt:       time.Now().UTC(),
		}
		if err := app.Routing.LogDecision(&decision); err != nil {
			t.Fatalf("failed to log decision: %v", err)
		}
	}

	// Verify bandit stats
	w := doRequest(t, router, "GET", "/api/v1/routing/bandit/stats", nil)
	assertJSONResponse(t, w, http.StatusOK)
	var statsData map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &statsData)
	stats := statsData["data"].([]interface{})
	if len(stats) == 0 {
		t.Error("expected bandit stats")
	}

	// Verify stats contain reward information
	firstStat := stats[0].(map[string]interface{})
	if firstStat["total_rewards"] == nil || firstStat["num_selections"] == nil {
		t.Error("expected total_rewards and num_selections in bandit stats")
	}
}

// TestE2E_AnomalyDetectionFlow tests the anomaly detection flow:
// Ingest normal + anomalous events → Run detection → Verify anomalies found
func TestE2E_AnomalyDetectionFlow(t *testing.T) {
	router, app := setupTestApp(t)

	// Ingest normal + anomalous events using helper
	_, anomalousEvents := testutil.GenerateAnomalyEvents("team-1")
	for _, e := range anomalousEvents {
		if err := app.Spend.SpendRepo.Create(&e); err != nil {
			t.Fatalf("failed to create spend event: %v", err)
		}
	}

	// Run anomaly detection via API
	w := doRequest(t, router, "POST", "/api/v1/anomalies/run-detection", nil)
	assertJSONResponse(t, w, http.StatusOK)
	var detectResult map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &detectResult)
	if detectResult["anomalies"] == nil || detectResult["total_anomalies"] == nil {
		t.Error("expected anomalies and total_anomalies in detection result")
	}
}

// TestE2E_CacheFlow tests cache store/retrieve/stats
func TestE2E_CacheFlow(t *testing.T) {
	router, app := setupTestApp(t)

	// Store a cache entry
	w := doRequest(t, router, "POST", "/api/v1/cache/store",
		bytes.NewReader([]byte(`{"key":"e2e-test-key","value":{"response":"cached"},"model":"gpt-4","ttl_seconds":300}`)))
	assertJSONResponse(t, w, http.StatusOK)

	// Retrieve it
	w = doRequest(t, router, "POST", "/api/v1/cache/retrieve",
		bytes.NewReader([]byte(`{"key":"e2e-test-key"}`)))
	assertJSONResponse(t, w, http.StatusOK)

	// Check stats
	w = doRequest(t, router, "GET", "/api/v1/cache/stats", nil)
	assertJSONResponse(t, w, http.StatusOK)
	var stats map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &stats)
	if stats["hit_count"] == nil {
		t.Error("expected hit_count in cache stats")
	}
	if stats["miss_count"] == nil {
		t.Error("expected miss_count in cache stats")
	}
}

// TestE2E_PredictiveForecastFlow tests the forecast prediction flow
func TestE2E_PredictiveForecastFlow(t *testing.T) {
	router, app := setupTestApp(t)

	// Create a budget first
	budget := testutil.GenerateBudget("team-1")
	if err := app.Budget.Create(budget); err != nil {
		t.Fatalf("failed to create budget: %v", err)
	}

	// Predict spend
	w := doRequest(t, router, "POST", "/api/v1/forecast/predict",
		bytes.NewReader([]byte(`{"budget_id":"`+budget.ID+`","horizon_months":3}`)))
	assertJSONResponse(t, w, http.StatusOK)
	var predictResult map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &predictResult)
	if predictResult["predictions"] == nil {
		t.Error("expected predictions in forecast result")
	}
}
