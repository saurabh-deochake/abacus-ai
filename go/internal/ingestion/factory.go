package ingestion

import (
	"fmt"

	"github.com/saurabh-deochake/abacus-ai/go/internal/ingestion/aws"
	"github.com/saurabh-deochake/abacus-ai/go/internal/ingestion/dc"
	"github.com/saurabh-deochake/abacus-ai/go/internal/ingestion/gcp"
	"github.com/saurabh-deochake/abacus-ai/go/pkg/ingestion"
)

// ProviderName maps provider identifiers to their constructor functions.
type ProviderName string

const (
	ProviderAWS      ProviderName = "aws"
	ProviderGCP      ProviderName = "gcp"
	ProviderDatacenter ProviderName = "datacenter"
)

// Factory creates provider instances by name.
type Factory struct{}

// NewFactory creates a new provider factory.
func NewFactory() *Factory {
	return &Factory{}
}

// Create returns a provider instance for the given name and team ID.
func (f *Factory) Create(name ProviderName, teamID string) (ingestion.Provider, error) {
	switch name {
	case ProviderAWS:
		return aws.NewProvider(teamID), nil
	case ProviderGCP:
		return gcp.NewProvider(teamID), nil
	case ProviderDatacenter:
		return dc.NewProvider(teamID), nil
	default:
		return nil, fmt.Errorf("unknown provider: %s", name)
	}
}

// Available returns the list of available provider names.
func (f *Factory) Available() []ProviderName {
	return []ProviderName{
		ProviderAWS,
		ProviderGCP,
		ProviderDatacenter,
	}
}
