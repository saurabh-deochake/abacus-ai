package repo

import (
	"github.com/saurabh-deochake/abacus-ai/go/pkg/storage"
	"gorm.io/gorm"
)

// ForecastRepo handles persistence of forecast points.
type ForecastRepo struct {
	db *gorm.DB
}

// NewForecastRepo creates a new ForecastRepo.
func NewForecastRepo(db *gorm.DB) *ForecastRepo {
	return &ForecastRepo{db: db}
}

// Create inserts a new forecast point.
func (r *ForecastRepo) Create(fp *storage.ForecastPoint) error {
	return r.db.Create(fp).Error
}

// CreateBatch inserts multiple forecast points in a single transaction.
func (r *ForecastRepo) CreateBatch(points []storage.ForecastPoint) error {
	return r.db.Create(&points).Error
}

// ListByTeam returns forecast points for a team, ordered by date.
func (r *ForecastRepo) ListByTeam(teamID string) ([]storage.ForecastPoint, error) {
	var points []storage.ForecastPoint
	err := r.db.Where("team_id = ?", teamID).Order("date ASC").Find(&points).Error
	return points, err
}

// GetByID returns a single forecast point by ID.
func (r *ForecastRepo) GetByID(id string) (*storage.ForecastPoint, error) {
	var fp storage.ForecastPoint
	err := r.db.Where("id = ?", id).First(&fp).Error
	if err != nil {
		return nil, err
	}
	return &fp, nil
}

// DeleteByTeam removes all forecast points for a team.
func (r *ForecastRepo) DeleteByTeam(teamID string) error {
	return r.db.Where("team_id = ?", teamID).Delete(&storage.ForecastPoint{}).Error
}
