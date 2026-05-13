package budget

import (
	"fmt"
	"math"
)

// CRBResult holds the output of a Recommended Budget calculation.
type CRBResult struct {
	RecommendedSpendLimit float64 `json:"recommended_spend_limit"`
	AvailableBudget       float64 `json:"available_budget"`
	Formula               string  `json:"formula"`
	Factors               struct {
		Growth       float64 `json:"growth"`
		CostControl  float64 `json:"cost_control"`
		Variability  float64 `json:"variability"`
	} `json:"factors"`
}

// UCRBResult holds the output of a Unified Recommended Budget calculation.
type UCRBResult struct {
	RecommendedSpendLimit float64 `json:"recommended_spend_limit"`
	AvailableBudget       float64 `json:"available_budget"`
	Formula               string  `json:"formula"`
	Factors               struct {
		Growth       float64 `json:"growth"`
		CostControl  float64 `json:"cost_control"`
		Variability  float64 `json:"variability"`
	} `json:"factors"`
}

// BudgetEnforcementAction represents the action taken by the enforcement check.
type BudgetEnforcementAction string

const (
	EnforceAllow BudgetEnforcementAction = "allow"
	EnforceWarn  BudgetEnforcementAction = "warn"
	EnforceBlock BudgetEnforcementAction = "block"
)

// EnforcementCheckResult holds the result of a budget enforcement check.
type EnforcementCheckResult struct {
	Action        BudgetEnforcementAction `json:"action"`
	CurrentSpend  float64                 `json:"current_spend"`
	BudgetLimit   float64                 `json:"budget_limit"`
	Threshold     float64                 `json:"threshold"`
	Message       string                  `json:"message"`
}

// CalculateCRB computes the Controlled Recommended Budget (CRB).
//
// CRB = min(sum(historicalSpend) * (1+G) * (1-C) * (1+V), availableBudget)
//
// Where:
//   - G = growth factor (e.g., 0.05 for 5% growth)
//   - C = cost control factor (e.g., 0.10 for 10% reduction)
//   - V = variability factor (e.g., 0.15 for 15% variability buffer)
//   - availableBudget = the maximum spend allowed for the period
func CalculateCRB(historicalSpend []float64, growthFactor, costControlFactor, variabilityFactor, availableBudget float64) CRBResult {
	// Sum historical spend
	var sumSpend float64
	for _, s := range historicalSpend {
		sumSpend += s
	}

	// Apply factors
	growthMultiplier := 1.0 + growthFactor
	costControlMultiplier := 1.0 - costControlFactor
	variabilityMultiplier := 1.0 + variabilityFactor

	recommendedLimit := sumSpend * growthMultiplier * costControlMultiplier * variabilityMultiplier

	// Cap at available budget
	if recommendedLimit > availableBudget {
		recommendedLimit = availableBudget
	}

	// Round to 2 decimal places
	recommendedLimit = math.Round(recommendedLimit*100) / 100

	formula := fmt.Sprintf(
		"CRB = min(SUM(%v) * (1+%.4f) * (1-%.4f) * (1+%.4f), %.2f) = %.2f",
		historicalSpend,
		growthFactor,
		costControlFactor,
		variabilityFactor,
		availableBudget,
		recommendedLimit,
	)

	return CRBResult{
		RecommendedSpendLimit: recommendedLimit,
		AvailableBudget:       availableBudget,
		Formula:               formula,
		Factors: struct {
			Growth      float64 `json:"growth"`
			CostControl float64 `json:"cost_control"`
			Variability float64 `json:"variability"`
		}{
			Growth:      growthMultiplier,
			CostControl: costControlMultiplier,
			Variability: variabilityMultiplier,
		},
	}
}

// CalculateUCRB computes the Unified Controlled Recommended Budget (UCRB).
//
// UCRB = min(sum(cloudSpend + llmSpend) * (1+G) * (1-C) * (1+V), unifiedAvailableBudget)
//
// This is the same formula as CRB but for unified budget across all providers.
func CalculateUCRB(totalSpend float64, growthFactor, costControlFactor, variabilityFactor, unifiedAvailableBudget float64) UCRBResult {
	growthMultiplier := 1.0 + growthFactor
	costControlMultiplier := 1.0 - costControlFactor
	variabilityMultiplier := 1.0 + variabilityFactor

	recommendedLimit := totalSpend * growthMultiplier * costControlMultiplier * variabilityMultiplier

	if recommendedLimit > unifiedAvailableBudget {
		recommendedLimit = unifiedAvailableBudget
	}

	recommendedLimit = math.Round(recommendedLimit*100) / 100

	formula := fmt.Sprintf(
		"UCRB = min(%.2f * (1+%.4f) * (1-%.4f) * (1+%.4f), %.2f) = %.2f",
		totalSpend,
		growthFactor,
		costControlFactor,
		variabilityFactor,
		unifiedAvailableBudget,
		recommendedLimit,
	)

	return UCRBResult{
		RecommendedSpendLimit: recommendedLimit,
		AvailableBudget:       unifiedAvailableBudget,
		Formula:               formula,
		Factors: struct {
			Growth      float64 `json:"growth"`
			CostControl float64 `json:"cost_control"`
			Variability float64 `json:"variability"`
		}{
			Growth:      growthMultiplier,
			CostControl: costControlMultiplier,
			Variability: variabilityMultiplier,
		},
	}
}

// CheckBudgetEnforcement evaluates whether a spend event should be allowed,
// warned, or blocked based on current spend vs budget threshold.
//
// Rules:
//   - allow: currentSpend < threshold * budget
//   - warn:  threshold * budget <= currentSpend < budget
//   - block: currentSpend >= budget
func CheckBudgetEnforcement(currentSpend, budget float64, threshold float64) EnforcementCheckResult {
	breachPoint := threshold * budget

	if currentSpend >= budget {
		return EnforcementCheckResult{
			Action:      EnforceBlock,
			CurrentSpend: currentSpend,
			BudgetLimit:  budget,
			Threshold:    threshold,
			Message:      fmt.Sprintf("Budget exhausted: spend %.2f >= limit %.2f. Request blocked.", currentSpend, budget),
		}
	}

	if currentSpend >= breachPoint {
		return EnforcementCheckResult{
			Action:      EnforceWarn,
			CurrentSpend: currentSpend,
			BudgetLimit:  budget,
			Threshold:    threshold,
			Message:      fmt.Sprintf("Approaching budget: spend %.2f >= %.0f%% of limit %.2f. Warning issued.", currentSpend, threshold*100, budget),
		}
	}

	return EnforcementCheckResult{
		Action:      EnforceAllow,
		CurrentSpend: currentSpend,
		BudgetLimit:  budget,
		Threshold:    threshold,
		Message:      fmt.Sprintf("Within budget: spend %.2f < %.0f%% of limit %.2f. Request allowed.", currentSpend, threshold*100, budget),
	}
}
