-- Rollback TimescaleDB extension and hypertable

SELECT drop_hypertable('spend_events', if_exists => TRUE);
DROP EXTENSION IF EXISTS timescaledb;
