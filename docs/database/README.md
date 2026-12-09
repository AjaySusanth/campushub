# CampusHub Database Documentation

## Source of Truth vs. Implementation

CampusHub separates long-term design, applied schema state, and verification:

- **Intended Long-Term Design ([`schema-v1.md`](schema-v1.md)):** The approved Core PostgreSQL Schema v1.0 across all functional areas. It is a design reference, not an instruction to create every table upfront.
- **Actual Applied Schema (`backend/migrations/`):** Sequential `golang-migrate` SQL files that define what actually exists in PostgreSQL today.
- **Verification (`backend/internal/database/*_test.go`):** Integration tests executed against an isolated test database to verify migration symmetry, constraints, and triggers.

---

## Incremental Migration Strategy

We introduce tables and constraints only when their corresponding features are built:

| Migration | Status | Included Objects | Notes |
| :--- | :--- | :--- | :--- |
| `000001_init_schema` | Applied | `"uuid-ossp"`, `"citext"` extensions | Installed by Database Foundation (Issue #3). |
| `000002_create_institution_tables` | Applied | `colleges`, `departments` | Includes `LOWER(BTRIM(...))` functional unique indexes and `UNIQUE (id, college_id)` composite FK target. |
| `000003_create_core_identity_tables` | Applied | `users`, `user_emails`, `user_profiles`, `student_profiles`, `faculty_profiles` | Includes composite FKs, `DEFERRABLE INITIALLY DEFERRED` transfer FKs, partial unique indexes, and deferred account-type/profile triggers. |
| `000004_create_registration_and_verification` | Applied | `user_credentials`, `student_registration_requests`, `email_verifications` | Includes Argon2id credential storage, 24h pending registration requests with completion-time college trigger, and scoped OTP partial unique indexes. |

### Intentionally Deferred Section 1 Tables

The following tables from [`schema-v1.md`](schema-v1.md) are **not** migrated yet and will be added when their features are implemented:

- `department_hod_assignments` (HOD assignment feature)
- `system_roles`, `permissions`, `role_permissions`, `user_system_roles` (RBAC & authorization feature)
- `sessions` (Login & refresh-token session management feature)

---

## Local Development & Test Database Setup

Start the local PostgreSQL 16 container from the repository root:

```powershell
docker compose up -d
```

Migrations run automatically on API startup (`backend/cmd/api/main.go`) via `database.RunMigrations` against the database configured by `DB_*` environment variables (defaulting to `campushub`).

### Running Destructive & Constraint Integration Tests Safely

Database integration tests require an isolated test database (`campushub_test`) configured via `TEST_DATABASE_URL`. Tests skip if `TEST_DATABASE_URL` is unset and fail immediately if it resolves to the `campushub` development database.

Create `campushub_test` once inside the Docker container:

```powershell
docker exec -it campushub_postgres psql -U campushub -d campushub -c "CREATE DATABASE campushub_test;"
```

Run the backend test suite with `TEST_DATABASE_URL` set (PowerShell):

```powershell
$env:TEST_DATABASE_URL = "postgres://campushub:campushub_dev_password@localhost:5432/campushub_test?sslmode=disable"
cd backend
go test -count=1 -v ./...
```