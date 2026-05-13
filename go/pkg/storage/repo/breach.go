package repo

import (
	"github.com/saurabh-deochake/abacus-ai/go/pkg/storage"
	"gorm.io/gorm"
)

// BreachRepo handles persistence of budget breach records.
type BreachRepo struct {
	db *gorm.DB
}

// NewBreachRepo creates a new BreachRepo.
func NewBreachRepo(db *gorm.DB) *BreachRepo {
	return &BreachRepo{db: db}
}

// Create inserts a new breach record.
func (r *BreachRepo) Create(breach *storage.BreachRecord) error {
	return r.db.Create(breach).Error
}

// ListByBudget retrieves breach records for a specific budget.
func (r *BreachRepo) ListByBudget(budgetID string) ([]storage.BreachRecord, error) {
	var breaches []storage.BreachRecord
	if err := r.db.Where("budget_id = ?", budgetID).Order("occurred_at DESC").Find(&breaches).Error; err != nil {
		return nil, err
	}
	return breaches, nil
}
