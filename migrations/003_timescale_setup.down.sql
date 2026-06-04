-- Rollback redundant hypertables from 003_timescale_setup

SELECT drop_hypertable('spending_events', if_exists => TRUE);
SELECT drop_hypertable('routing_decisions', if_exists => TRUE);
SELECT drop_hypertable('breaches', if_exists => TRUE);
