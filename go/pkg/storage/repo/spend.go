package repo

import (
	"github.com/saurabh-deochake/abacus-ai/go/pkg/storage"
	"gorm.io/gorm"
)

// SpendRepo handles persistence of spend events.
type SpendRepo struct {
	db *gorm.DB
}

// NewSpendRepo creates a new SpendRepo.
func NewSpendRepo(db *gorm.DB) *SpendRepo {
	return &SpendRepo{db: db}
}

// Create inserts a new spend event.
func (r *SpendRepo) Create(event *storage.SpendEvent) error {
	return r.db.Create(event).Error
}

// List retrieves spend events with optional filters and pagination.
func (r *SpendRepo) List(teamID, provider string, page, pageSize int) ([]storage.SpendEvent, int64, error) {
	var events []storage.SpendEvent
	var total int64

	query := r.db.Model(&storage.SpendEvent{})
	if teamID != "" {
		query = query.Where("team_id = ?", teamID)
	}
	if provider != "" {
		query = query.Where("provider = ?", provider)
	}

	query.Count(&total)

	offset := (page - 1) * pageSize
	if err := query.Order("occurred_at DESC").Offset(offset).Limit(pageSize).Find(&events).Error; err != nil {
		return nil, 0, err
	}

	return events, total, nil
}

// SumByProvider returns total spend grouped by provider for a given period.
func (r *SpendRepo) SumByProvider(teamID string) (map[string]float64, error) {
	type result struct {
		Provider string
		Total    float64
	}

	var results []result
	query := r.db.Model(&storage.SpendEvent{}).Select("provider, SUM(cost_usd) as total").Group("provider")
	if teamID != "" {
		query = query.Where("team_id = ?", teamID)
	}

	if err := query.Scan(&results).Error; err != nil {
		return nil, err
	}

	summary := make(map[string]float64)
	for _, r := range results {
		summary[r.Provider] = r.Total
	}
	return summary, nil
}

// SumByTeam returns total spend grouped by team.
func (r *SpendRepo) SumByTeam() (map[string]float64, error) {
	type result struct {
		TeamID string
		Total  float64
	}

	var results []result
	if err := r.db.Model(&storage.SpendEvent{}).Select("team_id, SUM(cost_usd) as total").Group("team_id").Scan(&results).Error; err != nil {
		return nil, err
	}

	summary := make(map[string]float64)
	for _, r := range results {
		summary[r.TeamID] = r.Total
	}
	return summary, nil
}

// TotalSpend returns the total spend across all events.
func (r *SpendRepo) TotalSpend() (float64, error) {
	var result struct {
		Total float64
	}
	if err := r.db.Model(&storage.SpendEvent{}).Select("SUM(cost_usd) as total").Scan(&result).Error; err != nil {
		return 0, err
	}
	return result.Total, nil
}

// SumByTeamForTeam returns total spend for a specific team.
func (r *SpendRepo) SumByTeamForTeam(teamID string) (float64, error) {
	var result struct {
		Total float64
	}
	if err := r.db.Model(&storage.SpendEvent{}).Where("team_id = ?", teamID).Select("SUM(cost_usd) as total").Scan(&result).Error; err != nil {
		return 0, err
	}
	return result.Total, nil
}
