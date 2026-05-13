package repo

import (
	"github.com/saurabh-deochake/abacus-ai/go/pkg/storage"
	"gorm.io/gorm"
)

// AnomalyRepo handles persistence of anomalies.
type AnomalyRepo struct {
	db *gorm.DB
}

// NewAnomalyRepo creates a new AnomalyRepo.
func NewAnomalyRepo(db *gorm.DB) *AnomalyRepo {
	return &AnomalyRepo{db: db}
}

// List retrieves anomalies with optional filters.
func (r *AnomalyRepo) List(teamID string, dismissed *bool) ([]storage.Anomaly, error) {
	var anomalies []storage.Anomaly
	query := r.db.Model(&storage.Anomaly{})
	if teamID != "" {
		query = query.Where("team_id = ?", teamID)
	}
	if dismissed != nil {
		query = query.Where("dismissed = ?", *dismissed)
	}
	if err := query.Order("created_at DESC").Find(&anomalies).Error; err != nil {
		return nil, err
	}
	return anomalies, nil
}

// Create inserts a new anomaly.
func (r *AnomalyRepo) Create(anomaly *storage.Anomaly) error {
	return r.db.Create(anomaly).Error
}

// Dismiss marks an anomaly as dismissed.
func (r *AnomalyRepo) Dismiss(id string, dismissedBy string) error {
	now := storage.Anomaly{}
	return r.db.Model(&now).Where("id = ?", id).Updates(map[string]interface{}{
		"dismissed":     true,
		"dismissed_at":  now.UpdatedAt,
		"dismissed_by":  dismissedBy,
	}).Error
}
