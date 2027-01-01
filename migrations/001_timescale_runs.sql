-- Standalone TimescaleDB / PostgreSQL 17 schema for RunBurn (no Supabase).
CREATE EXTENSION IF NOT EXISTS timescaledb;

CREATE TABLE IF NOT EXISTS run_telemetry (
    recorded_at TIMESTAMPTZ NOT NULL,
    athlete_id UUID NOT NULL,
    run_id UUID NOT NULL,
    distance_km DOUBLE PRECISION NOT NULL CHECK (distance_km > 0 AND distance_km <= 500),
    duration_sec INTEGER NOT NULL CHECK (duration_sec > 0),
    avg_hr INTEGER NOT NULL DEFAULT 0 CHECK (avg_hr >= 0 AND avg_hr <= 240),
    elevation_m DOUBLE PRECISION NOT NULL DEFAULT 0
);

SELECT create_hypertable('run_telemetry', 'recorded_at', if_not_exists => TRUE);
