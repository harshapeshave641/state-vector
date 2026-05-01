package vector

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"wsv/internal/db"
)

// ComputeAndStoreVector fetches the latest signal values, computes the pulse, and stores the result.
func ComputeAndStoreVector(ctx context.Context) error {
	// 1. Fetch latest normalized value for each active signal
	rows, err := db.Pool.Query(ctx, `
		SELECT s.slug, s.weight, e.normalized
		FROM config.signals s
		JOIN (
			SELECT DISTINCT ON (signal_id) signal_id, normalized
			FROM ingestion.ingestion_events
			ORDER BY signal_id, ts DESC
		) e ON s.id = e.signal_id
		WHERE s.is_active = true
	`)
	if err != nil {
		return fmt.Errorf("failed to fetch latest signals: %w", err)
	}
	defer rows.Close()

	vector := make(map[string]float64)
	var totalWeightedValue float64
	var totalWeight float64

	for rows.Next() {
		var slug string
		var weight float64
		var normalized float64

		if err := rows.Scan(&slug, &weight, &normalized); err != nil {
			log.Printf("Error scanning signal row for vector: %v", err)
			continue
		}

		vector[slug] = normalized
		totalWeightedValue += normalized * weight
		totalWeight += weight
	}

	if len(vector) == 0 {
		return fmt.Errorf("no active signals found to build vector")
	}

	// 2. Compute Pulse (weighted average)
	pulse := 0.0
	if totalWeight > 0 {
		pulse = totalWeightedValue / totalWeight
	}

	// 3. Serialize vector to JSON
	vectorJSON, err := json.Marshal(vector)
	if err != nil {
		return fmt.Errorf("failed to marshal vector: %w", err)
	}

	// 4. Store in core.pulse_vectors
	_, err = db.Pool.Exec(ctx, `
		INSERT INTO core.pulse_vectors (ts, vector, pulse)
		VALUES ($1, $2, $3)
		ON CONFLICT (ts) DO NOTHING
	`, time.Now().Truncate(time.Second), vectorJSON, pulse)
	if err != nil {
		return fmt.Errorf("failed to store pulse vector: %w", err)
	}

	log.Printf(" Pulse Vector computed: pulse=%.4f (signals: %d)", pulse, len(vector))
	return nil
}
