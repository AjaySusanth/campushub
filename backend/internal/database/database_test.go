package database

import (
	"context"
	"testing"
	"time"

	"github.com/AjaySusanth/campushub/backend/internal/config"
)

func TestDatabaseConnectionAndMigration(t *testing.T) {
	cfg := config.Load()
	pool, err := New(cfg.DB)
	if err != nil {
		t.Skipf("Skipping database integration test (PostgreSQL not reachable): %v", err)
	}
	defer pool.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("expected ping to succeed, got: %v", err)
	}

	// 2. Verify pool configuration was applied
	stat := pool.Stat()
	if stat.MaxConns() != cfg.DB.MaxConns {
		t.Errorf("expected MaxConns %d, got %d", cfg.DB.MaxConns, stat.MaxConns())
	}

	// 3. Test migrations (migrations folder relative to internal/database is ../../migrations)
	if err := RunMigrations(cfg.DB.DSN(), "../../migrations"); err != nil {
		t.Fatalf("failed to run migrations: %v", err)
	}
}
