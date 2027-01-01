-- Standalone TimescaleDB / PostgreSQL 17 schema for RunBurn CI Waste Intelligence.
CREATE EXTENSION IF NOT EXISTS timescaledb;

CREATE TABLE IF NOT EXISTS workflow_runs (
    started_at TIMESTAMPTZ NOT NULL,
    repo TEXT NOT NULL,
    workflow_name TEXT NOT NULL,
    run_id BIGINT NOT NULL,
    runner_label TEXT NOT NULL,
    conclusion TEXT NOT NULL CHECK (conclusion IN ('success', 'failure', 'cancelled', 'timed_out', 'skipped')),
    duration_sec INTEGER NOT NULL CHECK (duration_sec >= 0),
    attempt INTEGER NOT NULL DEFAULT 1 CHECK (attempt >= 1),
    estimated_cost_usd NUMERIC(12, 4) NOT NULL DEFAULT 0 CHECK (estimated_cost_usd >= 0)
);

SELECT create_hypertable('workflow_runs', 'started_at', if_not_exists => TRUE);

CREATE INDEX IF NOT EXISTS idx_workflow_runs_repo_name_time
    ON workflow_runs (repo, workflow_name, started_at DESC);

CREATE TABLE IF NOT EXISTS flaky_tests (
    id BIGSERIAL PRIMARY KEY,
    repo TEXT NOT NULL,
    test_identifier TEXT NOT NULL,
    total_executions INTEGER NOT NULL CHECK (total_executions >= 0),
    flaky_failures INTEGER NOT NULL CHECK (flaky_failures >= 0),
    wasted_minutes NUMERIC(12, 2) NOT NULL DEFAULT 0,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (repo, test_identifier)
);
