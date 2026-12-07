package database

import (
	"context"
	"errors"
	"net/url"
	"testing"
	"time"

	"github.com/AjaySusanth/campushub/backend/internal/config"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func newTestMigrator(t *testing.T, dbCfg config.DBConfig) *migrate.Migrate {
	t.Helper()

	parsedURL, err := url.Parse(dbCfg.DSN())
	if err != nil {
		t.Fatalf("failed to parse test DSN: %v", err)
	}
	if parsedURL.Scheme == "postgres" || parsedURL.Scheme == "postgresql" {
		parsedURL.Scheme = "pgx5"
	}

	m, err := migrate.New("file://../../migrations", parsedURL.String())
	if err != nil {
		t.Fatalf("failed to create test migrator: %v", err)
	}
	t.Cleanup(func() {
		_, _ = m.Close()
	})
	return m
}

func migrateTo(t *testing.T, m *migrate.Migrate, target uint) {
	t.Helper()

	if err := m.Migrate(target); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		t.Fatalf("failed to migrate to version %d: %v", target, err)
	}

	version, dirty, err := m.Version()
	if err != nil {
		t.Fatalf("failed to read schema_migrations version: %v", err)
	}
	if version != target || dirty {
		t.Fatalf("expected version=%d dirty=false, got version=%d dirty=%v", target, version, dirty)
	}
}

func execExpectPgError(
	t *testing.T,
	ctx context.Context,
	tx pgx.Tx,
	wantCode string,
	wantConstraint string,
	query string,
	args ...any,
) {
	t.Helper()

	if _, err := tx.Exec(ctx, "SAVEPOINT expect_err"); err != nil {
		t.Fatalf("failed to create savepoint: %v", err)
	}
	_, execErr := tx.Exec(ctx, query, args...)
	if _, rbErr := tx.Exec(ctx, "ROLLBACK TO SAVEPOINT expect_err"); rbErr != nil {
		t.Fatalf("failed to rollback to savepoint: %v", rbErr)
	}
	if _, relErr := tx.Exec(ctx, "RELEASE SAVEPOINT expect_err"); relErr != nil {
		t.Fatalf("failed to release savepoint: %v", relErr)
	}

	if execErr == nil {
		t.Fatalf("expected PostgreSQL error %s (%s), got nil", wantCode, wantConstraint)
	}

	var pgErr *pgconn.PgError
	if !errors.As(execErr, &pgErr) {
		t.Fatalf("expected *pgconn.PgError, got %T: %v", execErr, execErr)
	}
	if pgErr.Code != wantCode {
		t.Fatalf("expected SQLSTATE %s, got %s (constraint=%q)", wantCode, pgErr.Code, pgErr.ConstraintName)
	}
	if wantConstraint != "" && pgErr.ConstraintName != wantConstraint {
		t.Fatalf("expected constraint %q, got %q", wantConstraint, pgErr.ConstraintName)
	}
}

func TestInstitutionMigrations_UpDown(t *testing.T) {
	dbCfg := loadTestDBConfig(t)
	pool, err := New(dbCfg)
	if err != nil {
		t.Skipf("Skipping database integration test (PostgreSQL not reachable): %v", err)
	}
	defer pool.Close()

	m := newTestMigrator(t, dbCfg)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	migrateTo(t, m, 2)
	migrateTo(t, m, 1)

	for _, table := range []string{"public.colleges", "public.departments"} {
		var reg *string
		if err := pool.QueryRow(ctx, "SELECT to_regclass($1)", table).Scan(&reg); err != nil {
			t.Fatalf("check %s: %v", table, err)
		}
		if reg != nil {
			t.Fatalf("expected %s to be dropped on down migration", table)
		}
	}

	migrateTo(t, m, 2)
	for _, table := range []string{"public.colleges", "public.departments"} {
		var reg *string
		if err := pool.QueryRow(ctx, "SELECT to_regclass($1)", table).Scan(&reg); err != nil {
			t.Fatalf("check %s: %v", table, err)
		}
		if reg == nil {
			t.Fatalf("expected %s to exist after re-up migration", table)
		}
	}
}

func TestInstitutionMigrations_MainConstraints(t *testing.T) {
	dbCfg := loadTestDBConfig(t)
	pool, err := New(dbCfg)
	if err != nil {
		t.Skipf("Skipping database integration test (PostgreSQL not reachable): %v", err)
	}
	defer pool.Close()

	m := newTestMigrator(t, dbCfg)
	migrateTo(t, m, 2)

	collegeA := "11111111-1111-1111-1111-111111111111"
	collegeB := "22222222-2222-2222-2222-222222222222"
	collegeDup := "33333333-3333-3333-3333-333333333333"
	deptA := "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"
	deptB := "bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb"
	deptDup := "cccccccc-cccc-cccc-cccc-cccccccccccc"

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin tx: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// Seed two colleges
	_, err = tx.Exec(ctx, `
		INSERT INTO colleges (id, name, code, domain, status) VALUES
		($1, 'Alpha Institute', 'AIT', 'ait.edu', 'ACTIVE'),
		($2, 'Beta Institute', 'BIT', 'bit.edu', 'ACTIVE')
	`, collegeA, collegeB)
	if err != nil {
		t.Fatalf("insert colleges: %v", err)
	}

	// College normalization bypasses, domain check, and invalid status
	execExpectPgError(t, ctx, tx, "23505", "uq_colleges_normalized_name", `
		INSERT INTO colleges (id, name, code, domain, status)
		VALUES ($1, '  alpha institute  ', 'CIT', 'cit.edu', 'ACTIVE')
	`, collegeDup)
	execExpectPgError(t, ctx, tx, "23505", "uq_colleges_normalized_code", `
		INSERT INTO colleges (id, name, code, domain, status)
		VALUES ($1, 'Gamma Institute', ' ait ', 'cit.edu', 'ACTIVE')
	`, collegeDup)
	execExpectPgError(t, ctx, tx, "23505", "uq_colleges_domain", `
		INSERT INTO colleges (id, name, code, domain, status)
		VALUES ($1, 'Gamma Institute', 'GIT', 'ait.edu', 'ACTIVE')
	`, collegeDup)
	execExpectPgError(t, ctx, tx, "23514", "chk_colleges_domain_normalized", `
		INSERT INTO colleges (id, name, code, domain, status)
		VALUES ($1, 'Gamma Institute', 'GIT', 'GIT.EDU', 'ACTIVE')
	`, collegeDup)
	execExpectPgError(t, ctx, tx, "23514", "chk_colleges_status", `
		INSERT INTO colleges (id, name, code, domain, status)
		VALUES ($1, 'Gamma Institute', 'GIT', 'git.edu', 'ARCHIVED')
	`, collegeDup)

	// Same department name & code allowed across different colleges
	_, err = tx.Exec(ctx, `
		INSERT INTO departments (id, college_id, name, code) VALUES
		($1, $3, 'Computer Science', 'CSE'),
		($2, $4, 'Computer Science', 'CSE')
	`, deptA, deptB, collegeA, collegeB)
	if err != nil {
		t.Fatalf("expected same department in different colleges to succeed: %v", err)
	}

	// Same college department duplicates (casing/whitespace), invalid college FK, and ON DELETE RESTRICT
	execExpectPgError(t, ctx, tx, "23505", "uq_departments_college_normalized_name", `
		INSERT INTO departments (id, college_id, name, code)
		VALUES ($1, $2, '  computer science ', 'CS2')
	`, deptDup, collegeA)
	execExpectPgError(t, ctx, tx, "23505", "uq_departments_college_normalized_code", `
		INSERT INTO departments (id, college_id, name, code)
		VALUES ($1, $2, 'Computing', ' cse ')
	`, deptDup, collegeA)
	execExpectPgError(t, ctx, tx, "23503", "fk_departments_college", `
		INSERT INTO departments (id, college_id, name, code)
		VALUES ($1, $2, 'Physics', 'PHY')
	`, deptDup, "99999999-9999-9999-9999-999999999999")
	execExpectPgError(t, ctx, tx, "23503", "fk_departments_college", `
		DELETE FROM colleges WHERE id = $1
	`, collegeA)
}