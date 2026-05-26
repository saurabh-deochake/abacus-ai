package handlers

import (
	"github.com/nats-io/nats.go"
)

// App holds all dependencies for the server.
type App struct {
	NATS      *nats.Conn
	Cache     *SemanticCache
	Spend     *SpendService
	Budget    *BudgetService
	Routing   *RoutingService
	Anomaly   *AnomalyService
	Forecast  *ForecastService
	CacheSvc  *CacheService
}
