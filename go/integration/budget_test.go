package integration

import (
	"testing"
	"time"

	"github.com/saurabh-deochake/abacus-ai/go/integration/testutil"
	"github.com/saurabh-deochake/abacus-ai/go/pkg/engine/budget"
	"github.com/saurabh-deochake/abacus-ai/go/pkg/storage"
	"github.com/saurabh-deochake/abacus-ai/go/pkg/storage/repo"
)

func TestBudgetLifecycle_CreateAndList(t *testing.T) {
	db, cleanup := testutil.NewTestDB(t)
	defer cleanup()

	budgetRepo := repo.NewBudgetRepo(db)
	spendRepo := repo.NewSpendRepo(db)

	bgt := testutil.GenerateBudget("team-budget-test")
	if err := budgetRepo.Create(bgt); err != nil {
		t.Fatalf("failed to create budget: %v", err)
	}

	budgets, err := budgetRepo.List("team-budget-test", "monthly")
	if err != nil {
		t.Fatalf("failed to list budgets: %v", err)
	}

	if len(budgets) != 1 {
		t.Errorf("expected 1 budget, got %d", len(budgets))
	}

	if budgets[0].ID != bgt.ID {
		t.Errorf("expected budget ID %s, got %s", bgt.ID, budgets[0].ID)
	}

	if budgets[0].AmountUSD != 10000.0 {
		t.Errorf("expected amount 10000, got %.2f", budgets[0].AmountUSD)
	}

	// Verify service wiring
	_ = &budgetServiceTest{
		BudgetRepo: budgetRepo,
		SpendRepo:  spendRepo,
	}
}

func TestBudgetLifecycle_SpendEventsAndCRB(t *testing.T) {
	db, cleanup := testutil.NewTestDB(t)
	defer cleanup()

	budgetRepo := repo.NewBudgetRepo(db)
	spendRepo := repo.NewSpendRepo(db)

	bgt := testutil.GenerateBudget("team-crb-test")
	if err := budgetRepo.Create(bgt); err != nil {
		t.Fatalf("failed to create budget: %v", err)
	}

	// Insert spend events
	events := testutil.GenerateSpendEvents(30, "team-crb-test")
	for _, e := range events {
		if err := spendRepo.Create(&e); err != nil {
			t.Fatalf("failed to create spend event: %v", err)
		}
	}

	// Calculate CRB using historical spend from budget
	result := budget.CalculateCRB(
		bgt.HistoricalSpend,
		bgt.GrowthFactor,
		bgt.CostControlFactor,
		bgt.VariabilityFactor,
		bgt.AmountUSD,
	)

	if result.RecommendedSpendLimit <= 0 {
		t.Errorf("CRB recommended limit should be positive, got %.2f", result.RecommendedSpendLimit)
	}

	if result.RecommendedSpendLimit > bgt.AmountUSD {
		t.Errorf("CRB should be capped by available budget, got %.2f > %.2f",
			result.RecommendedSpendLimit, bgt.AmountUSD)
	}

	expectedGrowth := 1.0 + bgt.GrowthFactor
	if result.Factors.Growth != expectedGrowth {
		t.Errorf("CRB growth factor: expected %.4f, got %.4f", expectedGrowth, result.Factors.Growth)
	}

	if result.Formula == "" {
		t.Error("CRB formula should not be empty")
	}
}

func TestBudgetLifecycle_CheckEnforcement_Allow(t *testing.T) {
	db, cleanup := testutil.NewTestDB(t)
	defer cleanup()

	budgetRepo := repo.NewBudgetRepo(db)

	bgt := testutil.GenerateBudget("team-enforce-allow")
	if err := budgetRepo.Create(bgt); err != nil {
		t.Fatalf("failed to create budget: %v", err)
	}

	b, err := budgetRepo.GetByID(bgt.ID)
	if err != nil {
		t.Fatalf("failed to get budget: %v", err)
	}

	result := budget.CheckBudgetEnforcement(100.0, b.AmountUSD, 0.8)

	if result.Action != budget.EnforceAllow {
		t.Errorf("expected allow, got %s", result.Action)
	}

	if result.CurrentSpend != 100.0 {
		t.Errorf("expected current spend 100, got %.2f", result.CurrentSpend)
	}

	if result.BudgetLimit != 10000.0 {
		t.Errorf("expected budget limit 10000, got %.2f", result.BudgetLimit)
	}

	if result.Message == "" {
		t.Error("message should not be empty")
	}
}

func TestBudgetLifecycle_CheckEnforcement_Warn(t *testing.T) {
	db, cleanup := testutil.NewTestDB(t)
	defer cleanup()

	budgetRepo := repo.NewBudgetRepo(db)

	bgt := testutil.GenerateBudget("team-enforce-warn")
	if err := budgetRepo.Create(bgt); err != nil {
		t.Fatalf("failed to create budget: %v", err)
	}

	b, err := budgetRepo.GetByID(bgt.ID)
	if err != nil {
		t.Fatalf("failed to get budget: %v", err)
	}

	result := budget.CheckBudgetEnforcement(8500.0, b.AmountUSD, 0.8)

	if result.Action != budget.EnforceWarn {
		t.Errorf("expected warn, got %s", result.Action)
	}

	if result.Threshold != 0.8 {
		t.Errorf("expected threshold 0.8, got %.4f", result.Threshold)
	}
}

func TestBudgetLifecycle_CheckEnforcement_Block(t *testing.T) {
	db, cleanup := testutil.NewTestDB(t)
	defer cleanup()

	budgetRepo := repo.NewBudgetRepo(db)

	bgt := testutil.GenerateBudget("team-enforce-block")
	if err := budgetRepo.Create(bgt); err != nil {
		t.Fatalf("failed to create budget: %v", err)
	}

	b, err := budgetRepo.GetByID(bgt.ID)
	if err != nil {
		t.Fatalf("failed to get budget: %v", err)
	}

	result := budget.CheckBudgetEnforcement(10000.0, b.AmountUSD, 0.8)

	if result.Action != budget.EnforceBlock {
		t.Errorf("expected block, got %s", result.Action)
	}

	if result.CurrentSpend != 10000.0 {
		t.Errorf("expected current spend 10000, got %.2f", result.CurrentSpend)
	}
}

func TestBudgetLifecycle_CheckEnforcement_Exceeds(t *testing.T) {
	db, cleanup := testutil.NewTestDB(t)
	defer cleanup()

	budgetRepo := repo.NewBudgetRepo(db)

	bgt := testutil.GenerateBudget("team-enforce-exceed")
	if err := budgetRepo.Create(bgt); err != nil {
		t.Fatalf("failed to create budget: %v", err)
	}

	b, err := budgetRepo.GetByID(bgt.ID)
	if err != nil {
		t.Fatalf("failed to get budget: %v", err)
	}

	result := budget.CheckBudgetEnforcement(15000.0, b.AmountUSD, 0.8)

	if result.Action != budget.EnforceBlock {
		t.Errorf("expected block for overspend, got %s", result.Action)
	}

	if result.CurrentSpend != 15000.0 {
		t.Errorf("expected current spend 15000, got %.2f", result.CurrentSpend)
	}
}

func TestBudgetLifecycle_UCRB_CloudAndLLM(t *testing.T) {
	db, cleanup := testutil.NewTestDB(t)
	defer cleanup()

	budgetRepo := repo.NewBudgetRepo(db)

	bgt := testutil.GenerateBudget("team-ucrb-test")
	if err := budgetRepo.Create(bgt); err != nil {
		t.Fatalf("failed to create budget: %v", err)
	}

	b, err := budgetRepo.GetByID(bgt.ID)
	if err != nil {
		t.Fatalf("failed to get budget: %v", err)
	}

	cloudSpend := []float64{800, 900, 700, 850, 750}
	llmSpend := []float64{400, 450, 350, 420, 380}

	var totalSpend float64
	for _, s := range cloudSpend {
		totalSpend += s
	}
	for _, s := range llmSpend {
		totalSpend += s
	}

	result := budget.CalculateUCRB(
		totalSpend,
		b.GrowthFactor,
		b.CostControlFactor,
		b.VariabilityFactor,
		b.AmountUSD,
	)

	if result.RecommendedSpendLimit > b.AmountUSD {
		t.Errorf("UCRB should be capped by available budget, got %.2f > %.2f",
			result.RecommendedSpendLimit, b.AmountUSD)
	}

	if result.Formula == "" {
		t.Error("UCRB formula should not be empty")
	}

	expectedGrowth := 1.0 + b.GrowthFactor
	if result.Factors.Growth != expectedGrowth {
		t.Errorf("UCRB growth factor: expected %.4f, got %.4f", expectedGrowth, result.Factors.Growth)
	}
}

func TestBudgetLifecycle_UpdateAndDelete(t *testing.T) {
	db, cleanup := testutil.NewTestDB(t)
	defer cleanup()

	budgetRepo := repo.NewBudgetRepo(db)

	bgt := testutil.GenerateBudget("team-update-test")
	if err := budgetRepo.Create(bgt); err != nil {
		t.Fatalf("failed to create budget: %v", err)
	}

	updated, err := budgetRepo.GetByID(bgt.ID)
	if err != nil {
		t.Fatalf("failed to get budget: %v", err)
	}

	updated.Name = "updated budget name"
	updated.AmountUSD = 15000.0
	updated.UpdatedAt = time.Now()

	if err := budgetRepo.Update(updated); err != nil {
		t.Fatalf("failed to update budget: %v", err)
	}

	retrieved, err := budgetRepo.GetByID(bgt.ID)
	if err != nil {
		t.Fatalf("failed to get updated budget: %v", err)
	}

	if retrieved.Name != "updated budget name" {
		t.Errorf("expected updated name, got %s", retrieved.Name)
	}

	if retrieved.AmountUSD != 15000.0 {
		t.Errorf("expected updated amount 15000, got %.2f", retrieved.AmountUSD)
	}

	if err := budgetRepo.Delete(bgt.ID); err != nil {
		t.Fatalf("failed to delete budget: %v", err)
	}

	_, err = budgetRepo.GetByID(bgt.ID)
	if err == nil {
		t.Error("budget should not exist after deletion")
	}
}

func TestBudgetLifecycle_SumByProvider(t *testing.T) {
	db, cleanup := testutil.NewTestDB(t)
	defer cleanup()

	spendRepo := repo.NewSpendRepo(db)

	events := testutil.GenerateSpendEvents(20, "team-sum-test")
	for _, e := range events {
		if err := spendRepo.Create(&e); err != nil {
			t.Fatalf("failed to create spend event: %v", err)
		}
	}

	sumByProvider, err := spendRepo.SumByProvider("team-sum-test")
	if err != nil {
		t.Fatalf("failed to sum by provider: %v", err)
	}

	if len(sumByProvider) == 0 {
		t.Error("expected non-empty provider sum")
	}

	totalSpend, err := spendRepo.TotalSpend()
	if err != nil {
		t.Fatalf("failed to get total spend: %v", err)
	}

	if totalSpend <= 0 {
		t.Errorf("expected positive total spend, got %.2f", totalSpend)
	}

	teamSpend, err := spendRepo.SumByTeamForTeam("team-sum-test")
	if err != nil {
		t.Fatalf("failed to sum by team: %v", err)
	}

	if teamSpend <= 0 {
		t.Errorf("expected positive team spend, got %.2f", teamSpend)
	}
}

func TestBudgetLifecycle_TotalSpend(t *testing.T) {
	db, cleanup := testutil.NewTestDB(t)
	defer cleanup()

	spendRepo := repo.NewSpendRepo(db)

	total, err := spendRepo.TotalSpend()
	if err != nil {
		t.Fatalf("failed to get total spend: %v", err)
	}
	if total != 0 {
		t.Errorf("expected 0 total spend on empty DB, got %.2f", total)
	}

	events := testutil.GenerateSpendEvents(10, "team-total-test")
	for _, e := range events {
		if err := spendRepo.Create(&e); err != nil {
			t.Fatalf("failed to create spend event: %v", err)
		}
	}

	total, err = spendRepo.TotalSpend()
	if err != nil {
		t.Fatalf("failed to get total spend: %v", err)
	}
	if total <= 0 {
		t.Errorf("expected positive total spend, got %.2f", total)
	}
}

func TestBudgetLifecycle_ListWithFilters(t *testing.T) {
	db, cleanup := testutil.NewTestDB(t)
	defer cleanup()

	budgetRepo := repo.NewBudgetRepo(db)

	budgets := []*storage.Budget{
		{
			ID:        "budget-1",
			Name:      "team-a monthly",
			TeamID:    "team-a",
			AmountUSD: 5000.0,
			Period:    "monthly",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		{
			ID:        "budget-2",
			Name:      "team-a quarterly",
			TeamID:    "team-a",
			AmountUSD: 15000.0,
			Period:    "quarterly",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		{
			ID:        "budget-3",
			Name:      "team-b monthly",
			TeamID:    "team-b",
			AmountUSD: 8000.0,
			Period:    "monthly",
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
	}

	for _, b := range budgets {
		if err := budgetRepo.Create(b); err != nil {
			t.Fatalf("failed to create budget: %v", err)
		}
	}

	teamBudgets, err := budgetRepo.List("team-a", "")
	if err != nil {
		t.Fatalf("failed to list by team: %v", err)
	}
	if len(teamBudgets) != 2 {
		t.Errorf("expected 2 budgets for team-a, got %d", len(teamBudgets))
	}

	monthlyBudgets, err := budgetRepo.List("", "monthly")
	if err != nil {
		t.Fatalf("failed to list by period: %v", err)
	}
	if len(monthlyBudgets) != 2 {
		t.Errorf("expected 2 monthly budgets, got %d", len(monthlyBudgets))
	}

	combined, err := budgetRepo.List("team-a", "monthly")
	if err != nil {
		t.Fatalf("failed to list by team+period: %v", err)
	}
	if len(combined) != 1 {
		t.Errorf("expected 1 budget for team-a monthly, got %d", len(combined))
	}

	none, err := budgetRepo.List("team-nonexistent", "")
	if err != nil {
		t.Fatalf("failed to list nonexistent team: %v", err)
	}
	if len(none) != 0 {
		t.Errorf("expected 0 budgets for nonexistent team, got %d", len(none))
	}
}

func TestBudgetLifecycle_BreachRecord(t *testing.T) {
	db, cleanup := testutil.NewTestDB(t)
	defer cleanup()

	budgetRepo := repo.NewBudgetRepo(db)
	breachRepo := repo.NewBreachRepo(db)

	bgt := testutil.GenerateBudget("team-breach-test")
	if err := budgetRepo.Create(bgt); err != nil {
		t.Fatalf("failed to create budget: %v", err)
	}

	breach := storage.BreachRecord{
		ID:            "breach-1",
		BudgetID:      bgt.ID,
		Threshold:     0.8,
		SpendAtBreach: 10000.0,
		ActionTaken:   string(budget.EnforceBlock),
		OccurredAt:    time.Now(),
	}

	if err := breachRepo.Create(&breach); err != nil {
		t.Fatalf("failed to create breach record: %v", err)
	}

	breaches, err := breachRepo.ListByBudget(bgt.ID)
	if err != nil {
		t.Fatalf("failed to list breaches: %v", err)
	}

	if len(breaches) != 1 {
		t.Errorf("expected 1 breach, got %d", len(breaches))
	}

	if breaches[0].SpendAtBreach != 10000.0 {
		t.Errorf("expected spend at breach 10000, got %.2f", breaches[0].SpendAtBreach)
	}
}

// budgetServiceTest is a minimal copy of handlers.BudgetService for testing.
type budgetServiceTest struct {
	BudgetRepo *repo.BudgetRepo
	SpendRepo  *repo.SpendRepo
}

func TestCRBEdgeCases(t *testing.T) {
	db, cleanup := testutil.NewTestDB(t)
	defer cleanup()

	_ = repo.NewBudgetRepo(db)

	zeroSpendBudget := &storage.Budget{
		ID:                "budget-zero",
		Name:              "zero spend",
		TeamID:            "team-zero",
		AmountUSD:         5000.0,
		Period:            "monthly",
		GrowthFactor:      0.05,
		CostControlFactor: 0.10,
		VariabilityFactor: 0.15,
		HistoricalSpend:   []float64{},
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}

	result := budget.CalculateCRB(
		zeroSpendBudget.HistoricalSpend,
		zeroSpendBudget.GrowthFactor,
		zeroSpendBudget.CostControlFactor,
		zeroSpendBudget.VariabilityFactor,
		zeroSpendBudget.AmountUSD,
	)

	if result.RecommendedSpendLimit != 0 {
		t.Errorf("CRB with empty historical spend should be 0, got %.2f", result.RecommendedSpendLimit)
	}

	highSpendBudget := &storage.Budget{
		ID:                "budget-high",
		Name:              "high spend",
		TeamID:            "team-high",
		AmountUSD:         1000.0,
		Period:            "monthly",
		GrowthFactor:      0.05,
		CostControlFactor: 0.0,
		VariabilityFactor: 0.0,
		HistoricalSpend:   []float64{5000, 6000, 7000},
		CreatedAt:         time.Now(),
		UpdatedAt:         time.Now(),
	}

	result2 := budget.CalculateCRB(
		highSpendBudget.HistoricalSpend,
		highSpendBudget.GrowthFactor,
		highSpendBudget.CostControlFactor,
		highSpendBudget.VariabilityFactor,
		highSpendBudget.AmountUSD,
	)

	if result2.RecommendedSpendLimit > highSpendBudget.AmountUSD {
		t.Errorf("CRB should be capped at available budget, got %.2f > %.2f",
			result2.RecommendedSpendLimit, highSpendBudget.AmountUSD)
	}
}

func TestSpendRepoListPagination(t *testing.T) {
	db, cleanup := testutil.NewTestDB(t)
	defer cleanup()

	spendRepo := repo.NewSpendRepo(db)

	events := testutil.GenerateSpendEvents(20, "team-pag-test")
	for _, e := range events {
		if err := spendRepo.Create(&e); err != nil {
			t.Fatalf("failed to create spend event: %v", err)
		}
	}

	page1Events, total, err := spendRepo.List("team-pag-test", "", 1, 5)
	if err != nil {
		t.Fatalf("failed to list page 1: %v", err)
	}

	if total != 20 {
		t.Errorf("expected total 20, got %d", total)
	}

	if len(page1Events) != 5 {
		t.Errorf("expected 5 events on page 1, got %d", len(page1Events))
	}

	page2Events, _, err := spendRepo.List("team-pag-test", "", 2, 5)
	if err != nil {
		t.Fatalf("failed to list page 2: %v", err)
	}

	if len(page2Events) != 5 {
		t.Errorf("expected 5 events on page 2, got %d", len(page2Events))
	}
}
