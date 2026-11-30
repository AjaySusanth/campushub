package main

import (
	"context"
	"errors"
	"github.com/AjaySusanth/campushub/backend/internal/config"
	"github.com/AjaySusanth/campushub/backend/internal/database"
	"github.com/AjaySusanth/campushub/backend/internal/server"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {

	cfg := config.Load()
	dbPool, err := database.New(cfg.DB)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer func() {
		log.Println("Closing database connection pool...")
		dbPool.Close()
	}()
	log.Println("Database connection pool established")

	if err := database.RunMigrations(cfg.DB.DSN(), cfg.DB.MigrationsPath); err != nil {
		log.Fatalf("Failed to apply database migrations: %v", err)
	}
	log.Println("Database migrations applied successfully")

	srv := server.NewServer(cfg.Server, dbPool)

	listener, err := net.Listen("tcp", srv.Addr)
	if err != nil {
		log.Fatalf("Failed to bind to %s: %v", srv.Addr, err)
	}
	log.Printf("CampusHub API server listening on %s", srv.Addr)
	serverErrors := make(chan error, 1)
	// 3. Start serving in a background goroutine
	go func() {
		serverErrors <- srv.Serve(listener)
	}()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	select {
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("Server unexpected error: %v", err)
		}
	case <-ctx.Done():
		stop()
		log.Println("Shutting down server gracefully (press Ctrl+C again to force)...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Printf("Graceful shutdown failed: %v; forcing server close", err)
			if closeErr := srv.Close(); closeErr != nil {
				log.Printf("Error closing server forcefully: %v", closeErr)
			}
		}
	}
	log.Println("Server stopped cleanly")
}
