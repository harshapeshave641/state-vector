-- ================================
-- EXTENSIONS
-- ================================
CREATE EXTENSION IF NOT EXISTS timescaledb;

-- ================================
-- SCHEMAS
-- ================================
CREATE SCHEMA IF NOT EXISTS config;
CREATE SCHEMA IF NOT EXISTS ingestion;
CREATE SCHEMA IF NOT EXISTS core;
CREATE SCHEMA IF NOT EXISTS cache;

-- ================================
-- CONFIG: SIGNAL PROVIDERS
-- ================================
CREATE TABLE IF NOT EXISTS config.signal_providers (
    id BIGSERIAL PRIMARY KEY,

    name TEXT NOT NULL,
    provider_type TEXT NOT NULL, -- api, websocket, sse, grpc

    base_url TEXT,
    auth JSONB,

    poll_interval_seconds INT,   -- NULL = push-based provider

    rate_limit_minute INT DEFAULT 0,
    rate_limit_hour INT DEFAULT 0,

    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMPTZ DEFAULT now()
);

-- ================================
-- CONFIG: SIGNALS
-- ================================
CREATE TABLE IF NOT EXISTS config.signals (
    id BIGSERIAL PRIMARY KEY,

    provider_id BIGINT REFERENCES config.signal_providers(id),

    slug TEXT UNIQUE NOT NULL,

    endpoint TEXT,               -- optional (for pull-based providers)
    extract_path TEXT,           -- lightweight mapping hint

    normalizer_type TEXT NOT NULL DEFAULT 'identity',
    normalizer_params JSONB DEFAULT '{}'::jsonb,

    scale_factor DOUBLE PRECISION DEFAULT 1.0,
    offset_value DOUBLE PRECISION DEFAULT 0.0,  -- FIXED (was "offset")

    weight DOUBLE PRECISION DEFAULT 1.0,

    is_active BOOLEAN DEFAULT true,
    created_at TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_signals_provider
ON config.signals(provider_id);

-- ================================
-- INGESTION: EVENTS (TIME-SERIES)
-- ================================
CREATE TABLE IF NOT EXISTS ingestion.ingestion_events (
    ts TIMESTAMPTZ NOT NULL,
    signal_id BIGINT NOT NULL REFERENCES config.signals(id),

    raw_value DOUBLE PRECISION NOT NULL,
    normalized DOUBLE PRECISION NOT NULL
);

SELECT create_hypertable('ingestion.ingestion_events', 'ts', if_not_exists => TRUE);

CREATE INDEX IF NOT EXISTS idx_ingestion_signal_ts
ON ingestion.ingestion_events (signal_id, ts DESC);

-- ================================
-- CORE: PULSE VECTORS
-- ================================
CREATE TABLE IF NOT EXISTS core.pulse_vectors (
    ts TIMESTAMPTZ PRIMARY KEY,

    vector JSONB NOT NULL,          -- dynamic dimensions
    pulse DOUBLE PRECISION NOT NULL
);

SELECT create_hypertable('core.pulse_vectors', 'ts', if_not_exists => TRUE);

CREATE INDEX IF NOT EXISTS idx_pulse_vectors_ts
ON core.pulse_vectors (ts DESC);

-- ================================
-- CACHE: VECTOR COMPARISONS
-- ================================
CREATE TABLE IF NOT EXISTS cache.vector_comparisons (
    id BIGSERIAL PRIMARY KEY,

    t1 TIMESTAMPTZ NOT NULL,
    t2 TIMESTAMPTZ NOT NULL,

    similarity DOUBLE PRECISION NOT NULL,
    explanation JSONB,

    created_at TIMESTAMPTZ DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_vector_compare_lookup
ON cache.vector_comparisons (t1, t2);