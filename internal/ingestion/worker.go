package ingestion

import (
	"context"
	"fmt"
	"log"
	"time"

	"wsv/internal/db"
	"wsv/internal/models"
)

// StartWorkers fetches all active signals and starts a polling goroutine for each.
func StartWorkers(ctx context.Context) (int, error) {
	rows, err := db.Pool.Query(ctx, `
		SELECT s.id, s.provider_id, s.slug, s.endpoint, s.extract_path, 
		       s.normalizer_type, s.normalizer_params, s.scale_factor, s.offset_value, s.weight,
		       p.base_url, p.poll_interval_seconds
		FROM config.signals s
		JOIN config.signal_providers p ON s.provider_id = p.id
		WHERE s.is_active = true AND p.is_active = true
	`)
	if err != nil {
		return 0, fmt.Errorf("failed to fetch signals: %w", err)
	}
	defer rows.Close()

	count := 0
	for rows.Next() {
		var s models.Signal
		var baseURL string
		var pollInterval *int

		err := rows.Scan(
			&s.ID, &s.ProviderID, &s.Slug, &s.Endpoint, &s.ExtractPath,
			&s.NormalizerType, &s.NormalizerParams, &s.ScaleFactor, &s.OffsetValue, &s.Weight,
			&baseURL, &pollInterval,
		)
		if err != nil {
			log.Printf("Error scanning signal row: %v", err)
			continue
		}

		if pollInterval == nil {
			log.Printf("Signal %s has no poll interval, skipping (push-based not yet implemented)", s.Slug)
			continue
		}

		go runWorker(ctx, s, baseURL, *pollInterval)
		count++
	}

	return count, nil
}

func runWorker(ctx context.Context, signal models.Signal, baseURL string, interval int) {
	ticker := time.NewTicker(time.Duration(interval) * time.Second)
	defer ticker.Stop()

	url := baseURL + signal.Endpoint
	log.Printf("Starting worker for signal: %s (polling %s every %ds)", signal.Slug, url, interval)

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			processSignal(ctx, signal, url)
		}
	}
}

func processSignal(ctx context.Context, signal models.Signal, url string) {
	body, err := FetchData(ctx, url)
	if err != nil {
		log.Printf("[%s] Fetch error: %v", signal.Slug, err)
		return
	}

	rawValue, err := ExtractValue(body, signal.ExtractPath)
	if err != nil {
		log.Printf("[%s] Extraction error: %v", signal.Slug, err)
		return
	}

	normalized := Normalize(rawValue, &signal)

	err = storeEvent(ctx, signal.ID, rawValue, normalized)
	if err != nil {
		log.Printf("[%s] Storage error: %v", signal.Slug, err)
		return
	}

	log.Printf("[%s] Ingested: raw=%.4f, normalized=%.4f", signal.Slug, rawValue, normalized)
}

func storeEvent(ctx context.Context, signalID int64, raw, normalized float64) error {
	_, err := db.Pool.Exec(ctx, `
		INSERT INTO ingestion.ingestion_events (ts, signal_id, raw_value, normalized)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT DO NOTHING
	`, time.Now(), signalID, raw, normalized)
	return err
}
