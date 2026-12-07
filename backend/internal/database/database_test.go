package database

import (
	"context"
	"testing"
	"time"
	"strings"
	"strconv"
	"os"
	"net/url"

	"github.com/AjaySusanth/campushub/backend/internal/config"
)


func loadTestDBConfig(t *testing.T) config.DBConfig {
	t.Helper()

	rawURL := strings.TrimSpace(os.Getenv("TEST_DATABASE_URL"))
	if rawURL == "" {
		t.Skip("Skipping database integration test: TEST_DATABASE_URL is not set")
	}

	parsed, err := url.Parse(rawURL)
	if err != nil {
		t.Fatalf("invalid TEST_DATABASE_URL: %v", err)
	}

	dbName := strings.TrimPrefix(parsed.Path, "/")
	if dbName == "" {
		t.Fatal("TEST_DATABASE_URL must include a database name")
	}
	if strings.EqualFold(dbName, "campushub") {
		t.Fatalf("refusing to run integration tests against development database %q", dbName)
	}

	cfg := config.Load().DB
	cfg.Host = parsed.Hostname()
	cfg.Name = dbName
	if portStr := parsed.Port(); portStr != "" {
		port, err := strconv.Atoi(portStr)
		if err != nil {
			t.Fatalf("invalid port in TEST_DATABASE_URL: %v", err)
		}
		cfg.Port = port
	}
	if parsed.User != nil {
		cfg.User = parsed.User.Username()
		if pass, ok := parsed.User.Password(); ok {
			cfg.Password = pass
		}
	}
	if sslMode := parsed.Query().Get("sslmode"); sslMode != "" {
		cfg.SSLMode = sslMode
	}

	return cfg
}

func TestDatabaseConnectionAndMigration(t *testing.T) {
	dbCfg := loadTestDBConfig(t)
	pool, err := New(dbCfg)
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
	if stat.MaxConns() != dbCfg.MaxConns {
		t.Errorf("expected MaxConns %d, got %d", dbCfg.MaxConns, stat.MaxConns())
	}

	// 3. Test migrations (migrations folder relative to internal/database is ../../migrations)
	if err := RunMigrations(dbCfg.DSN(), "../../migrations"); err != nil {
		t.Fatalf("failed to run migrations: %v", err)
	}
}
