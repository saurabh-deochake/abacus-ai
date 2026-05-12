-- TimescaleDB hypertable setup for time-series optimization

-- Enable TimescaleDB extension
CREATE EXTENSION IF NOT EXISTS timescaledb;

-- Convert spend_events to hypertable for better time-series performance
SELECT create_hypertable('spend_events', 'occurred_at', if_not_exists => TRUE);

-- Create additional indexes optimized for time-series queries
CREATE INDEX IF NOT EXISTS idx_spend_events_time_team ON spend_events(occurred_at DESC, team_id);
CREATE INDEX IF NOT EXISTS idx_spend_events_time_model ON spend_events(occurred_at DESC, model) WHERE model IS NOT NULL;

-- Set retention policy (remove data older than 90 days for dev)
SELECT timescaledb_pre_restore();
SELECT add_retention_policy('spend_events', INTERVAL '90 days');
SELECT timescaledb_post_restore();
