package repo

import (
	"github.com/saurabh-deochake/abacus-ai/go/pkg/storage"
	"gorm.io/gorm"
)

// CacheEntryRecordRepo handles persistence of cache entries.
type CacheEntryRecordRepo struct {
	db *gorm.DB
}

// NewCacheEntryRecordRepo creates a new CacheEntryRecordRepo.
func NewCacheEntryRecordRepo(db *gorm.DB) *CacheEntryRecordRepo {
	return &CacheEntryRecordRepo{db: db}
}

// Create inserts a new cache entry record.
func (r *CacheEntryRecordRepo) Create(record *storage.CacheEntryRecord) error {
	return r.db.Create(record).Error
}

// GetByKey retrieves a cache entry by its key.
func (r *CacheEntryRecordRepo) GetByKey(key string) (*storage.CacheEntryRecord, error) {
	var record storage.CacheEntryRecord
	if err := r.db.Where("key = ?", key).First(&record).Error; err != nil {
		return nil, err
	}
	return &record, nil
}

// Update increments hit count and updates expired_at.
func (r *CacheEntryRecordRepo) Update(record *storage.CacheEntryRecord) error {
	return r.db.Save(record).Error
}

// Delete removes a cache entry by key.
func (r *CacheEntryRecordRepo) Delete(key string) error {
	return r.db.Where("key = ?", key).Delete(&storage.CacheEntryRecord{}).Error
}

// ListActive retrieves non-expired cache entries.
func (r *CacheEntryRecordRepo) ListActive() ([]storage.CacheEntryRecord, error) {
	var records []storage.CacheEntryRecord
	if err := r.db.Where("expired_at > ?", r.db.NowFunc()).Find(&records).Error; err != nil {
		return nil, err
	}
	return records, nil
}
