-- Breach records table
CREATE TABLE IF NOT EXISTS breaches (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    budget_id UUID NOT NULL REFERENCES budgets(id) ON DELETE CASCADE,
    threshold NUMERIC(5, 4) NOT NULL,
    spend_at_breach NUMERIC(12, 4) NOT NULL,
    action_taken VARCHAR(20) NOT NULL CHECK (action_taken IN ('allow', 'warn', 'block')),
    occurred_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_breaches_budget ON breaches(budget_id);
CREATE INDEX idx_breaches_occurred_at ON breaches(occurred_at);

-- Routing decisions log table
CREATE TABLE IF NOT EXISTS routing_decisions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    team_id VARCHAR(50) NOT NULL,
    request_id VARCHAR(100) NOT NULL,
    prompt_complexity VARCHAR(20) NOT NULL CHECK (prompt_complexity IN ('simple', 'moderate', 'complex')),
    selected_model VARCHAR(100) NOT NULL,
    cost_estimate NUMERIC(10, 4) NOT NULL DEFAULT 0,
    latency_estimate_ms BIGINT NOT NULL DEFAULT 0,
    reason TEXT,
    bandit_reward NUMERIC(10, 6) NOT NULL DEFAULT 0,
    occurred_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_routing_decisions_team ON routing_decisions(team_id);
CREATE INDEX idx_routing_decisions_occurred_at ON routing_decisions(occurred_at);
CREATE INDEX idx_routing_decisions_model ON routing_decisions(selected_model);

-- Cache entries table (for persistence across restarts)
CREATE TABLE IF NOT EXISTS cache_entries (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    key VARCHAR(64) NOT NULL UNIQUE,
    prompt_hash VARCHAR(64) NOT NULL,
    embedding_hash VARCHAR(64) NOT NULL,
    response TEXT NOT NULL,
    model VARCHAR(100) NOT NULL,
    cost_usd NUMERIC(10, 4) NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    ttl_seconds INTEGER NOT NULL DEFAULT 86400,
    hit_count INTEGER NOT NULL DEFAULT 0,
    expired_at TIMESTAMP NOT NULL
);

CREATE INDEX idx_cache_entries_expired ON cache_entries(expired_at);
CREATE INDEX idx_cache_entries_key ON cache_entries(key);

-- Forecast points table (for persistence)
CREATE TABLE IF NOT EXISTS forecast_points (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    team_id VARCHAR(50) NOT NULL,
    date TIMESTAMP NOT NULL,
    predicted NUMERIC(12, 4) NOT NULL,
    upper_bound NUMERIC(12, 4) NOT NULL,
    lower_bound NUMERIC(12, 4) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_forecast_points_team ON forecast_points(team_id);
CREATE INDEX idx_forecast_points_date ON forecast_points(date);
