package aws

import (
	"context"
	"fmt"
	"time"

	"github.com/saurabh-deochake/abacus-ai/go/pkg/storage"
)

// Provider implements the ingestion.Provider interface for AWS.
type Provider struct {
	teamID string
}

// NewProvider creates a new AWS billing provider.
func NewProvider(teamID string) *Provider {
	return &Provider{teamID: teamID}
}

// Name returns the provider identifier.
func (p *Provider) Name() string {
	return "aws"
}

// FetchSpendEvents returns mock AWS spend events since the given timestamp.
// In production, this would call AWS Cost Explorer API.
func (p *Provider) FetchSpendEvents(ctx context.Context, since time.Time) ([]storage.SpendEvent, error) {
	// Deterministic mock data for testing
	now := time.Now()
	events := []storage.SpendEvent{
		{
			ID:          "aws-ec2-001",
			Provider:    "aws",
			Service:     "ec2",
			TeamID:      p.teamID,
			ComputeTime: 120.5,
			CostUSD:     350.00,
			Region:      "us-east-1",
			OccurredAt:  since.Add(24 * time.Hour),
		},
		{
			ID:          "aws-s3-001",
			Provider:    "aws",
			Service:     "s3",
			TeamID:      p.teamID,
			ComputeTime: 0,
			CostUSD:     45.50,
			Region:      "us-east-1",
			OccurredAt:  since.Add(48 * time.Hour),
		},
		{
			ID:          "aws-lambda-001",
			Provider:    "aws",
			Service:     "lambda",
			TeamID:      p.teamID,
			ComputeTime: 15.0,
			CostUSD:     12.75,
			Region:      "us-west-2",
			OccurredAt:  since.Add(72 * time.Hour),
		},
		{
			ID:          "aws-bedrock-001",
			Provider:    "aws",
			Service:     "bedrock",
			TeamID:      p.teamID,
			Model:       "anthropic.claude-v2",
			Tokens:      500000,
			ComputeTime: 2.5,
			CostUSD:     85.00,
			Region:      "us-west-2",
			OccurredAt:  now,
		},
	}

	return events, nil
}

// FetchBudgets returns mock AWS budgets.
func (p *Provider) FetchBudgets(ctx context.Context) ([]storage.Budget, error) {
	// In production, this would fetch from AWS Budgets API
	return nil, fmt.Errorf("not implemented: AWS budget fetching requires AWS SDK configuration")
}
