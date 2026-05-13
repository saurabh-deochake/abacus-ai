package repo

import (
	"github.com/saurabh-deochake/abacus-ai/go/pkg/storage"
	"gorm.io/gorm"
)

// RoutingDecisionRepo handles persistence of routing decisions.
type RoutingDecisionRepo struct {
	db *gorm.DB
}

// NewRoutingDecisionRepo creates a new RoutingDecisionRepo.
func NewRoutingDecisionRepo(db *gorm.DB) *RoutingDecisionRepo {
	return &RoutingDecisionRepo{db: db}
}

// Create inserts a new routing decision record.
func (r *RoutingDecisionRepo) Create(decision *storage.RoutingDecisionRecord) error {
	return r.db.Create(decision).Error
}

// ListByTeam retrieves routing decisions for a team, ordered by most recent.
func (r *RoutingDecisionRepo) ListByTeam(teamID string, limit int) ([]storage.RoutingDecisionRecord, error) {
	var decisions []storage.RoutingDecisionRecord
	query := r.db.Where("team_id = ?", teamID).Order("occurred_at DESC")
	if limit > 0 {
		query = query.Limit(limit)
	}
	if err := query.Find(&decisions).Error; err != nil {
		return nil, err
	}
	return decisions, nil
}
