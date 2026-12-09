# CampusHub — Core Database Schema
**Consolidated review draft | PostgreSQL | Version 1.0**

## 1. Identity & Access Management

### 1.1 `colleges`

| Column | Type | Constraints |
|---|---|---|
| id | UUID | PK |
| name | VARCHAR(200) | NOT NULL, UNIQUE |
| code | VARCHAR(30) | NOT NULL, UNIQUE |
| domain | VARCHAR(255) | NOT NULL, UNIQUE |
| status | VARCHAR(30) | NOT NULL |
| academic_year_start_month | SMALLINT | NOT NULL, DEFAULT 1 |
| created_at | TIMESTAMPTZ | NOT NULL |
| updated_at | TIMESTAMPTZ | NOT NULL |

Constraints:
- `status IN ('PENDING_VERIFICATION', 'ACTIVE', 'INACTIVE')`
- `academic_year_start_month BETWEEN 1 AND 12`
- Name, code and domain are normalized before uniqueness checks.
- Domain is lowercase and globally unique.
- Only Platform Admins can activate colleges and change the official domain after activation.

### 1.2 `users`

| Column | Type | Constraints |
|---|---|---|
| id | UUID | PK |
| home_college_id | UUID | FK → colleges, NULL only for Platform Admin |
| account_type | VARCHAR(30) | NOT NULL |
| status | VARCHAR(20) | NOT NULL, DEFAULT 'ACTIVE' |
| created_at | TIMESTAMPTZ | NOT NULL |
| updated_at | TIMESTAMPTZ | NOT NULL |

Allowed account types:
- `STUDENT`
- `FACULTY`
- `COLLEGE_ADMIN`
- `PLATFORM_ADMIN`

Allowed statuses:
- `ACTIVE`
- `DEACTIVATED`

Rules:
- Students, faculty and college admins require a home college.
- Platform Admins can have no home college.
- Account type and profile consistency are enforced through application validation and deferred database constraint triggers.
- Account type is not the same as an administrative role.

### 1.3 `user_emails`

| Column | Type | Constraints |
|---|---|---|
| id | UUID | PK |
| user_id | UUID | FK → users, NOT NULL |
| email | VARCHAR(255) | NOT NULL, UNIQUE |
| is_primary | BOOLEAN | NOT NULL, DEFAULT FALSE |
| is_college_email | BOOLEAN | NOT NULL, DEFAULT FALSE |
| is_verified | BOOLEAN | NOT NULL, DEFAULT FALSE |
| verified_at | TIMESTAMPTZ | NULL |
| created_at | TIMESTAMPTZ | NOT NULL |
| updated_at | TIMESTAMPTZ | NOT NULL |

Constraints:
- Globally unique normalized email.
- At most one primary email per user.
- At most one college email per user.
- An email may serve both purposes.
- `is_verified = TRUE` requires `verified_at IS NOT NULL`.
- Unverified emails must have `verified_at IS NULL`.

Partial unique indexes:
- `UNIQUE(user_id) WHERE is_primary = TRUE`
- `UNIQUE(user_id) WHERE is_college_email = TRUE`

### 1.4 `user_profiles`

| Column | Type | Constraints |
|---|---|---|
| user_id | UUID | PK, FK → users |
| full_name | VARCHAR(150) | NOT NULL |
| phone_number | VARCHAR(20) | NOT NULL |
| date_of_birth | DATE | NULL |
| profile_picture_url | TEXT | NULL |
| created_at | TIMESTAMPTZ | NOT NULL |
| updated_at | TIMESTAMPTZ | NOT NULL |

### 1.5 `departments`

| Column | Type | Constraints |
|---|---|---|
| id | UUID | PK |
| college_id | UUID | FK → colleges, NOT NULL |
| name | VARCHAR(150) | NOT NULL |
| code | VARCHAR(30) | NOT NULL |
| is_active | BOOLEAN | NOT NULL, DEFAULT TRUE |
| created_at | TIMESTAMPTZ | NOT NULL |

Constraints:
- `UNIQUE(college_id, name)`
- `UNIQUE(college_id, code)`
- `UNIQUE(id, college_id)` to support composite foreign keys.

Departments are deactivated rather than physically deleted when historical records reference them.

### 1.6 `student_profiles`

| Column | Type | Constraints |
|---|---|---|
| user_id | UUID | PK |
| college_id | UUID | FK → colleges, NOT NULL |
| student_id | VARCHAR(50) | NOT NULL |
| department_id | UUID | NOT NULL |
| programme | VARCHAR(50) | NOT NULL |
| admission_year | SMALLINT | NOT NULL |
| expected_graduation_year | SMALLINT | NOT NULL |
| section | VARCHAR(20) | NULL |
| academic_year_override | SMALLINT | NULL |
| created_at | TIMESTAMPTZ | NOT NULL |
| updated_at | TIMESTAMPTZ | NOT NULL |

Foreign keys:
- `user_id → users(id)`
- `(user_id, college_id) → users(id, home_college_id)`
- `(department_id, college_id) → departments(id, college_id)`

Constraints:
- `UNIQUE(college_id, student_id)`
- `admission_year <= expected_graduation_year`
- Student ID remains reserved even after account deactivation.

### 1.7 `faculty_profiles`

| Column | Type | Constraints |
|---|---|---|
| user_id | UUID | PK |
| college_id | UUID | FK → colleges, NOT NULL |
| employee_id | VARCHAR(50) | NULL |
| department_id | UUID | NOT NULL |
| designation | VARCHAR(50) | NOT NULL |
| created_at | TIMESTAMPTZ | NOT NULL |
| updated_at | TIMESTAMPTZ | NOT NULL |

Foreign keys:
- `(user_id, college_id) → users(id, home_college_id)`
- `(department_id, college_id) → departments(id, college_id)`

Constraint:
- Unique `(college_id, employee_id)` when `employee_id IS NOT NULL`.

### 1.8 `department_hod_assignments`

| Column | Type | Constraints |
|---|---|---|
| id | UUID | PK |
| department_id | UUID | FK → departments |
| faculty_user_id | UUID | FK → users |
| assigned_by | UUID | FK → users |
| assigned_at | TIMESTAMPTZ | NOT NULL |
| ended_at | TIMESTAMPTZ | NULL |

Partial unique index:
- One active HOD per department: `UNIQUE(department_id) WHERE ended_at IS NULL`.

The assigned faculty member must belong to the same department and college. Assignment history is retained.

### 1.9 `system_roles`

| Column | Type | Constraints |
|---|---|---|
| id | UUID | PK |
| name | VARCHAR(50) | UNIQUE, NOT NULL |
| description | TEXT | NULL |
| created_at | TIMESTAMPTZ | NOT NULL |

### 1.10 `permissions`

| Column | Type | Constraints |
|---|---|---|
| id | UUID | PK |
| name | VARCHAR(100) | UNIQUE, NOT NULL |
| description | TEXT | NULL |

### 1.11 `role_permissions`

| Column | Type | Constraints |
|---|---|---|
| role_id | UUID | FK → system_roles |
| permission_id | UUID | FK → permissions |

Composite primary key: `(role_id, permission_id)`.

### 1.12 `user_system_roles`

| Column | Type | Constraints |
|---|---|---|
| id | UUID | PK |
| user_id | UUID | FK → users |
| role_id | UUID | FK → system_roles |
| college_id | UUID | Nullable FK → colleges |
| assigned_by | UUID | FK → users |
| assigned_at | TIMESTAMPTZ | NOT NULL |
| revoked_by | UUID | Nullable FK → users |
| revoked_at | TIMESTAMPTZ | NULL |

Rules:
- `PLATFORM_ADMIN` must have `college_id = NULL`.
- College-scoped roles must have a non-NULL `college_id`.
- One active assignment per user, role and college.
- Revoked assignments remain in history.
- Partial unique index on `(user_id, role_id, college_id)` for active assignments.

### 1.13 `email_verifications`

| Column | Type | Constraints |
|---|---|---|
| id | UUID | PK |
| user_id | UUID | Nullable FK → users |
| registration_request_id | UUID | Nullable FK → student_registration_requests |
| email | VARCHAR(255) | NOT NULL |
| purpose | VARCHAR(30) | NOT NULL |
| otp_hash | VARCHAR(255) | NOT NULL |
| expires_at | TIMESTAMPTZ | NOT NULL |
| verified_at | TIMESTAMPTZ | NULL |
| invalidated_at | TIMESTAMPTZ | NULL |
| attempts | SMALLINT | NOT NULL, DEFAULT 0 |
| created_at | TIMESTAMPTZ | NOT NULL |

Allowed purposes:
- `PRIMARY_EMAIL_VERIFICATION`
- `COLLEGE_EMAIL_VERIFICATION`
- `PASSWORD_RESET`
- `EMAIL_CHANGE`

Constraints & partial unique indexes:
- `email = LOWER(BTRIM(email)) AND email <> ''`
- `attempts BETWEEN 0 AND 5`; reaching five failed attempts explicitly sets `invalidated_at`.
- `NOT (verified_at IS NOT NULL AND invalidated_at IS NOT NULL)`
- `PASSWORD_RESET` and `EMAIL_CHANGE` require `user_id IS NOT NULL AND registration_request_id IS NULL`.
- `PRIMARY_EMAIL_VERIFICATION` and `COLLEGE_EMAIL_VERIFICATION` require either (`user_id IS NULL AND registration_request_id IS NOT NULL`) or (`user_id IS NOT NULL AND registration_request_id IS NULL`).
- Pre-registration OTP uniqueness: `UNIQUE(registration_request_id, purpose) WHERE registration_request_id IS NOT NULL AND verified_at IS NULL AND invalidated_at IS NULL`.
- User-scoped OTP uniqueness: `UNIQUE(user_id, purpose) WHERE user_id IS NOT NULL AND verified_at IS NULL AND invalidated_at IS NULL`.

Security rules:
- Six-digit OTP.
- Five-minute expiry.
- Maximum five attempts (enforced atomically).
- Sixty-second resend cooldown.
- Single-use OTP.
- Only the HMAC-SHA256 hash (using a server-side secret) is stored.
- Rate limiting by email and IP; email-wide cooldown and rolling-window checks are serialized using PostgreSQL transaction-level advisory locks keyed by normalized email and purpose.
- Older outstanding OTPs for the same scope (`registration_request_id` or `user_id`) and purpose (including expired ones) are invalidated when a replacement OTP is issued, without invalidating OTPs belonging to other registration requests.

### 1.14 `sessions`

| Column | Type | Constraints |
|---|---|---|
| id | UUID | PK |
| user_id | UUID | FK → users, NOT NULL |
| refresh_token_hash | VARCHAR(255) | NOT NULL |
| device_name | VARCHAR(150) | NULL |
| ip_address | INET | NULL |
| user_agent | TEXT | NULL |
| last_used_at | TIMESTAMPTZ | NOT NULL |
| expires_at | TIMESTAMPTZ | NOT NULL |
| revoked_at | TIMESTAMPTZ | NULL |
| created_at | TIMESTAMPTZ | NOT NULL |

Session rules:
- Access JWT: 15-minute expiry.
- Rotating opaque refresh token.
- Seven-day idle timeout.
- Thirty-day maximum session lifetime.
- Redis for active session lookups; PostgreSQL for durable session records.
- Logout revokes the current session.
- Password reset and account deactivation revoke all active sessions.

### 1.15 `user_credentials`

| Column | Type | Constraints |
|---|---|---|
| user_id | UUID | PK, FK → users |
| password_hash | TEXT | NOT NULL |
| password_updated_at | TIMESTAMPTZ | NOT NULL |
| created_at | TIMESTAMPTZ | NOT NULL |
| updated_at | TIMESTAMPTZ | NOT NULL |

Rules:
- Stores Argon2id PHC-encoded password hashes separately from `users`.
- Plaintext passwords are never stored.
- `ON DELETE RESTRICT` preserves account integrity.

### 1.16 `student_registration_requests`

| Column | Type | Constraints |
|---|---|---|
| id | UUID | PK |
| token_hash | VARCHAR(255) | NOT NULL, UNIQUE |
| college_id | UUID | FK → colleges, NOT NULL |
| department_id | UUID | NOT NULL |
| primary_email | VARCHAR(255) | NOT NULL |
| college_email | VARCHAR(255) | NOT NULL |
| student_id | VARCHAR(50) | NOT NULL |
| full_name | VARCHAR(150) | NOT NULL |
| phone_number | VARCHAR(20) | NOT NULL |
| date_of_birth | DATE | NULL |
| programme | VARCHAR(50) | NOT NULL |
| admission_year | SMALLINT | NOT NULL |
| expected_graduation_year | SMALLINT | NOT NULL |
| section | VARCHAR(20) | NULL |
| primary_verified_at | TIMESTAMPTZ | NULL |
| college_verified_at | TIMESTAMPTZ | NULL |
| expires_at | TIMESTAMPTZ | NOT NULL |
| completed_at | TIMESTAMPTZ | NULL |
| created_user_id | UUID | Nullable FK → users |
| created_at | TIMESTAMPTZ | NOT NULL |
| updated_at | TIMESTAMPTZ | NOT NULL |

Foreign keys:
- `college_id → colleges(id)` (`ON DELETE RESTRICT`)
- `(department_id, college_id) → departments(id, college_id)` (`ON DELETE RESTRICT`)
- `created_user_id → users(id)` (`ON DELETE RESTRICT`)

Constraints & rules:
- Only the hash of the cryptographically random opaque registration token is stored (`UNIQUE(token_hash)`).
- `(primary_email)` and `(college_email)` are normalized lowercase and non-blank.
- `admission_year <= expected_graduation_year`.
- `college_verified_at IS NULL OR primary_verified_at IS NOT NULL` (enforces primary-before-college verification order).
- `completed_at IS NULL OR (primary_verified_at IS NOT NULL AND college_verified_at IS NOT NULL)`.
- `(completed_at IS NULL AND created_user_id IS NULL) OR (completed_at IS NOT NULL AND created_user_id IS NOT NULL)`.
- Partial unique index `UNIQUE(created_user_id) WHERE created_user_id IS NOT NULL` ensures one user cannot link to multiple completed requests.
- A database trigger validates on completion that `users.home_college_id` matches `student_registration_requests.college_id` without blocking future college transfers.
- Twenty-four-hour expiry from initiation; expired uncompleted requests and their pre-registration `email_verifications` rows may be purged after a seven-day retention window (deleting child OTP records before parent requests). Completed registration requests are retained.

---

## 2. Club Management

### 2.1 `clubs`

| Column | Type | Constraints |
|---|---|---|
| id | UUID | PK |
| college_id | UUID | FK → colleges |
| name | VARCHAR(150) | NOT NULL |
| description | TEXT | NULL |
| logo_url | TEXT | NULL |
| banner_url | TEXT | NULL |
| code | VARCHAR(30) | NULL |
| membership_mode | VARCHAR(30) | NOT NULL |
| status | VARCHAR(30) | NOT NULL |
| created_by | UUID | FK → users |
| approved_by | UUID | Nullable FK → users |
| approved_at | TIMESTAMPTZ | NULL |
| created_at | TIMESTAMPTZ | NOT NULL |
| updated_at | TIMESTAMPTZ | NOT NULL |

Allowed membership modes:
- `OPEN`
- `APPROVAL_REQUIRED`
- `INVITATION_ONLY`

Allowed statuses:
- `PENDING_APPROVAL`
- `ACTIVE`
- `REJECTED`
- `INACTIVE`

Constraints:
- `UNIQUE(college_id, name)`
- `UNIQUE(college_id, code)`; NULL codes are allowed.
- A club belongs to exactly one college.
- Club creator who submitted a club request becomes its initial Club Admin upon approval.
- College Admin-created clubs can designate an initial Club Admin.

### 2.2 `club_memberships`

| Column | Type | Constraints |
|---|---|---|
| id | UUID | PK |
| club_id | UUID | FK → clubs |
| user_id | UUID | FK → users |
| status | VARCHAR(20) | NOT NULL |
| requested_at | TIMESTAMPTZ | NOT NULL |
| reviewed_by | UUID | Nullable FK → users |
| reviewed_at | TIMESTAMPTZ | NULL |
| joined_at | TIMESTAMPTZ | NULL |
| ended_at | TIMESTAMPTZ | NULL |
| ended_by | UUID | Nullable FK → users |
| end_reason | TEXT | NULL |
| created_at | TIMESTAMPTZ | NOT NULL |

Allowed statuses:
- `PENDING`
- `ACTIVE`
- `REJECTED`
- `LEFT`
- `REMOVED`

Rules:
- One current pending or active membership per user and club.
- Rejoining creates a new membership record.
- Membership history is retained.
- Removal requires a reason.
- Leaving or removal ends active club positions and revokes club roles in the same transaction.

### 2.3 `club_invitations`

| Column | Type | Constraints |
|---|---|---|
| id | UUID | PK |
| club_id | UUID | FK → clubs |
| user_id | UUID | FK → users |
| invited_by | UUID | FK → users |
| status | VARCHAR(20) | NOT NULL |
| expires_at | TIMESTAMPTZ | NOT NULL |
| responded_at | TIMESTAMPTZ | NULL |
| created_at | TIMESTAMPTZ | NOT NULL |

Allowed statuses:
- `PENDING`
- `ACCEPTED`
- `DECLINED`
- `EXPIRED`
- `REVOKED`

Acceptance creates an active club membership.

### 2.4 `club_positions`

| Column | Type | Constraints |
|---|---|---|
| id | UUID | PK |
| club_id | UUID | FK → clubs |
| name | VARCHAR(100) | NOT NULL |
| description | TEXT | NULL |
| is_active | BOOLEAN | NOT NULL, DEFAULT TRUE |
| created_at | TIMESTAMPTZ | NOT NULL |
| updated_at | TIMESTAMPTZ | NOT NULL |

Constraints:
- Position names unique within a club.
- Multiple members can hold the same position.
- One member can hold multiple positions.
- Positions can be deactivated without deleting assignment history.

### 2.5 `club_position_assignments`

| Column | Type | Constraints |
|---|---|---|
| id | UUID | PK |
| club_position_id | UUID | FK → club_positions |
| membership_id | UUID | FK → club_memberships |
| assigned_by | UUID | FK → users |
| assigned_at | TIMESTAMPTZ | NOT NULL |
| ended_by | UUID | Nullable FK → users |
| ended_at | TIMESTAMPTZ | NULL |

Only active club members can hold positions. Assignment history is preserved.

### 2.6 `club_roles`

| Column | Type | Constraints |
|---|---|---|
| id | UUID | PK |
| name | VARCHAR(50) | UNIQUE, NOT NULL |
| description | TEXT | NULL |
| created_at | TIMESTAMPTZ | NOT NULL |

Predefined global club-role catalog. Examples:
- `CLUB_ADMIN`
- `MEMBERSHIP_MANAGER`
- `EVENT_MANAGER`
- `CONTENT_MANAGER`

### 2.7 `club_permissions`

| Column | Type | Constraints |
|---|---|---|
| id | UUID | PK |
| name | VARCHAR(100) | UNIQUE, NOT NULL |
| description | TEXT | NULL |

### 2.8 `club_role_permissions`

| Column | Type | Constraints |
|---|---|---|
| role_id | UUID | FK → club_roles |
| permission_id | UUID | FK → club_permissions |

Composite primary key: `(role_id, permission_id)`.

### 2.9 `club_member_roles`

| Column | Type | Constraints |
|---|---|---|
| id | UUID | PK |
| club_id | UUID | FK → clubs |
| user_id | UUID | FK → users |
| role_id | UUID | FK → club_roles |
| assigned_by | UUID | FK → users |
| assigned_at | TIMESTAMPTZ | NOT NULL |
| revoked_by | UUID | Nullable FK → users |
| revoked_at | TIMESTAMPTZ | NULL |

Rules:
- A member can hold multiple club roles.
- Only active club members can hold club roles.
- One active assignment per club, user and role.
- Every active club must have at least one active Club Admin.
- Role transfers must preserve the minimum-admin rule.

---

## 3. Publishing & Events

### 3.1 `event_categories`

| Column | Type | Constraints |
|---|---|---|
| id | UUID | PK |
| college_id | UUID | FK → colleges |
| name | VARCHAR(100) | NOT NULL |
| description | TEXT | NULL |
| is_active | BOOLEAN | NOT NULL, DEFAULT TRUE |
| created_at | TIMESTAMPTZ | NOT NULL |

Constraint: `UNIQUE(college_id, name)`.

Categories are college-managed. Examples: workshop, hackathon, seminar, tech fest, cultural, sports, competition and conference.

### 3.2 `venues`

| Column | Type | Constraints |
|---|---|---|
| id | UUID | PK |
| college_id | UUID | FK → colleges |
| name | VARCHAR(150) | NOT NULL |
| description | TEXT | NULL |
| capacity | INTEGER | NULL |
| location_details | TEXT | NULL |
| is_active | BOOLEAN | NOT NULL, DEFAULT TRUE |
| created_at | TIMESTAMPTZ | NOT NULL |
| updated_at | TIMESTAMPTZ | NOT NULL |

Constraint: `UNIQUE(college_id, name)`.

Inactive venues cannot be selected for new events.

### 3.3 `events`

| Column | Type | Constraints |
|---|---|---|
| id | UUID | PK |
| college_id | UUID | FK → colleges |
| department_id | UUID | Nullable FK → departments |
| club_id | UUID | Nullable FK → clubs |
| category_id | UUID | FK → event_categories |
| created_by | UUID | FK → users |
| title | VARCHAR(200) | NOT NULL |
| description | TEXT | NOT NULL |
| start_at | TIMESTAMPTZ | NOT NULL |
| end_at | TIMESTAMPTZ | NOT NULL |
| venue_id | UUID | Nullable FK → venues |
| visibility | VARCHAR(20) | NOT NULL |
| eligibility | VARCHAR(30) | NOT NULL |
| status | VARCHAR(30) | NOT NULL |
| publish_at | TIMESTAMPTZ | NULL |
| published_at | TIMESTAMPTZ | NULL |
| cancellation_reason | TEXT | NULL |
| created_at | TIMESTAMPTZ | NOT NULL |
| updated_at | TIMESTAMPTZ | NOT NULL |

Allowed visibility:
- `COLLEGE_ONLY`
- `PUBLIC`

Allowed eligibility:
- `ANYONE`
- `HOME_COLLEGE_ONLY`

Allowed statuses:
- `DRAFT`
- `PENDING_APPROVAL`
- `APPROVED`
- `PUBLISHED`
- `REJECTED`
- `CANCELLED`
- `COMPLETED`

Ownership rules:
- College-wide event: `department_id IS NULL AND club_id IS NULL`.
- Department event: `department_id IS NOT NULL AND club_id IS NULL`.
- Club event: `club_id IS NOT NULL AND department_id IS NULL`.
- `college_id` is always populated.
- `end_at > start_at`.
- A multi-day event uses the same `start_at` and `end_at` fields.
- Venue is optional for online events.
- One primary organizer per event in MVP.

Registration configuration and participant records are owned by Registration & Ticketing, not this table.

### 3.4 `event_approvals`

| Column | Type | Constraints |
|---|---|---|
| id | UUID | PK |
| event_id | UUID | FK → events |
| approver_id | UUID | FK → users |
| decision | VARCHAR(20) | NOT NULL |
| comments | TEXT | NULL |
| approval_round | INTEGER | NOT NULL |
| created_at | TIMESTAMPTZ | NOT NULL |

Decision: `APPROVED` or `REJECTED`.

All approval attempts are retained. Department events are approved by the current HOD; club events by a Club Admin. College-wide events do not require additional approval.

### 3.5 `event_updates`

| Column | Type | Constraints |
|---|---|---|
| id | UUID | PK |
| event_id | UUID | FK → events |
| update_type | VARCHAR(50) | NOT NULL |
| summary | TEXT | NOT NULL |
| created_by | UUID | FK → users |
| created_at | TIMESTAMPTZ | NOT NULL |

Used to record significant changes that should appear as updates on the existing event card.

Examples:
- `DATE_CHANGED`
- `TIME_UPDATED`
- `VENUE_CHANGED`
- `REGISTRATION_EXTENDED`
- `IMPORTANT_UPDATE`

Minor typo or formatting corrections do not create feed updates.

### 3.6 `venue_reservations`

| Column | Type | Constraints |
|---|---|---|
| id | UUID | PK |
| event_id | UUID | FK → events |
| venue_id | UUID | FK → venues |
| start_at | TIMESTAMPTZ | NOT NULL |
| end_at | TIMESTAMPTZ | NOT NULL |
| released_at | TIMESTAMPTZ | NULL |
| release_reason | TEXT | NULL |
| created_at | TIMESTAMPTZ | NOT NULL |

Rules:
- A confirmed reservation is created when an event is approved.
- Pending requests are considered provisional conflicts in availability searches.
- First successfully approved event gets the venue.
- PostgreSQL exclusion constraint prevents overlapping active reservations for the same venue.
- Use `tstzrange(start_at, end_at, '[)')` and the `btree_gist` extension for the exclusion constraint.
- Rescheduling must secure the new slot before releasing the old one.
- Cancellation releases the reservation immediately.
- Reservation history is retained.

### 3.7 `tags`

| Column | Type | Constraints |
|---|---|---|
| id | UUID | PK |
| college_id | UUID | FK → colleges |
| name | VARCHAR(80) | NOT NULL |
| normalized_name | VARCHAR(80) | NOT NULL |
| created_by | UUID | FK → users |
| created_at | TIMESTAMPTZ | NOT NULL |

Constraint: `UNIQUE(college_id, normalized_name)`.

### 3.8 `event_tags`

| Column | Type | Constraints |
|---|---|---|
| event_id | UUID | FK → events |
| tag_id | UUID | FK → tags |

Composite primary key: `(event_id, tag_id)`.

### 3.9 `announcements`

| Column | Type | Constraints |
|---|---|---|
| id | UUID | PK |
| college_id | UUID | FK → colleges |
| department_id | UUID | Nullable FK → departments |
| club_id | UUID | Nullable FK → clubs |
| created_by | UUID | FK → users |
| title | VARCHAR(200) | NOT NULL |
| content | TEXT | NOT NULL |
| visibility | VARCHAR(20) | NOT NULL |
| status | VARCHAR(20) | NOT NULL |
| publish_at | TIMESTAMPTZ | NULL |
| published_at | TIMESTAMPTZ | NULL |
| expires_at | TIMESTAMPTZ | NULL |
| withdrawn_at | TIMESTAMPTZ | NULL |
| withdrawn_by | UUID | Nullable FK → users |
| created_at | TIMESTAMPTZ | NOT NULL |
| updated_at | TIMESTAMPTZ | NOT NULL |

Allowed visibility:
- `COLLEGE_ONLY`
- `PUBLIC`

Allowed statuses:
- `DRAFT`
- `SCHEDULED`
- `PUBLISHED`
- `EXPIRED`
- `WITHDRAWN`

Ownership follows the same college, department and club scope rules as events.

Rules:
- Draft and scheduled announcements can be edited.
- Published announcements are immutable.
- Corrections use a replacement announcement.
- Published announcements can be withdrawn.
- Scheduled announcements publish automatically.
- Announcements expire automatically when `expires_at` is reached.
- Historical announcements are retained.

### 3.10 `content_attachments`

| Column | Type | Constraints |
|---|---|---|
| id | UUID | PK |
| event_id | UUID | Nullable FK → events |
| announcement_id | UUID | Nullable FK → announcements |
| file_name | VARCHAR(255) | NOT NULL |
| object_key | TEXT | NOT NULL |
| mime_type | VARCHAR(100) | NOT NULL |
| file_size | BIGINT | NOT NULL |
| uploaded_by | UUID | FK → users |
| created_at | TIMESTAMPTZ | NOT NULL |

Constraint: Exactly one of `event_id` and `announcement_id` must be populated.

File contents are stored in Blob Storage (or Azurite locally), not PostgreSQL.

### 3.11 `outbox_events`

| Column | Type | Constraints |
|---|---|---|
| id | UUID | PK |
| aggregate_type | VARCHAR(100) | NOT NULL |
| aggregate_id | UUID | NOT NULL |
| event_type | VARCHAR(150) | NOT NULL |
| payload | JSONB | NOT NULL |
| occurred_at | TIMESTAMPTZ | NOT NULL |
| published_at | TIMESTAMPTZ | NULL |
| attempts | INTEGER | NOT NULL, DEFAULT 0 |
| next_attempt_at | TIMESTAMPTZ | NULL |
| created_at | TIMESTAMPTZ | NOT NULL |

Shared Core infrastructure for reliably publishing domain events after database transactions.

---

## 4. Attendance & Participation

### 4.1 `attendance_sessions`

| Column | Type | Constraints |
|---|---|---|
| id | UUID | PK |
| event_id | UUID | FK → events, UNIQUE |
| status | VARCHAR(20) | NOT NULL |
| opened_at | TIMESTAMPTZ | NULL |
| closed_at | TIMESTAMPTZ | NULL |
| created_at | TIMESTAMPTZ | NOT NULL |

Allowed statuses:
- `NOT_STARTED`
- `OPEN`
- `CLOSED`

Rules:
- One attendance session per event.
- Authorized organizers can open and close sessions.
- A closed session can be reopened before event finalization.
- Open, close and reopen actions must be auditable.

### 4.2 `attendance_records`

| Column | Type | Constraints |
|---|---|---|
| id | UUID | PK |
| session_id | UUID | FK → attendance_sessions |
| registration_id | UUID | External Registration service identifier |
| user_id | UUID | FK → users |
| status | VARCHAR(20) | NOT NULL |
| method | VARCHAR(20) | NOT NULL |
| marked_by | UUID | Nullable FK → users |
| marked_at | TIMESTAMPTZ | NOT NULL |
| created_at | TIMESTAMPTZ | NOT NULL |
| updated_at | TIMESTAMPTZ | NOT NULL |

Allowed statuses:
- `PRESENT`
- `ABSENT`

Allowed methods:
- `QR_SCAN`
- `MANUAL`
- `SYSTEM`

Constraint:
- `UNIQUE(session_id, registration_id)`

Rules:
- Only registered participants can be marked present.
- No walk-in attendance in MVP.
- QR scans validate tickets through Registration & Ticketing.
- Attendance does not store ticket details.
- Duplicate check-ins are rejected.
- Manual check-in is permitted.
- Absence is assigned automatically after the event ends to participants without a present record.
- Organizers cannot manually mark participants absent.
- Corrections are permitted after event completion.

### 4.3 `attendance_audit_logs`

| Column | Type | Constraints |
|---|---|---|
| id | UUID | PK |
| attendance_record_id | UUID | FK → attendance_records |
| previous_status | VARCHAR(20) | NOT NULL |
| new_status | VARCHAR(20) | NOT NULL |
| reason | TEXT | NOT NULL |
| changed_by | UUID | FK → users |
| created_at | TIMESTAMPTZ | NOT NULL |

Every attendance correction requires a reason and preserves the previous and new status.

---

## 5. Cross-module integrity and implementation rules

### Account and profile consistency
- `STUDENT` requires a student profile.
- `FACULTY` requires a faculty profile.
- Student and faculty accounts must not have conflicting profiles.
- College Admins and Platform Admins do not require student/faculty profiles.
- Enforce through Go validation and deferred PostgreSQL constraint triggers.

### College consistency
- Students and faculty must belong to the same college as their departments.
- Composite foreign keys enforce this.
- College transfers update `users.home_college_id`, the relevant profile `college_id`, and the college email in one transaction.

### Deactivation and transfer
- Self-deactivation is allowed.
- Only Platform Admins can administratively suspend or deactivate another user.
- College Admins cannot deactivate other users.
- Normal account deactivation is soft deactivation.
- Active sessions are revoked.
- Club memberships, positions and roles are ended or revoked.
- Critical leadership responsibilities are temporarily transferred according to the agreed fallback rules.
- Historical records are retained.
- On college transfer, old college-level roles, memberships, positions and other active college associations are inactivated. The user retains the same CampusHub account.

### Authorization
- Backend authorization is mandatory for every protected operation.
- Enforce account status, roles, permissions and college/department/club scope.
- Frontend visibility is not a security boundary.
- Database constraints are the final data-integrity safeguard.

### Event and venue integrity
- Pending event requests are considered during availability searches.
- Confirmed reservations are protected by PostgreSQL exclusion constraints.
- Venue reservation operations are transactional.
- Draft events may be physically deleted.
- Submitted events are retained and managed through approval, rejection, cancellation or completion.
- Event cancellation releases its venue reservation.
- Completed events are transitioned automatically after `end_at`.

### Database and application conventions
- UUID primary keys generated by the Go application.
- Timestamps use `TIMESTAMPTZ` and are stored in UTC.
- Use explicit foreign keys and indexes.
- Use PostgreSQL transactions for multi-table workflows.
- Use partial unique indexes for active assignments and one-active-record rules.
- Use `ON DELETE RESTRICT` for important historical relationships; avoid cascading deletion of historical data.
- Keep Redis as an optimization, not the source of truth.
- Use migrations to evolve the schema.

---

**End of consolidated review draft.**