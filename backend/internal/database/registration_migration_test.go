package database

import (
	"context"
	"testing"
	"time"
)

func TestRegistrationMigrations_UpDown(t *testing.T) {
	dbCfg := loadTestDBConfig(t)
	pool, err := New(dbCfg)
	if err != nil {
		t.Skipf("Skipping database integration test (PostgreSQL not reachable): %v", err)
	}
	defer pool.Close()

	m := newTestMigrator(t, dbCfg)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	migrateTo(t, m, 4)
	migrateTo(t, m, 3)

	tables := []string{
		"public.email_verifications",
		"public.student_registration_requests",
		"public.user_credentials",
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

	var triggerCount int
	if err := pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM pg_trigger WHERE tgname = 'trg_validate_student_reg_completion_college'
	`).Scan(&triggerCount); err != nil {
		t.Fatalf("check trigger after down: %v", err)
	}
	if triggerCount != 0 {
		t.Fatalf("expected completion trigger to be dropped on down migration")
	}

	migrateTo(t, m, 4)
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

func TestRegistrationMigrations_MainConstraints(t *testing.T) {
	dbCfg := loadTestDBConfig(t)
	pool, err := New(dbCfg)
	if err != nil {
		t.Skipf("Skipping database integration test (PostgreSQL not reachable): %v", err)
	}
	defer pool.Close()

	m := newTestMigrator(t, dbCfg)
	migrateTo(t, m, 4)

	collegeA := "11111111-1111-1111-1111-111111111111"
	collegeB := "22222222-2222-2222-2222-222222222222"
	deptA := "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"
	deptB := "bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb"

	req1 := "70000000-0000-0000-0000-000000000001"
	req2 := "70000000-0000-0000-0000-000000000002"
	reqBad := "70000000-0000-0000-0000-000000000003"
	user1 := "80000000-0000-0000-0000-000000000001"
	adminUser := "80000000-0000-0000-0000-000000000002"

	t.Run("registration state constraints, scoped OTP uniqueness, and invalidation", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		tx, err := pool.Begin(ctx)
		if err != nil {
			t.Fatalf("begin tx: %v", err)
		}
		defer func() { _ = tx.Rollback(ctx) }()

		if _, err := tx.Exec(ctx, `
			INSERT INTO colleges (id, name, code, domain, status) VALUES
			($1, 'Alpha Institute', 'AIT', 'ait.edu', 'ACTIVE'),
			($2, 'Beta Institute', 'BIT', 'bit.edu', 'ACTIVE')
		`, collegeA, collegeB); err != nil {
			t.Fatalf("seed colleges: %v", err)
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO departments (id, college_id, name, code) VALUES
			($1, $3, 'Computer Science', 'CSE'),
			($2, $4, 'Computer Science', 'CSE')
		`, deptA, deptB, collegeA, collegeB); err != nil {
			t.Fatalf("seed departments: %v", err)
		}

		// Cross-college department FK rejected
		execExpectPgError(t, ctx, tx, "23503", "fk_student_reg_requests_department_college", `
			INSERT INTO student_registration_requests (
				id, token_hash, college_id, department_id, primary_email, college_email,
				student_id, full_name, phone_number, programme, admission_year, expected_graduation_year, expires_at
			) VALUES (
				$1, 'tok-bad', $2, $3, 'alice@gmail.com', 'alice@ait.edu',
				'CS-01', 'Alice', '9999999999', 'BTech', 2024, 2028, NOW() + INTERVAL '24 hours'
			)
		`, reqBad, collegeA, deptB)

		// Seed two independent registration requests using the same email
		if _, err := tx.Exec(ctx, `
			INSERT INTO student_registration_requests (
				id, token_hash, college_id, department_id, primary_email, college_email,
				student_id, full_name, phone_number, programme, admission_year, expected_graduation_year, expires_at
			) VALUES
			($1, 'tok-1', $3, $4, 'alice@gmail.com', 'alice@ait.edu', 'CS-01', 'Alice', '9999999999', 'BTech', 2024, 2028, NOW() + INTERVAL '24 hours'),
			($2, 'tok-2', $3, $4, 'alice@gmail.com', 'alice@ait.edu', 'CS-01', 'Alice', '9999999999', 'BTech', 2024, 2028, NOW() + INTERVAL '24 hours')
		`, req1, req2, collegeA, deptA); err != nil {
			t.Fatalf("seed registration requests: %v", err)
		}

		// Sequence guards: college_verified_at before primary_verified_at, and completion before verification
		execExpectPgError(t, ctx, tx, "23514", "chk_student_reg_requests_college_verified_order", `
			UPDATE student_registration_requests SET college_verified_at = NOW() WHERE id = $1
		`, req1)
		execExpectPgError(t, ctx, tx, "23514", "chk_student_reg_requests_completion_requires_verifications", `
			UPDATE student_registration_requests SET completed_at = NOW(), created_user_id = $2 WHERE id = $1
		`, req1, user1)

		// Two different registration requests can hold active OTPs for the same email concurrently
		otp1 := "90000000-0000-0000-0000-000000000001"
		otp2 := "90000000-0000-0000-0000-000000000002"
		otp3 := "90000000-0000-0000-0000-000000000003"
		if _, err := tx.Exec(ctx, `
			INSERT INTO email_verifications (id, registration_request_id, email, purpose, otp_hash, created_at, expires_at) VALUES
			($1, $3, 'alice@gmail.com', 'PRIMARY_EMAIL_VERIFICATION', 'hash-1', NOW() - INTERVAL '10 minutes', NOW() - INTERVAL '5 minutes'),
			($2, $4, 'alice@gmail.com', 'PRIMARY_EMAIL_VERIFICATION', 'hash-2', NOW(), NOW() + INTERVAL '5 minutes')
		`, otp1, otp2, req1, req2); err != nil {
			t.Fatalf("expected separate registration requests to hold concurrent OTPs for same email: %v", err)
		}

		// Same registration request + purpose cannot hold two active OTPs simultaneously
		execExpectPgError(t, ctx, tx, "23505", "uq_email_verifications_active_reg_otp", `
			INSERT INTO email_verifications (id, registration_request_id, email, purpose, otp_hash, expires_at)
			VALUES ($1, $2, 'alice@gmail.com', 'PRIMARY_EMAIL_VERIFICATION', 'hash-dup', NOW() + INTERVAL '5 minutes')
		`, otp3, req1)

		// Explicitly invalidating an expired outstanding OTP allows issuing a replacement
		if _, err := tx.Exec(ctx, `
			UPDATE email_verifications SET invalidated_at = NOW() WHERE id = $1
		`, otp1); err != nil {
			t.Fatalf("invalidate expired otp1: %v", err)
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO email_verifications (id, registration_request_id, email, purpose, otp_hash, expires_at)
			VALUES ($1, $2, 'alice@gmail.com', 'PRIMARY_EMAIL_VERIFICATION', 'hash-3', NOW() + INTERVAL '5 minutes')
		`, otp3, req1); err != nil {
			t.Fatalf("insert replacement otp3: %v", err)
		}

		// Exhaustion rule: attempts = 5 without invalidated_at rejected; with invalidated_at succeeds
		execExpectPgError(t, ctx, tx, "23514", "chk_email_verifications_exhausted_invalidated", `
			UPDATE email_verifications SET attempts = 5 WHERE id = $1
		`, otp3)
		if _, err := tx.Exec(ctx, `
			UPDATE email_verifications SET attempts = 5, invalidated_at = NOW() WHERE id = $1
		`, otp3); err != nil {
			t.Fatalf("exhaust and invalidate otp3: %v", err)
		}

		// Actor association: PASSWORD_RESET requires user_id; user-scoped partial unique index blocks duplicates
		execExpectPgError(t, ctx, tx, "23514", "chk_email_verifications_actor_association", `
			INSERT INTO email_verifications (id, registration_request_id, email, purpose, otp_hash, expires_at)
			VALUES ('90000000-0000-0000-0000-000000000004', $1, 'alice@gmail.com', 'PASSWORD_RESET', 'hash-pr', NOW() + INTERVAL '5 minutes')
		`, req1)
		if _, err := tx.Exec(ctx, `
			INSERT INTO users (id, home_college_id, account_type) VALUES ($1, NULL, 'PLATFORM_ADMIN')
		`, adminUser); err != nil {
			t.Fatalf("insert platform admin: %v", err)
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO email_verifications (id, user_id, email, purpose, otp_hash, expires_at)
			VALUES ('90000000-0000-0000-0000-000000000005', $1, 'admin@campushub.io', 'PASSWORD_RESET', 'hash-u1', NOW() + INTERVAL '5 minutes')
		`, adminUser); err != nil {
			t.Fatalf("insert user-scoped password reset otp: %v", err)
		}
		execExpectPgError(t, ctx, tx, "23505", "uq_email_verifications_active_user_otp", `
			INSERT INTO email_verifications (id, user_id, email, purpose, otp_hash, expires_at)
			VALUES ('90000000-0000-0000-0000-000000000006', $1, 'admin@campushub.io', 'PASSWORD_RESET', 'hash-u2', NOW() + INTERVAL '5 minutes')
		`, adminUser)
	})

	t.Run("completion trigger, single-user uniqueness, and college transfer compatibility", func(t *testing.T) {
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
			_, _ = tx.Exec(cleanCtx, "DELETE FROM email_verifications WHERE registration_request_id IN ($1, $2)", req1, req2)
			_, _ = tx.Exec(cleanCtx, "DELETE FROM student_registration_requests WHERE id IN ($1, $2)", req1, req2)
			_, _ = tx.Exec(cleanCtx, "DELETE FROM student_profiles WHERE user_id = $1", user1)
			_, _ = tx.Exec(cleanCtx, "DELETE FROM user_profiles WHERE user_id = $1", user1)
			_, _ = tx.Exec(cleanCtx, "DELETE FROM user_emails WHERE user_id = $1", user1)
			_, _ = tx.Exec(cleanCtx, "DELETE FROM user_credentials WHERE user_id = $1", user1)
			_, _ = tx.Exec(cleanCtx, "DELETE FROM users WHERE id = $1", user1)
			_, _ = tx.Exec(cleanCtx, "DELETE FROM departments WHERE id IN ($1, $2)", deptA, deptB)
			_, _ = tx.Exec(cleanCtx, "DELETE FROM colleges WHERE id IN ($1, $2)", collegeA, collegeB)
			_ = tx.Commit(cleanCtx)
		})

		// Seed colleges, departments, and verified pending requests
		tx1, err := pool.Begin(ctx)
		if err != nil {
			t.Fatalf("begin tx1: %v", err)
		}
		if _, err := tx1.Exec(ctx, `
			INSERT INTO colleges (id, name, code, domain, status) VALUES
			($1, 'Alpha Institute', 'AIT', 'ait.edu', 'ACTIVE'),
			($2, 'Beta Institute', 'BIT', 'bit.edu', 'ACTIVE')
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
			INSERT INTO student_registration_requests (
				id, token_hash, college_id, department_id, primary_email, college_email,
				student_id, full_name, phone_number, programme, admission_year, expected_graduation_year,
				primary_verified_at, college_verified_at, expires_at
			) VALUES
			($1, 'tok-c1', $3, $5, 'bob@gmail.com', 'bob@ait.edu', 'CS-99', 'Bob', '9999999999', 'BTech', 2024, 2028, NOW(), NOW(), NOW() + INTERVAL '24 hours'),
			($2, 'tok-c2', $4, $6, 'bob2@gmail.com', 'bob@bit.edu', 'CS-98', 'Bob', '9999999999', 'BTech', 2024, 2028, NOW(), NOW(), NOW() + INTERVAL '24 hours')
		`, req1, req2, collegeA, collegeB, deptA, deptB); err != nil {
			_ = tx1.Rollback(ctx)
			t.Fatalf("seed verified requests: %v", err)
		}

		// Create user1 under College A with credentials, emails, and profiles
		if _, err := tx1.Exec(ctx, `
			INSERT INTO users (id, home_college_id, account_type, status) VALUES ($1, $2, 'STUDENT', 'ACTIVE')
		`, user1, collegeA); err != nil {
			_ = tx1.Rollback(ctx)
			t.Fatalf("insert user: %v", err)
		}
		if _, err := tx1.Exec(ctx, `
			INSERT INTO user_credentials (user_id, password_hash) VALUES ($1, '$argon2id$v=19$m=65536,t=3,p=2$salt$hash')
		`, user1); err != nil {
			_ = tx1.Rollback(ctx)
			t.Fatalf("insert user_credentials: %v", err)
		}
		if _, err := tx1.Exec(ctx, `
			INSERT INTO user_emails (id, user_id, email, is_primary, is_college_email, is_verified, verified_at) VALUES
			('e2000000-0000-0000-0000-000000000001', $1, 'bob@gmail.com', TRUE, FALSE, TRUE, NOW()),
			('e2000000-0000-0000-0000-000000000002', $1, 'bob@ait.edu', FALSE, TRUE, TRUE, NOW())
		`, user1); err != nil {
			_ = tx1.Rollback(ctx)
			t.Fatalf("insert user_emails: %v", err)
		}
		if _, err := tx1.Exec(ctx, `
			INSERT INTO user_profiles (user_id, full_name, phone_number) VALUES ($1, 'Bob', '9999999999')
		`, user1); err != nil {
			_ = tx1.Rollback(ctx)
			t.Fatalf("insert user_profiles: %v", err)
		}
		if _, err := tx1.Exec(ctx, `
			INSERT INTO student_profiles (user_id, college_id, student_id, department_id, programme, admission_year, expected_graduation_year)
			VALUES ($1, $2, 'CS-99', $3, 'BTech', 2024, 2028)
		`, user1, collegeA, deptA); err != nil {
			_ = tx1.Rollback(ctx)
			t.Fatalf("insert student_profiles: %v", err)
		}

		// Trigger rejects linking req2 (College B) to user1 (College A)
		execExpectPgError(t, ctx, tx1, "23514", "chk_student_reg_requests_created_user_college", `
			UPDATE student_registration_requests SET completed_at = NOW(), created_user_id = $2 WHERE id = $1
		`, req2, user1)

		// Completing req1 (College A) with user1 (College A) succeeds
		if _, err := tx1.Exec(ctx, `
			UPDATE student_registration_requests SET completed_at = NOW(), created_user_id = $2 WHERE id = $1
		`, req1, user1); err != nil {
			_ = tx1.Rollback(ctx)
			t.Fatalf("complete req1: %v", err)
		}
		if err := tx1.Commit(ctx); err != nil {
			t.Fatalf("commit tx1: %v", err)
		}

		// Another request cannot also claim user1 (even if college matched)
		tx2, err := pool.Begin(ctx)
		if err != nil {
			t.Fatalf("begin tx2: %v", err)
		}
		defer func() { _ = tx2.Rollback(ctx) }()
		execExpectPgError(t, ctx, tx2, "23505", "uq_student_reg_requests_created_user_id", `
			UPDATE student_registration_requests SET college_id = $2, department_id = $3, completed_at = NOW(), created_user_id = $4 WHERE id = $1
		`, req2, collegeA, deptA, user1)

		// Future college transfer of user1 from College A to College B succeeds without blocked historical req1
		if _, err := tx2.Exec(ctx, `
			UPDATE users SET home_college_id = $2 WHERE id = $1
		`, user1, collegeB); err != nil {
			t.Fatalf("transfer users.home_college_id: %v", err)
		}
		if _, err := tx2.Exec(ctx, `
			UPDATE student_profiles SET college_id = $2, department_id = $3 WHERE user_id = $1
		`, user1, collegeB, deptB); err != nil {
			t.Fatalf("transfer student_profiles: %v", err)
		}
		if err := tx2.Commit(ctx); err != nil {
			t.Fatalf("expected college transfer commit with completed req1 history to succeed: %v", err)
		}
	})
}