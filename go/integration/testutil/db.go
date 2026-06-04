package testutil

import (
	"testing"

	"github.com/saurabh-deochake/abacus-ai/go/pkg/storage"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// NewTestDB creates an in-memory SQLite database, auto-migrates all models,
// and returns a cleanup function that closes the DB.
func NewTestDB(t *testing.T) (*gorm.DB, func()) {
	t.Helper()

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to connect test database: %v", err)
	}

	err = db.AutoMigrate(
		&storage.SpendEvent{},
		&storage.Budget{},
		&storage.RoutingConfig{},
		&storage.Anomaly{},
		&storage.ForecastPoint{},
		&storage.BreachRecord{},
		&storage.RoutingDecisionRecord{},
		&storage.CacheEntryRecord{},
	)
	if err != nil {
		t.Fatalf("failed to migrate test database: %v", err)
	}

	cleanup := func() {
		sqlDB, err := db.DB()
		if err == nil {
			sqlDB.Close()
		}
	}

	return db, cleanup
}

// NewTestDBNoCleanup creates an in-memory SQLite DB without auto-cleanup.
// Useful when the caller needs to keep the DB alive across multiple tests.
func NewTestDBNoCleanup(t *testing.T) (*gorm.DB, func()) {
	t.Helper()

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to connect test database: %v", err)
	}

	err = db.AutoMigrate(
		&storage.SpendEvent{},
		&storage.Budget{},
		&storage.RoutingConfig{},
		&storage.Anomaly{},
		&storage.ForecastPoint{},
		&storage.BreachRecord{},
		&storage.RoutingDecisionRecord{},
		&storage.CacheEntryRecord{},
	)
	if err != nil {
		t.Fatalf("failed to migrate test database: %v", err)
	}

	cleanup := func() {
		sqlDB, err := db.DB()
		if err == nil {
			sqlDB.Close()
		}
	}

	return db, cleanup
}
