package vector

import (
	"context"
	"log"
	"time"
)

// StartWorker starts a periodic worker that computes the pulse vector.
func StartWorker(ctx context.Context, interval time.Duration, windowSize time.Duration) {
	log.Printf("Starting Vector Engine worker (interval: %v, window: %v)", interval, windowSize)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	// Run once immediately on startup
	if err := ComputeAndStoreVector(ctx, windowSize); err != nil {
		log.Printf(" Initial vector computation failed: %v", err)
	}

	for {
		select {
		case <-ctx.Done():
			log.Println("Shutting down Vector Engine worker...")
			return
		case <-ticker.C:
			if err := ComputeAndStoreVector(ctx, windowSize); err != nil {
				log.Printf(" Vector computation failed: %v", err)
			}
		}
	}
}
