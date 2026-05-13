package budget

import (
	"math"
	"testing"
)

func assertAlmostEqual(t *testing.T, expected, actual, epsilon float64, label string) {
	t.Helper()
	if math.Abs(expected-actual) > epsilon {
		t.Errorf("%s: expected %.4f, got %.4f (diff %.6f)", label, expected, actual, math.Abs(expected-actual))
	}
}

func TestCalculateCRB(t *testing.T) {
	historicalSpend := []float64{1000, 1100, 1050, 1200}
	growthFactor := 0.05
	costControlFactor := 0.10
	variabilityFactor := 0.15
	availableBudget := 50000.0

	result := CalculateCRB(historicalSpend, growthFactor, costControlFactor, variabilityFactor, availableBudget)

	// Expected: min(4350 * 1.05 * 0.90 * 1.15, 50000) = min(4727.36, 50000) = 4727.36
	expected := 4727.36
	assertAlmostEqual(t, expected, result.RecommendedSpendLimit, 0.01, "CRB recommended limit")

	if result.AvailableBudget != availableBudget {
		t.Errorf("CRB available budget: expected %.2f, got %.2f", availableBudget, result.AvailableBudget)
	}

	if result.Factors.Growth != 1.05 {
		t.Errorf("CRB growth factor: expected 1.05, got %.4f", result.Factors.Growth)
	}

	if result.Factors.CostControl != 0.90 {
		t.Errorf("CRB cost control factor: expected 0.90, got %.4f", result.Factors.CostControl)
	}

	if result.Factors.Variability != 1.15 {
		t.Errorf("CRB variability factor: expected 1.15, got %.4f", result.Factors.Variability)
	}

	if result.Formula == "" {
		t.Error("CRB formula should not be empty")
	}
}

func TestCalculateCRB_CappedByBudget(t *testing.T) {
	historicalSpend := []float64{10000, 11000, 12000, 13000}
	growthFactor := 0.05
	costControlFactor := 0.0
	variabilityFactor := 0.0
	availableBudget := 10000.0

	result := CalculateCRB(historicalSpend, growthFactor, costControlFactor, variabilityFactor, availableBudget)

	// Expected: min(46200 * 1.05, 10000) = min(48510, 10000) = 10000
	expected := 10000.0
	assertAlmostEqual(t, expected, result.RecommendedSpendLimit, 0.01, "CRB capped by budget")
}

func TestCalculateCRB_EmptyHistorical(t *testing.T) {
	result := CalculateCRB([]float64{}, 0.05, 0.10, 0.15, 50000.0)

	if result.RecommendedSpendLimit != 0 {
		t.Errorf("CRB with empty historical spend: expected 0, got %.2f", result.RecommendedSpendLimit)
	}
}

func TestCalculateUCRB(t *testing.T) {
	totalSpend := 10000.0
	growthFactor := 0.05
	costControlFactor := 0.10
	variabilityFactor := 0.15
	unifiedAvailableBudget := 50000.0

	result := CalculateUCRB(totalSpend, growthFactor, costControlFactor, variabilityFactor, unifiedAvailableBudget)

	// Expected: min(10000 * 1.05 * 0.90 * 1.15, 50000) = min(10867.50, 50000) = 10867.50
	expected := 10867.50
	assertAlmostEqual(t, expected, result.RecommendedSpendLimit, 0.01, "UCRB recommended limit")
}

func TestCalculateUCRB_CappedByBudget(t *testing.T) {
	totalSpend := 50000.0
	growthFactor := 0.05
	costControlFactor := 0.0
	variabilityFactor := 0.0
	unifiedAvailableBudget := 20000.0

	result := CalculateUCRB(totalSpend, growthFactor, costControlFactor, variabilityFactor, unifiedAvailableBudget)

	// Expected: min(50000 * 1.05, 20000) = min(52500, 20000) = 20000
	expected := 20000.0
	assertAlmostEqual(t, expected, result.RecommendedSpendLimit, 0.01, "UCRB capped by budget")
}

func TestCheckBudgetEnforcement_Allow(t *testing.T) {
	result := CheckBudgetEnforcement(5000.0, 10000.0, 0.8)

	if result.Action != EnforceAllow {
		t.Errorf("Expected allow, got %s", result.Action)
	}

	if result.CurrentSpend != 5000.0 {
		t.Errorf("Expected current spend 5000, got %.2f", result.CurrentSpend)
	}

	if result.BudgetLimit != 10000.0 {
		t.Errorf("Expected budget limit 10000, got %.2f", result.BudgetLimit)
	}

	if result.Message == "" {
		t.Error("Message should not be empty")
	}
}

func TestCheckBudgetEnforcement_Warn(t *testing.T) {
	// threshold = 0.8, budget = 10000, breachPoint = 8000
	// spend = 8500 >= 8000 but < 10000
	result := CheckBudgetEnforcement(8500.0, 10000.0, 0.8)

	if result.Action != EnforceWarn {
		t.Errorf("Expected warn, got %s", result.Action)
	}
}

func TestCheckBudgetEnforcement_Block(t *testing.T) {
	result := CheckBudgetEnforcement(10000.0, 10000.0, 0.8)

	if result.Action != EnforceBlock {
		t.Errorf("Expected block, got %s", result.Action)
	}
}

func TestCheckBudgetEnforcement_Exceeds(t *testing.T) {
	result := CheckBudgetEnforcement(15000.0, 10000.0, 0.8)

	if result.Action != EnforceBlock {
		t.Errorf("Expected block for overspend, got %s", result.Action)
	}
}
