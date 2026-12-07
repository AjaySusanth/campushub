package database

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func assertPgError(t *testing.T, err error, wantCode, wantConstraint string) {
	t.Helper()

	if err == nil {
		t.Fatalf("expected PostgreSQL error %s (%s), got nil", wantCode, wantConstraint)
	}
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		t.Fatalf("expected *pgconn.PgError, got %T: %v", err, err)
	}
	if pgErr.Code != wantCode {
		t.Fatalf("expected SQLSTATE %s, got %s (constraint=%q, msg=%q)",
			wantCode, pgErr.Code, pgErr.ConstraintName, pgErr.Message)
	}
	if wantConstraint != "" && pgErr.ConstraintName != wantConstraint {
		t.Fatalf("expected constraint %q, got %q", wantConstraint, pgErr.ConstraintName)
	}
}

func runDeferredExpectPgError(
	t *testing.T,
	ctx context.Context,
	tx pgx.Tx,
	wantCode string,
	wantConstraint string,
	fn func() error,
) {
	t.Helper()

	if _, err := tx.Exec(ctx, "SAVEPOINT expect_deferred_err"); err != nil {
		t.Fatalf("create savepoint: %v", err)
	}

	err := fn()
	if err == nil {
		_, err = tx.Exec(ctx, "SET CONSTRAINTS ALL IMMEDIATE")
	}

	if _, rbErr := tx.Exec(ctx, "ROLLBACK TO SAVEPOINT expect_deferred_err"); rbErr != nil {
		t.Fatalf("rollback to savepoint: %v", rbErr)
	}
	if _, relErr := tx.Exec(ctx, "RELEASE SAVEPOINT expect_deferred_err"); relErr != nil {
		t.Fatalf("release savepoint: %v", relErr)
	}

	assertPgError(t, err, wantCode, wantConstraint)
}

func TestIdentityMigrations_UpDown(t *testing.T) {
	dbCfg := loadTestDBConfig(t)
	pool, err := New(dbCfg)
	if err != nil {
		t.Skipf("Skipping database integration test (PostgreSQL not reachable): %v", err)
	}
	defer pool.Close()

	m := newTestMigrator(t, dbCfg)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	migrateTo(t, m, 3)
	migrateTo(t, m, 2)

	tables := []string{
		"public.users",
		"public.user_emails",
		"public.user_profiles",
		"public.student_profiles",
		"public.faculty_profiles",
	}
	for _, table := range tables {
		var reg *string
		if err := pool.QueryRow(ctx, "SELECT to_regclass($1)", table).Scan(&reg); err != nil {
			t.Fatalf("check %s: %v", table, err)
		}
		if reg != nil {
			t.Fatalf("expected %s to be dropped on down migration", table)
		}
	}

	migrateTo(t, m, 3)
	for _, table := range tables {
		var reg *string
		if err := pool.QueryRow(ctx, "SELECT to_regclass($1)", table).Scan(&reg); err != nil {
			t.Fatalf("check %s: %v", table, err)
		}
		if reg == nil {
			t.Fatalf("expected %s to exist after re-up migration", table)
		}
	}
}

func TestIdentityMigrations_MainConstraints(t *testing.T) {
	dbCfg := loadTestDBConfig(t)
	pool, err := New(dbCfg)
	if err != nil {
		t.Skipf("Skipping database integration test (PostgreSQL not reachable): %v", err)
	}
	defer pool.Close()

	m := newTestMigrator(t, dbCfg)
	migrateTo(t, m, 3)

	collegeA := "11111111-1111-1111-1111-111111111111"
	collegeB := "22222222-2222-2222-2222-222222222222"
	deptA := "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"
	deptB := "bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb"

	student1 := "10000000-0000-0000-0000-000000000001"
	student2 := "10000000-0000-0000-0000-000000000002"
	student3 := "10000000-0000-0000-0000-000000000003"
	faculty1 := "20000000-0000-0000-0000-000000000001"
	faculty2 := "20000000-0000-0000-0000-000000000002"
	faculty3 := "20000000-0000-0000-0000-000000000003"
	admin1 := "30000000-0000-0000-0000-000000000001"
	platformAdmin := "40000000-0000-0000-0000-000000000001"

	t.Run("users, emails, academic profiles, and deferred consistency", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		tx, err := pool.Begin(ctx)
		if err != nil {
			t.Fatalf("begin tx: %v", err)
		}
		defer func() { _ = tx.Rollback(ctx) }()

		_, err = tx.Exec(ctx, `
			INSERT INTO colleges (id, name, code, domain, status) VALUES
			($1, 'Alpha Institute', 'AIT', 'ait.edu', 'ACTIVE'),
			($2, 'Beta Institute', 'BIT', 'bit.edu', 'ACTIVE')
		`, collegeA, collegeB)
		if err != nil {
			t.Fatalf("seed colleges: %v", err)
		}

		_, err = tx.Exec(ctx, `
			INSERT INTO departments (id, college_id, name, code) VALUES
			($1, $3, 'Computer Science', 'CSE'),
			($2, $4, 'Computer Science', 'CSE')
		`, deptA, deptB, collegeA, collegeB)
		if err != nil {
			t.Fatalf("seed departments: %v", err)
		}

		// PLATFORM_ADMIN without home_college_id succeeds; STUDENT without home_college_id fails.
		if _, err := tx.Exec(ctx, `
			INSERT INTO users (id, home_college_id, account_type) VALUES ($1, NULL, 'PLATFORM_ADMIN')
		`, platformAdmin); err != nil {
			t.Fatalf("platform admin with null home_college_id: %v", err)
		}
		execExpectPgError(t, ctx, tx, "23514", "chk_users_home_college_required", `
			INSERT INTO users (id, home_college_id, account_type) VALUES ($1, NULL, 'STUDENT')
		`, student3)

		// Valid STUDENT + profile + primary/college email
		if _, err := tx.Exec(ctx, `
			INSERT INTO users (id, home_college_id, account_type) VALUES
			($1, $3, 'STUDENT'),
			($2, $4, 'STUDENT')
		`, student1, student2, collegeA, collegeB); err != nil {
			t.Fatalf("insert students: %v", err)
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO student_profiles (user_id, college_id, student_id, department_id, programme, admission_year, expected_graduation_year) VALUES
			($1, $3, 'CS2026-01', $5, 'BTech', 2024, 2028),
			($2, $4, 'CS2026-01', $6, 'BTech', 2024, 2028)
		`, student1, student2, collegeA, collegeB, deptA, deptB); err != nil {
			t.Fatalf("expected same student_id across different colleges to succeed: %v", err)
		}

		// user_emails partial unique indexes & normalization/verification checks
		if _, err := tx.Exec(ctx, `
			INSERT INTO user_emails (id, user_id, email, is_primary, is_college_email, is_verified, verified_at)
			VALUES ('e0000000-0000-0000-0000-000000000001', $1, 'alice@ait.edu', TRUE, TRUE, TRUE, NOW())
		`, student1); err != nil {
			t.Fatalf("insert valid user_email: %v", err)
		}
		execExpectPgError(t, ctx, tx, "23505", "uq_user_emails_primary_per_user", `
			INSERT INTO user_emails (id, user_id, email, is_primary)
			VALUES ('e0000000-0000-0000-0000-000000000002', $1, 'alice2@gmail.com', TRUE)
		`, student1)
		execExpectPgError(t, ctx, tx, "23505", "uq_user_emails_college_per_user", `
			INSERT INTO user_emails (id, user_id, email, is_college_email)
			VALUES ('e0000000-0000-0000-0000-000000000002', $1, 'alice2@ait.edu', TRUE)
		`, student1)
		execExpectPgError(t, ctx, tx, "23514", "chk_user_emails_email_normalized", `
			INSERT INTO user_emails (id, user_id, email)
			VALUES ('e0000000-0000-0000-0000-000000000002', $1, 'Alice@gmail.com')
		`, student1)
		execExpectPgError(t, ctx, tx, "23514", "chk_user_emails_verification_consistency", `
			INSERT INTO user_emails (id, user_id, email, is_verified, verified_at)
			VALUES ('e0000000-0000-0000-0000-000000000002', $1, 'alice2@gmail.com', TRUE, NULL)
		`, student1)

		// Duplicate student_id within same college, cross-college department FK, and graduation year check
		if _, err := tx.Exec(ctx, `
			INSERT INTO users (id, home_college_id, account_type) VALUES ($1, $2, 'STUDENT')
		`, student3, collegeA); err != nil {
			t.Fatalf("insert student3: %v", err)
		}
		execExpectPgError(t, ctx, tx, "23505", "uq_student_profiles_college_student_id", `
			INSERT INTO student_profiles (user_id, college_id, student_id, department_id, programme, admission_year, expected_graduation_year)
			VALUES ($1, $2, 'CS2026-01', $3, 'BTech', 2024, 2028)
		`, student3, collegeA, deptA)
		execExpectPgError(t, ctx, tx, "23503", "fk_student_profiles_department_college", `
			INSERT INTO student_profiles (user_id, college_id, student_id, department_id, programme, admission_year, expected_graduation_year)
			VALUES ($1, $2, 'CS2026-02', $3, 'BTech', 2024, 2028)
		`, student3, collegeA, deptB)
		execExpectPgError(t, ctx, tx, "23514", "chk_student_profiles_graduation_year", `
			INSERT INTO student_profiles (user_id, college_id, student_id, department_id, programme, admission_year, expected_graduation_year)
			VALUES ($1, $2, 'CS2026-02', $3, 'BTech', 2028, 2024)
		`, student3, collegeA, deptA)
		// Give student3 a valid profile so student3 doesn't fail deferred checks later in tx
		if _, err := tx.Exec(ctx, `
			INSERT INTO student_profiles (user_id, college_id, student_id, department_id, programme, admission_year, expected_graduation_year)
			VALUES ($1, $2, 'CS2026-02', $3, 'BTech', 2024, 2028)
		`, student3, collegeA, deptA); err != nil {
			t.Fatalf("insert valid student3 profile: %v", err)
		}

		// Faculty: multiple NULL employee_ids allowed in same college; duplicate non-NULL employee_id rejected
		if _, err := tx.Exec(ctx, `
			INSERT INTO users (id, home_college_id, account_type) VALUES
			($1, $4, 'FACULTY'),
			($2, $4, 'FACULTY'),
			($3, $4, 'FACULTY')
		`, faculty1, faculty2, faculty3, collegeA); err != nil {
			t.Fatalf("insert faculty users: %v", err)
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO faculty_profiles (user_id, college_id, employee_id, department_id, designation) VALUES
			($1, $3, NULL, $4, 'Lecturer'),
			($2, $3, NULL, $4, 'Lecturer')
		`, faculty1, faculty2, collegeA, deptA); err != nil {
			t.Fatalf("expected multiple NULL employee_id in same college to succeed: %v", err)
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO faculty_profiles (user_id, college_id, employee_id, department_id, designation)
			VALUES ($1, $2, 'EMP-100', $3, 'Professor')
		`, faculty3, collegeA, deptA); err != nil {
			t.Fatalf("insert faculty3 profile: %v", err)
		}
		execExpectPgError(t, ctx, tx, "23505", "uq_faculty_profiles_college_employee_id", `
			UPDATE faculty_profiles SET employee_id = 'EMP-100' WHERE user_id = $1
		`, faculty1)

		// Deferred trigger checks via SET CONSTRAINTS ALL IMMEDIATE
		runDeferredExpectPgError(t, ctx, tx, "23514", "chk_user_student_profile_consistency", func() error {
			_, err := tx.Exec(ctx, `
				INSERT INTO users (id, home_college_id, account_type)
				VALUES ('50000000-0000-0000-0000-000000000001', $1, 'STUDENT')
			`, collegeA)
			return err
		})
		runDeferredExpectPgError(t, ctx, tx, "23514", "chk_user_faculty_profile_consistency", func() error {
			_, err := tx.Exec(ctx, `
				INSERT INTO users (id, home_college_id, account_type)
				VALUES ('50000000-0000-0000-0000-000000000002', $1, 'FACULTY')
			`, collegeA)
			return err
		})
		runDeferredExpectPgError(t, ctx, tx, "23514", "chk_user_admin_profile_consistency", func() error {
			if _, err := tx.Exec(ctx, `
				INSERT INTO users (id, home_college_id, account_type) VALUES ($1, $2, 'COLLEGE_ADMIN')
			`, admin1, collegeA); err != nil {
				return err
			}
			_, err := tx.Exec(ctx, `
				INSERT INTO student_profiles (user_id, college_id, student_id, department_id, programme, admission_year, expected_graduation_year)
				VALUES ($1, $2, 'ADM-01', $3, 'BTech', 2024, 2028)
			`, admin1, collegeA, deptA)
			return err
		})
	})

	t.Run("atomic student creation and college transfer commit", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		t.Cleanup(func() {
			cleanCtx, cleanCancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cleanCancel()
			tx, err := pool.Begin(cleanCtx)
			if err != nil {
				t.Logf("cleanup begin tx: %v", err)
				return
			}
			defer func() { _ = tx.Rollback(cleanCtx) }()
			_, _ = tx.Exec(cleanCtx, "DELETE FROM student_profiles WHERE user_id = $1", student1)
			_, _ = tx.Exec(cleanCtx, "DELETE FROM user_emails WHERE user_id = $1", student1)
			_, _ = tx.Exec(cleanCtx, "DELETE FROM users WHERE id = $1", student1)
			_, _ = tx.Exec(cleanCtx, "DELETE FROM departments WHERE id IN ($1, $2)", deptA, deptB)
			_, _ = tx.Exec(cleanCtx, "DELETE FROM colleges WHERE id IN ($1, $2)", collegeA, collegeB)
			_ = tx.Commit(cleanCtx)
		})

		// Tx 1: Seed colleges, departments, and create STUDENT atomically
		tx1, err := pool.Begin(ctx)
		if err != nil {
			t.Fatalf("begin tx1: %v", err)
		}
		if _, err := tx1.Exec(ctx, `
			INSERT INTO colleges (id, name, code, domain, status) VALUES
			($1, 'Transfer College A', 'TCA', 'tca.edu', 'ACTIVE'),
			($2, 'Transfer College B', 'TCB', 'tcb.edu', 'ACTIVE')
		`, collegeA, collegeB); err != nil {
			_ = tx1.Rollback(ctx)
			t.Fatalf("seed colleges: %v", err)
		}
		if _, err := tx1.Exec(ctx, `
			INSERT INTO departments (id, college_id, name, code) VALUES
			($1, $3, 'Computer Science', 'CSE'),
			($2, $4, 'Computer Science', 'CSE')
		`, deptA, deptB, collegeA, collegeB); err != nil {
			_ = tx1.Rollback(ctx)
			t.Fatalf("seed departments: %v", err)
		}
		if _, err := tx1.Exec(ctx, `
			INSERT INTO users (id, home_college_id, account_type) VALUES ($1, $2, 'STUDENT')
		`, student1, collegeA); err != nil {
			_ = tx1.Rollback(ctx)
			t.Fatalf("insert student: %v", err)
		}
		if _, err := tx1.Exec(ctx, `
			INSERT INTO user_emails (id, user_id, email, is_primary, is_college_email)
			VALUES ('e1000000-0000-0000-0000-000000000001', $1, 'bob@tca.edu', TRUE, TRUE)
		`, student1); err != nil {
			_ = tx1.Rollback(ctx)
			t.Fatalf("insert email: %v", err)
		}
		if _, err := tx1.Exec(ctx, `
			INSERT INTO student_profiles (user_id, college_id, student_id, department_id, programme, admission_year, expected_graduation_year)
			VALUES ($1, $2, 'TR-001', $3, 'BTech', 2024, 2028)
		`, student1, collegeA, deptA); err != nil {
			_ = tx1.Rollback(ctx)
			t.Fatalf("insert student profile: %v", err)
		}
		if err := tx1.Commit(ctx); err != nil {
			t.Fatalf("commit tx1: %v", err)
		}

		// Tx 2: Atomic college transfer updating users.home_college_id first, then profile & email
		tx2, err := pool.Begin(ctx)
		if err != nil {
			t.Fatalf("begin tx2: %v", err)
		}
		if _, err := tx2.Exec(ctx, `
			UPDATE users SET home_college_id = $2 WHERE id = $1
		`, student1, collegeB); err != nil {
			_ = tx2.Rollback(ctx)
			t.Fatalf("update users.home_college_id: %v", err)
		}
		if _, err := tx2.Exec(ctx, `
			UPDATE student_profiles SET college_id = $2, department_id = $3 WHERE user_id = $1
		`, student1, collegeB, deptB); err != nil {
			_ = tx2.Rollback(ctx)
			t.Fatalf("update student_profiles: %v", err)
		}
		if _, err := tx2.Exec(ctx, `
			UPDATE user_emails SET email = 'bob@tcb.edu' WHERE user_id = $1 AND is_college_email = TRUE
		`, student1); err != nil {
			_ = tx2.Rollback(ctx)
			t.Fatalf("update college email: %v", err)
		}
		if err := tx2.Commit(ctx); err != nil {
			t.Fatalf("expected atomic college transfer commit to succeed: %v", err)
		}

		// Verify user account was preserved (1 row, new home_college_id)
		var count int
		var gotCollege string
		if err := pool.QueryRow(ctx, `
			SELECT COUNT(*), MAX(home_college_id::text) FROM users WHERE id = $1
		`, student1).Scan(&count, &gotCollege); err != nil {
			t.Fatalf("verify transferred user: %v", err)
		}
		if count != 1 || gotCollege != collegeB {
			t.Fatalf("expected 1 user at college %s, got count=%d college=%s", collegeB, count, gotCollege)
		}
	})
}