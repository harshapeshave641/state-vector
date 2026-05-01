package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"wsv/internal/db"
	"wsv/internal/ingestion"
	"wsv/internal/vector"
	"time"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// 1. Initialize Database
	log.Println("Initializing database connection...")
	if err := db.Init(ctx); err != nil {
		log.Fatalf(" Database initialization failed: %v", err)
	}
	defer db.Close()
	log.Println(" Database connection pool initialized")

	// 2. Start Ingestion Workers
	log.Println("Starting ingestion workers...")
	count, err := ingestion.StartWorkers(ctx)
	if err != nil {
		log.Fatalf(" Failed to start ingestion workers: %v", err)
	}

	log.Printf(" WSV Ingestion Layer started with %d workers", count)

	// 3. Start Vector Engine
	go vector.StartWorker(ctx, 1*time.Minute, 5*time.Minute)

	log.Println("WSV System fully operational. Press Ctrl+C to stop.")

	// 4. Wait for interruption
	<-ctx.Done()
	log.Println("Shutting down gracefully...")
}
