package gcp

import (
	"context"
	"fmt"
	"time"

	"github.com/saurabh-deochake/abacus-ai/go/pkg/storage"
)

// Provider implements the ingestion.Provider interface for GCP.
type Provider struct {
	teamID string
}

// NewProvider creates a new GCP billing provider.
func NewProvider(teamID string) *Provider {
	return &Provider{teamID: teamID}
}

// Name returns the provider identifier.
func (p *Provider) Name() string {
	return "gcp"
}

// FetchSpendEvents returns mock GCP spend events since the given timestamp.
// In production, this would call GCP Billing API.
func (p *Provider) FetchSpendEvents(ctx context.Context, since time.Time) ([]storage.SpendEvent, error) {
	now := time.Now()
	events := []storage.SpendEvent{
		{
			ID:          "gcp-gce-001",
			Provider:    "gcp",
			Service:     "gce",
			TeamID:      p.teamID,
			ComputeTime: 95.0,
			CostUSD:     280.00,
			Region:      "us-central1",
			OccurredAt:  since.Add(24 * time.Hour),
		},
		{
			ID:          "gcp-bigquery-001",
			Provider:    "gcp",
			Service:     "bigquery",
			TeamID:      p.teamID,
			Tokens:      2000000,
			ComputeTime: 8.0,
			CostUSD:     125.50,
			Region:      "us-central1",
			OccurredAt:  since.Add(48 * time.Hour),
		},
		{
			ID:          "gcp-vertexai-001",
			Provider:    "gcp",
			Service:     "vertexai",
			TeamID:      p.teamID,
			Model:       "gemini-pro",
			Tokens:      1000000,
			ComputeTime: 5.0,
			CostUSD:     150.00,
			Region:      "us-central1",
			OccurredAt:  now,
		},
	}

	return events, nil
}

// FetchBudgets returns mock GCP budgets.
func (p *Provider) FetchBudgets(ctx context.Context) ([]storage.Budget, error) {
	return nil, fmt.Errorf("not implemented: GCP budget fetching requires billing API configuration")
}
