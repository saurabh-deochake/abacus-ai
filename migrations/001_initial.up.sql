-- Base schema for Abacus AI

CREATE TABLE spend_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    provider VARCHAR(50) NOT NULL,
    service VARCHAR(100) NOT NULL,
    team_id VARCHAR(50) NOT NULL,
    model VARCHAR(100),
    tokens BIGINT DEFAULT 0,
    compute_time NUMERIC(10, 2) DEFAULT 0,
    cost_usd NUMERIC(12, 4) NOT NULL,
    region VARCHAR(50),
    occurred_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE budgets (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(200) NOT NULL,
    team_id VARCHAR(50) NOT NULL,
    amount_usd NUMERIC(12, 2) NOT NULL,
    period VARCHAR(20) NOT NULL,
    start_date TIMESTAMP NOT NULL,
    end_date TIMESTAMP NOT NULL,
    growth_factor NUMERIC(5, 4) DEFAULT 0,
    cost_control_factor NUMERIC(5, 4) DEFAULT 0,
    variability_factor NUMERIC(5, 4) DEFAULT 0,
    historical_spend NUMERIC[],
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE routing_configs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    team_id VARCHAR(50) NOT NULL,
    model_name VARCHAR(100) NOT NULL,
    allocation_pct NUMERIC(5, 2) DEFAULT 0,
    max_cost_per_request NUMERIC(10, 4) DEFAULT 0,
    max_latency_ms BIGINT DEFAULT 0,
    enabled BOOLEAN DEFAULT true,
    epsilon NUMERIC(5, 4) DEFAULT 0.1,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE TABLE anomalies (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    team_id VARCHAR(50) NOT NULL,
    model VARCHAR(100),
    event_type VARCHAR(100) NOT NULL,
    score NUMERIC(5, 4) NOT NULL,
    description TEXT,
    dismissed BOOLEAN DEFAULT false,
    dismissed_at TIMESTAMP,
    dismissed_by VARCHAR(100),
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_spend_events_team ON spend_events(team_id);
CREATE INDEX idx_spend_events_provider ON spend_events(provider);
CREATE INDEX idx_spend_events_occurred_at ON spend_events(occurred_at);
CREATE INDEX idx_budgets_team ON budgets(team_id);
CREATE INDEX idx_routing_configs_team ON routing_configs(team_id);
CREATE INDEX idx_anomalies_team ON anomalies(team_id);
CREATE INDEX idx_anomalies_dismissed ON anomalies(dismissed);
