package repo

import (
	"github.com/saurabh-deochake/abacus-ai/go/pkg/storage"
	"gorm.io/gorm"
)

// RoutingRepo handles persistence of routing configs and decisions.
type RoutingRepo struct {
	db *gorm.DB
}

// NewRoutingRepo creates a new RoutingRepo.
func NewRoutingRepo(db *gorm.DB) *RoutingRepo {
	return &RoutingRepo{db: db}
}

// GetEnabledConfigs retrieves enabled routing configs for a team.
func (r *RoutingRepo) GetEnabledConfigs(teamID string) ([]storage.RoutingConfig, error) {
	var configs []storage.RoutingConfig
	if err := r.db.Where("team_id = ? AND enabled = ?", teamID, true).Find(&configs).Error; err != nil {
		return nil, err
	}
	return configs, nil
}

// GetAllConfigs retrieves all routing configs.
func (r *RoutingRepo) GetAllConfigs() ([]storage.RoutingConfig, error) {
	var configs []storage.RoutingConfig
	if err := r.db.Find(&configs).Error; err != nil {
		return nil, err
	}
	return configs, nil
}

// Update updates a routing config.
func (r *RoutingRepo) Update(config *storage.RoutingConfig) error {
	return r.db.Save(config).Error
}
