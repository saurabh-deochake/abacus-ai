package dc

import (
	"context"
	"fmt"
	"time"

	"github.com/saurabh-deochake/abacus-ai/go/pkg/storage"
)

// Provider implements the ingestion.Provider interface for on-prem data center.
type Provider struct {
	teamID string
}

// NewProvider creates a new data center billing provider.
func NewProvider(teamID string) *Provider {
	return &Provider{teamID: teamID}
}

// Name returns the provider identifier.
func (p *Provider) Name() string {
	return "datacenter"
}

// FetchSpendEvents returns mock data center spend events since the given timestamp.
// In production, this would query internal infrastructure billing systems.
func (p *Provider) FetchSpendEvents(ctx context.Context, since time.Time) ([]storage.SpendEvent, error) {
	events := []storage.SpendEvent{
		{
			ID:          "dc-gpu-001",
			Provider:    "datacenter",
			Service:     "gpu-cluster",
			TeamID:      p.teamID,
			Model:       "self-hosted-llama-2",
			ComputeTime: 200.0,
			CostUSD:     500.00,
			Region:      "dc-east",
			OccurredAt:  since.Add(24 * time.Hour),
		},
		{
			ID:          "dc-gpu-002",
			Provider:    "datacenter",
			Service:     "gpu-cluster",
			TeamID:      p.teamID,
			Model:       "self-hosted-llama-2",
			ComputeTime: 180.0,
			CostUSD:     450.00,
			Region:      "dc-west",
			OccurredAt:  since.Add(48 * time.Hour),
		},
	}

	return events, nil
}

// FetchBudgets returns mock data center budgets.
func (p *Provider) FetchBudgets(ctx context.Context) ([]storage.Budget, error) {
	return nil, fmt.Errorf("not implemented: data center budget fetching requires internal billing system")
}
