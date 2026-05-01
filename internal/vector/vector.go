package vector

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"wsv/internal/db"
)

// ComputeAndStoreVector aggregates signal values over a sliding window, computes the pulse, and stores the result.
func ComputeAndStoreVector(ctx context.Context, windowSize time.Duration) error {
	// 1. Fetch averaged normalized value for each active signal in the sliding window
	rows, err := db.Pool.Query(ctx, `
		SELECT s.slug, s.weight, AVG(e.normalized) as avg_val
		FROM config.signals s
		JOIN ingestion.ingestion_events e ON s.id = e.signal_id
		WHERE s.is_active = true 
		  AND e.ts > now() - $1::interval
		GROUP BY s.id, s.slug, s.weight
	`, windowSize.String())
	if err != nil {
		return fmt.Errorf("failed to fetch windowed signals: %w", err)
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
		return fmt.Errorf("no signals found in the last %v window", windowSize)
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

	log.Printf(" Pulse Vector computed (sliding window: %v): pulse=%.4f (signals: %d)", windowSize, pulse, len(vector))
	return nil
}
