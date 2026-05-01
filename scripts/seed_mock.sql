-- Seed a mock signal provider and signal for testing Phase 1
INSERT INTO config.signal_providers (name, provider_type, base_url, poll_interval_seconds)
VALUES ('Mock Weather API', 'api', 'http://localhost:8080', 5)
ON CONFLICT DO NOTHING;

INSERT INTO config.signals (provider_id, slug, endpoint, extract_path, normalizer_type, scale_factor, offset_value)
SELECT id, 'mock_temp', '/temp', 'current.temp', 'identity', 1.0, 0.0
FROM config.signal_providers
WHERE name = 'Mock Weather API'
ON CONFLICT DO NOTHING;
