package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/nats-io/nats.go"
	"github.com/saurabh-deochake/abacus-ai/go/internal/api/handlers"
	"github.com/saurabh-deochake/abacus-ai/go/internal/bandit"
	"github.com/saurabh-deochake/abacus-ai/go/pkg/api"
	"github.com/saurabh-deochake/abacus-ai/go/pkg/engine/routing"
	"github.com/saurabh-deochake/abacus-ai/go/pkg/storage"
	"github.com/saurabh-deochake/abacus-ai/go/pkg/storage/repo"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}

	logLevel := os.Getenv("LOG_LEVEL")
	if logLevel == "debug" {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	// Connect to PostgreSQL
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres:postgres@localhost:5432/abacus?sslmode=disable"
	}

	db, err := gorm.Open(postgres.Open(dbURL), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Auto migrate models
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
		log.Fatalf("Failed to migrate database: %v", err)
	}

	// Connect to NATS (optional, fail gracefully)
	natsURL := os.Getenv("NATS_URL")
	if natsURL == "" {
		natsURL = nats.DefaultURL
	}
	nc, err := nats.Connect(natsURL)
	if err != nil {
		log.Printf("Warning: could not connect to NATS: %v", err)
		nc = nil
	}

	// Initialize repos
	spendRepo := repo.NewSpendRepo(db)
	budgetRepo := repo.NewBudgetRepo(db)
	routingRepo := repo.NewRoutingRepo(db)
	routingDecisionRepo := repo.NewRoutingDecisionRepo(db)
	anomalyRepo := repo.NewAnomalyRepo(db)
	cacheRepo := repo.NewCacheEntryRecordRepo(db)

	// Initialize bandit
	banditEngine := bandit.NewEpsilonGreedy(0.1)

	// Initialize routing engine
	routingEngine := routing.NewEngine(routingRepo, banditEngine)

	// Initialize semantic cache (default 1 hour TTL)
	cacheTTL, _ := time.ParseDuration(os.Getenv("CACHE_TTL"))
	if cacheTTL == 0 {
		cacheTTL = 1 * time.Hour
	}
	cache := handlers.NewSemanticCache(cacheTTL, cacheRepo)

	// Initialize services
	app := handlers.App{
		NATS: nc,
		Cache: cache,
		Spend: &handlers.SpendService{
			SpendRepo:  spendRepo,
			BudgetRepo: budgetRepo,
		},
		Budget: &handlers.BudgetService{
			BudgetRepo: budgetRepo,
			SpendRepo:  spendRepo,
		},
		Routing: &handlers.RoutingService{
			RoutingRepo:         routingRepo,
			RoutingDecisionRepo: routingDecisionRepo,
			Engine:              routingEngine,
			Bandit:              banditEngine,
		},
		Anomaly: &handlers.AnomalyService{
			AnomalyRepo: anomalyRepo,
			SpendRepo:   spendRepo,
		},
		Forecast: &handlers.ForecastService{
			SpendRepo: spendRepo,
		},
		CacheSvc: &handlers.CacheService{
			Cache: cache,
		},
	}

	// Initialize Gin router
	r := gin.Default()

	// Register all API routes with services
	api.SetupRoutes(r, app)

	// Health check endpoint
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	addr := fmt.Sprintf(":%s", port)
	log.Printf("Starting Abacus AI server on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
