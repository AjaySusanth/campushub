-- 1. Password credentials (isolated from users to support future passwordless/SSO accounts)
CREATE TABLE user_credentials (
    user_id UUID PRIMARY KEY,
    password_hash TEXT NOT NULL,
    password_updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_user_credentials_user FOREIGN KEY (user_id)
        REFERENCES users (id) ON DELETE RESTRICT,
    CONSTRAINT chk_user_credentials_password_hash_not_blank CHECK (BTRIM(password_hash) <> '')
);

-- 2. Pending student registration requests (24h expiry, atomic completion)
CREATE TABLE student_registration_requests (
    id UUID PRIMARY KEY,
    token_hash VARCHAR(255) NOT NULL,
    college_id UUID NOT NULL,
    department_id UUID NOT NULL,
    primary_email VARCHAR(255) NOT NULL,
    college_email VARCHAR(255) NOT NULL,
    student_id VARCHAR(50) NOT NULL,
    full_name VARCHAR(150) NOT NULL,
    phone_number VARCHAR(20) NOT NULL,
    date_of_birth DATE NULL,
    programme VARCHAR(50) NOT NULL,
    admission_year SMALLINT NOT NULL,
    expected_graduation_year SMALLINT NOT NULL,
    section VARCHAR(20) NULL,
    primary_verified_at TIMESTAMPTZ NULL,
    college_verified_at TIMESTAMPTZ NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    completed_at TIMESTAMPTZ NULL,
    created_user_id UUID NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_student_reg_requests_college FOREIGN KEY (college_id)
        REFERENCES colleges (id) ON DELETE RESTRICT,
    CONSTRAINT fk_student_reg_requests_department_college FOREIGN KEY (department_id, college_id)
        REFERENCES departments (id, college_id) ON DELETE RESTRICT,
    CONSTRAINT fk_student_reg_requests_created_user FOREIGN KEY (created_user_id)
        REFERENCES users (id) ON DELETE RESTRICT,
    CONSTRAINT uq_student_reg_requests_token_hash UNIQUE (token_hash),
    CONSTRAINT chk_student_reg_requests_token_hash_not_blank CHECK (BTRIM(token_hash) <> ''),
    CONSTRAINT chk_student_reg_requests_primary_email_normalized CHECK (
        primary_email = LOWER(BTRIM(primary_email)) AND primary_email <> ''
    ),
    CONSTRAINT chk_student_reg_requests_college_email_normalized CHECK (
        college_email = LOWER(BTRIM(college_email)) AND college_email <> ''
    ),
    CONSTRAINT chk_student_reg_requests_non_blank_fields CHECK (
        BTRIM(student_id) <> '' AND
        BTRIM(full_name) <> '' AND
        BTRIM(phone_number) <> '' AND
        BTRIM(programme) <> ''
    ),
    CONSTRAINT chk_student_reg_requests_graduation_year CHECK (
        admission_year <= expected_graduation_year
    ),
    CONSTRAINT chk_student_reg_requests_expires_after_created CHECK (
        expires_at > created_at
    ),
    CONSTRAINT chk_student_reg_requests_college_verified_order CHECK (
        college_verified_at IS NULL OR primary_verified_at IS NOT NULL
    ),
    CONSTRAINT chk_student_reg_requests_completion_requires_verifications CHECK (
        completed_at IS NULL OR (primary_verified_at IS NOT NULL AND college_verified_at IS NOT NULL)
    ),
    CONSTRAINT chk_student_reg_requests_completion_consistency CHECK (
        (completed_at IS NULL AND created_user_id IS NULL) OR
        (completed_at IS NOT NULL AND created_user_id IS NOT NULL)
    )
);

CREATE UNIQUE INDEX uq_student_reg_requests_created_user_id
    ON student_registration_requests (created_user_id)
    WHERE created_user_id IS NOT NULL;

CREATE INDEX idx_student_reg_requests_department_college
    ON student_registration_requests (department_id, college_id);

CREATE INDEX idx_student_reg_requests_uncompleted_expiry
    ON student_registration_requests (expires_at)
    WHERE completed_at IS NULL;

-- 3. Completion-time college validation trigger (preserves future college transfers)
CREATE OR REPLACE FUNCTION validate_student_reg_completion_college()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
DECLARE
    v_home_college_id UUID;
BEGIN
    IF NEW.completed_at IS NULL THEN
        RETURN NULL;
    END IF;

    IF TG_OP = 'UPDATE'
       AND OLD.completed_at IS NOT NULL
       AND OLD.created_user_id IS NOT DISTINCT FROM NEW.created_user_id
       AND OLD.college_id IS NOT DISTINCT FROM NEW.college_id THEN
        RETURN NULL;
    END IF;

    SELECT home_college_id
    INTO v_home_college_id
    FROM users
    WHERE id = NEW.created_user_id
    FOR SHARE;

    IF NOT FOUND OR v_home_college_id IS DISTINCT FROM NEW.college_id THEN
        RAISE EXCEPTION 'completed registration request % college_id % must match user % home_college_id %',
            NEW.id, NEW.college_id, NEW.created_user_id, v_home_college_id
            USING ERRCODE = 'check_violation',
                  CONSTRAINT = 'chk_student_reg_requests_created_user_college';
    END IF;

    RETURN NULL;
END;
$$;

CREATE TRIGGER trg_validate_student_reg_completion_college
    AFTER INSERT OR UPDATE OF completed_at, created_user_id, college_id
    ON student_registration_requests
    FOR EACH ROW
    EXECUTE FUNCTION validate_student_reg_completion_college();
-- 4. Email OTP verifications (pre-registration scoped to registration_request_id; post-registration scoped to user_id)
CREATE TABLE email_verifications (
    id UUID PRIMARY KEY,
    user_id UUID NULL,
    registration_request_id UUID NULL,
    email VARCHAR(255) NOT NULL,
    purpose VARCHAR(30) NOT NULL,
    otp_hash VARCHAR(255) NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    verified_at TIMESTAMPTZ NULL,
    invalidated_at TIMESTAMPTZ NULL,
    attempts SMALLINT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_email_verifications_user FOREIGN KEY (user_id)
        REFERENCES users (id) ON DELETE RESTRICT,
    CONSTRAINT fk_email_verifications_registration_request FOREIGN KEY (registration_request_id)
        REFERENCES student_registration_requests (id) ON DELETE RESTRICT,
    CONSTRAINT chk_email_verifications_email_normalized CHECK (
        email = LOWER(BTRIM(email)) AND email <> ''
    ),
    CONSTRAINT chk_email_verifications_purpose CHECK (
        purpose IN ('PRIMARY_EMAIL_VERIFICATION', 'COLLEGE_EMAIL_VERIFICATION', 'PASSWORD_RESET', 'EMAIL_CHANGE')
    ),
    CONSTRAINT chk_email_verifications_otp_hash_not_blank CHECK (BTRIM(otp_hash) <> ''),
    CONSTRAINT chk_email_verifications_attempts CHECK (attempts BETWEEN 0 AND 5),
    CONSTRAINT chk_email_verifications_expires_after_created CHECK (expires_at > created_at),
    CONSTRAINT chk_email_verifications_terminal_state CHECK (
        NOT (verified_at IS NOT NULL AND invalidated_at IS NOT NULL)
    ),
    CONSTRAINT chk_email_verifications_exhausted_invalidated CHECK (
        attempts < 5 OR verified_at IS NOT NULL OR invalidated_at IS NOT NULL
    ),
    CONSTRAINT chk_email_verifications_actor_association CHECK (
        (
            purpose IN ('PASSWORD_RESET', 'EMAIL_CHANGE')
            AND user_id IS NOT NULL
            AND registration_request_id IS NULL
        )
        OR
        (
            purpose IN ('PRIMARY_EMAIL_VERIFICATION', 'COLLEGE_EMAIL_VERIFICATION')
            AND (
                (user_id IS NULL AND registration_request_id IS NOT NULL)
                OR
                (user_id IS NOT NULL AND registration_request_id IS NULL)
            )
        )
    )
);

CREATE UNIQUE INDEX uq_email_verifications_active_reg_otp
    ON email_verifications (registration_request_id, purpose)
    WHERE registration_request_id IS NOT NULL
      AND verified_at IS NULL
      AND invalidated_at IS NULL;

CREATE UNIQUE INDEX uq_email_verifications_active_user_otp
    ON email_verifications (user_id, purpose)
    WHERE user_id IS NOT NULL
      AND verified_at IS NULL
      AND invalidated_at IS NULL;

CREATE INDEX idx_email_verifications_rate_limit
    ON email_verifications (email, purpose, created_at DESC);

CREATE INDEX idx_email_verifications_user_id
    ON email_verifications (user_id)
    WHERE user_id IS NOT NULL;

CREATE INDEX idx_email_verifications_registration_request_id
    ON email_verifications (registration_request_id)
    WHERE registration_request_id IS NOT NULL;