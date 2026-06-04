#!/bin/sh
set -e

echo "Seeding database with mock data..."

psql -h ${DB_HOST:-postgres} -p ${DB_PORT:-5432} -U ${DB_USER:-abacus} -d ${DB_NAME:-abacus} <<EOF
-- Ensure teams table exists (migration 004 creates this)
CREATE TABLE IF NOT EXISTS teams (
    id VARCHAR(50) PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    description TEXT,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);
EOF

psql -h ${DB_HOST:-postgres} -p ${DB_PORT:-5432} -U ${DB_USER:-abacus} -d ${DB_NAME:-abacus} <<EOF
-- Seed teams
INSERT INTO teams (id, name) VALUES
  ('team-1', 'Engineering'),
  ('team-2', 'Data Science'),
  ('team-3', 'Product')
ON CONFLICT DO NOTHING;

-- Seed sample budgets
INSERT INTO budgets (id, name, team_id, amount_usd, period, start_date, end_date) VALUES
  ('budget-1', 'Q1 2024 Budget', 'team-1', 50000.00, 'quarterly', '2024-01-01', '2024-03-31'),
  ('budget-2', 'Q1 2024 Budget', 'team-2', 75000.00, 'quarterly', '2024-01-01', '2024-03-31')
ON CONFLICT DO NOTHING;

-- Seed sample routing configs
INSERT INTO routing_configs (id, team_id, model_name, allocation_pct, epsilon) VALUES
  ('routing-1', 'team-1', 'gpt-4', 60.00, 0.1),
  ('routing-2', 'team-1', 'claude-2', 40.00, 0.1)
ON CONFLICT DO NOTHING;

SELECT 'Seed data inserted successfully' AS result;
EOF
