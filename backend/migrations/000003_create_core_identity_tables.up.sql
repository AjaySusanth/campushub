-- 1. Core persistent CampusHub user account
CREATE TABLE users (
    id UUID PRIMARY KEY,
    home_college_id UUID NULL,
    account_type VARCHAR(30) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_users_home_college FOREIGN KEY (home_college_id)
        REFERENCES colleges (id) ON DELETE RESTRICT,
    CONSTRAINT uq_users_id_home_college UNIQUE (id, home_college_id),
    CONSTRAINT chk_users_account_type CHECK (
        account_type IN ('STUDENT', 'FACULTY', 'COLLEGE_ADMIN', 'PLATFORM_ADMIN')
    ),
    CONSTRAINT chk_users_status CHECK (status IN ('ACTIVE', 'DEACTIVATED')),
    CONSTRAINT chk_users_home_college_required CHECK (
        account_type = 'PLATFORM_ADMIN' OR home_college_id IS NOT NULL
    )
);

CREATE INDEX idx_users_home_college_id ON users (home_college_id);

-- 2. User email addresses (global normalized uniqueness + at most one primary/college email)
CREATE TABLE user_emails (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL,
    email VARCHAR(255) NOT NULL,
    is_primary BOOLEAN NOT NULL DEFAULT FALSE,
    is_college_email BOOLEAN NOT NULL DEFAULT FALSE,
    is_verified BOOLEAN NOT NULL DEFAULT FALSE,
    verified_at TIMESTAMPTZ NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_user_emails_user FOREIGN KEY (user_id)
        REFERENCES users (id) ON DELETE RESTRICT,
    CONSTRAINT uq_user_emails_email UNIQUE (email),
    CONSTRAINT chk_user_emails_email_normalized CHECK (
        email = LOWER(BTRIM(email)) AND email <> ''
    ),
    CONSTRAINT chk_user_emails_verification_consistency CHECK (
        (is_verified = TRUE AND verified_at IS NOT NULL) OR
        (is_verified = FALSE AND verified_at IS NULL)
    )
);

CREATE UNIQUE INDEX uq_user_emails_primary_per_user
    ON user_emails (user_id) WHERE is_primary = TRUE;

CREATE UNIQUE INDEX uq_user_emails_college_per_user
    ON user_emails (user_id) WHERE is_college_email = TRUE;

CREATE INDEX idx_user_emails_user_id ON user_emails (user_id);

-- 3. Personal user profile (1:1 with users)
CREATE TABLE user_profiles (
    user_id UUID PRIMARY KEY,
    full_name VARCHAR(150) NOT NULL,
    phone_number VARCHAR(20) NOT NULL,
    date_of_birth DATE NULL,
    profile_picture_url TEXT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_user_profiles_user FOREIGN KEY (user_id)
        REFERENCES users (id) ON DELETE RESTRICT,
    CONSTRAINT chk_user_profiles_full_name_not_blank CHECK (BTRIM(full_name) <> ''),
    CONSTRAINT chk_user_profiles_phone_number_not_blank CHECK (BTRIM(phone_number) <> '')
);

-- 4. Student academic profile
CREATE TABLE student_profiles (
    user_id UUID PRIMARY KEY,
    college_id UUID NOT NULL,
    student_id VARCHAR(50) NOT NULL,
    department_id UUID NOT NULL,
    programme VARCHAR(50) NOT NULL,
    admission_year SMALLINT NOT NULL,
    expected_graduation_year SMALLINT NOT NULL,
    section VARCHAR(20) NULL,
    academic_year_override SMALLINT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_student_profiles_user FOREIGN KEY (user_id)
        REFERENCES users (id) ON DELETE RESTRICT,
    CONSTRAINT fk_student_profiles_college FOREIGN KEY (college_id)
        REFERENCES colleges (id) ON DELETE RESTRICT,
    CONSTRAINT fk_student_profiles_user_home_college FOREIGN KEY (user_id, college_id)
        REFERENCES users (id, home_college_id) ON DELETE RESTRICT DEFERRABLE INITIALLY DEFERRED,
    CONSTRAINT fk_student_profiles_department_college FOREIGN KEY (department_id, college_id)
        REFERENCES departments (id, college_id) ON DELETE RESTRICT,
    CONSTRAINT uq_student_profiles_college_student_id UNIQUE (college_id, student_id),
    CONSTRAINT chk_student_profiles_student_id_not_blank CHECK (BTRIM(student_id) <> ''),
    CONSTRAINT chk_student_profiles_programme_not_blank CHECK (BTRIM(programme) <> ''),
    CONSTRAINT chk_student_profiles_graduation_year CHECK (admission_year <= expected_graduation_year)
);

CREATE INDEX idx_student_profiles_college_department
    ON student_profiles (college_id, department_id);

-- 5. Faculty academic profile
CREATE TABLE faculty_profiles (
    user_id UUID PRIMARY KEY,
    college_id UUID NOT NULL,
    employee_id VARCHAR(50) NULL,
    department_id UUID NOT NULL,
    designation VARCHAR(50) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_faculty_profiles_user FOREIGN KEY (user_id)
        REFERENCES users (id) ON DELETE RESTRICT,
    CONSTRAINT fk_faculty_profiles_college FOREIGN KEY (college_id)
        REFERENCES colleges (id) ON DELETE RESTRICT,
    CONSTRAINT fk_faculty_profiles_user_home_college FOREIGN KEY (user_id, college_id)
        REFERENCES users (id, home_college_id) ON DELETE RESTRICT DEFERRABLE INITIALLY DEFERRED,
    CONSTRAINT fk_faculty_profiles_department_college FOREIGN KEY (department_id, college_id)
        REFERENCES departments (id, college_id) ON DELETE RESTRICT,
    CONSTRAINT chk_faculty_profiles_employee_id_not_blank CHECK (
        employee_id IS NULL OR BTRIM(employee_id) <> ''
    ),
    CONSTRAINT chk_faculty_profiles_designation_not_blank CHECK (BTRIM(designation) <> '')
);

CREATE UNIQUE INDEX uq_faculty_profiles_college_employee_id
    ON faculty_profiles (college_id, employee_id) WHERE employee_id IS NOT NULL;

CREATE INDEX idx_faculty_profiles_college_department
    ON faculty_profiles (college_id, department_id);

-- 6. Deferred account-type <-> profile consistency triggers
CREATE OR REPLACE FUNCTION assert_user_profile_consistency(target_user_id UUID)
RETURNS VOID
LANGUAGE plpgsql
AS $$
DECLARE
    v_account_type VARCHAR(30);
    v_has_student BOOLEAN;
    v_has_faculty BOOLEAN;
BEGIN
    SELECT account_type
    INTO v_account_type
    FROM users
    WHERE id = target_user_id
    FOR SHARE;

    IF NOT FOUND THEN
        RETURN;
    END IF;

    SELECT EXISTS (SELECT 1 FROM student_profiles WHERE user_id = target_user_id) INTO v_has_student;
    SELECT EXISTS (SELECT 1 FROM faculty_profiles WHERE user_id = target_user_id) INTO v_has_faculty;

    IF v_account_type = 'STUDENT' THEN
        IF NOT v_has_student OR v_has_faculty THEN
            RAISE EXCEPTION 'STUDENT user % must have a student_profile and no faculty_profile', target_user_id
                USING ERRCODE = 'check_violation',
                      CONSTRAINT = 'chk_user_student_profile_consistency';
        END IF;
    ELSIF v_account_type = 'FACULTY' THEN
        IF NOT v_has_faculty OR v_has_student THEN
            RAISE EXCEPTION 'FACULTY user % must have a faculty_profile and no student_profile', target_user_id
                USING ERRCODE = 'check_violation',
                      CONSTRAINT = 'chk_user_faculty_profile_consistency';
        END IF;
    ELSIF v_account_type IN ('COLLEGE_ADMIN', 'PLATFORM_ADMIN') THEN
        IF v_has_student OR v_has_faculty THEN
            RAISE EXCEPTION '% user % must not have student_profiles or faculty_profiles', v_account_type, target_user_id
                USING ERRCODE = 'check_violation',
                      CONSTRAINT = 'chk_user_admin_profile_consistency';
        END IF;
    END IF;
END;
$$;

CREATE OR REPLACE FUNCTION trg_enforce_user_profile_consistency()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
BEGIN
    IF TG_TABLE_NAME = 'users' THEN
        PERFORM assert_user_profile_consistency(NEW.id);
    ELSE
        IF TG_OP = 'DELETE' THEN
            PERFORM assert_user_profile_consistency(OLD.user_id);
        ELSIF TG_OP = 'UPDATE' AND OLD.user_id IS DISTINCT FROM NEW.user_id THEN
            PERFORM assert_user_profile_consistency(OLD.user_id);
            PERFORM assert_user_profile_consistency(NEW.user_id);
        ELSE
            PERFORM assert_user_profile_consistency(NEW.user_id);
        END IF;
    END IF;
    RETURN NULL;
END;
$$;

CREATE CONSTRAINT TRIGGER ctrg_users_profile_consistency
    AFTER INSERT OR UPDATE OF account_type ON users
    DEFERRABLE INITIALLY DEFERRED
    FOR EACH ROW
    EXECUTE FUNCTION trg_enforce_user_profile_consistency();

CREATE CONSTRAINT TRIGGER ctrg_student_profiles_consistency
    AFTER INSERT OR UPDATE OF user_id OR DELETE ON student_profiles
    DEFERRABLE INITIALLY DEFERRED
    FOR EACH ROW
    EXECUTE FUNCTION trg_enforce_user_profile_consistency();

CREATE CONSTRAINT TRIGGER ctrg_faculty_profiles_consistency
    AFTER INSERT OR UPDATE OF user_id OR DELETE ON faculty_profiles
    DEFERRABLE INITIALLY DEFERRED
    FOR EACH ROW
    EXECUTE FUNCTION trg_enforce_user_profile_consistency();