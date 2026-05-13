package repo

import (
	"github.com/saurabh-deochake/abacus-ai/go/pkg/storage"
	"gorm.io/gorm"
)

// BudgetRepo handles persistence of budgets.
type BudgetRepo struct {
	db *gorm.DB
}

// NewBudgetRepo creates a new BudgetRepo.
func NewBudgetRepo(db *gorm.DB) *BudgetRepo {
	return &BudgetRepo{db: db}
}

// List retrieves all budgets.
func (r *BudgetRepo) List() ([]storage.Budget, error) {
	var budgets []storage.Budget
	if err := r.db.Find(&budgets).Error; err != nil {
		return nil, err
	}
	return budgets, nil
}

// GetByID retrieves a budget by ID.
func (r *BudgetRepo) GetByID(id string) (*storage.Budget, error) {
	var budget storage.Budget
	if err := r.db.First(&budget, "id = ?", id).Error; err != nil {
		return nil, err
	}
	return &budget, nil
}

// Create inserts a new budget.
func (r *BudgetRepo) Create(budget *storage.Budget) error {
	return r.db.Create(budget).Error
}

// Update updates an existing budget.
func (r *BudgetRepo) Update(budget *storage.Budget) error {
	return r.db.Save(budget).Error
}

// Delete removes a budget by ID.
func (r *BudgetRepo) Delete(id string) error {
	return r.db.Delete(&storage.Budget{}, "id = ?", id).Error
}
