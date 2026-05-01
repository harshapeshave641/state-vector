package models

import (
	"time"
)

type SignalProvider struct {
	ID                  int64     `db:"id"`
	Name                string    `db:"name"`
	ProviderType        string    `db:"provider_type"` // api, websocket, sse, grpc
	BaseURL             string    `db:"base_url"`
	Auth                []byte    `db:"auth"` // JSONB
	PollIntervalSeconds *int      `db:"poll_interval_seconds"`
	RateLimitMinute     int       `db:"rate_limit_minute"`
	RateLimitHour       int       `db:"rate_limit_hour"`
	IsActive            bool      `db:"is_active"`
	CreatedAt           time.Time `db:"created_at"`
}

type Signal struct {
	ID               int64     `db:"id"`
	ProviderID       int64     `db:"provider_id"`
	Slug             string    `db:"slug"`
	Endpoint         string    `db:"endpoint"`
	ExtractPath      string    `db:"extract_path"`
	NormalizerType   string    `db:"normalizer_type"`
	NormalizerParams []byte    `db:"normalizer_params"` // JSONB
	ScaleFactor      float64   `db:"scale_factor"`
	OffsetValue      float64   `db:"offset_value"`
	Weight           float64   `db:"weight"`
	IsActive         bool      `db:"is_active"`
	CreatedAt        time.Time `db:"created_at"`
}

type IngestionEvent struct {
	TS         time.Time `db:"ts"`
	SignalID   int64     `db:"signal_id"`
	RawValue   float64   `db:"raw_value"`
	Normalized float64   `db:"normalized"`
}
