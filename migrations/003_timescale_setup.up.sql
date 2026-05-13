-- Convert spend_events to a hypertable for time-series optimization
SELECT create_hypertable('spend_events', 'occurred_at',
    if_not_exists => TRUE,
    chunk_time_interval => INTERVAL '1 day');

-- Convert routing_decisions to a hypertable
SELECT create_hypertable('routing_decisions', 'occurred_at',
    if_not_exists => TRUE,
    chunk_time_interval => INTERVAL '1 day');

-- Convert breaches to a hypertable
SELECT create_hypertable('breaches', 'occurred_at',
    if_not_exists => TRUE,
    chunk_time_interval => INTERVAL '1 day');
