package ingestion

import (
	"context"
	"time"

	"github.com/saurabh-deochake/abacus-ai/go/pkg/storage"
)

// Provider defines the contract for cloud/AI spend data ingestion.
// Implementations fetch spend events and budget data from external
// providers (AWS, GCP, Azure, on-prem) and return them in a unified format.
type Provider interface {
	// Name returns the provider's human-readable identifier.
	Name() string

	// FetchSpendEvents returns spend events since the given timestamp.
	// Implementations should use ctx for cancellation and timeout control.
	FetchSpendEvents(ctx context.Context, since time.Time) ([]storage.SpendEvent, error)

	// FetchBudgets returns all configured budgets.
	// Implementations should use ctx for cancellation and timeout control.
	FetchBudgets(ctx context.Context) ([]storage.Budget, error)
}
