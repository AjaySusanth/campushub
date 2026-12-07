CREATE TABLE colleges (
    id UUID PRIMARY KEY,
    name VARCHAR(200) NOT NULL,
    code VARCHAR(30) NOT NULL,
    domain VARCHAR(255) NOT NULL,
    status VARCHAR(30) NOT NULL,
    academic_year_start_month SMALLINT NOT NULL DEFAULT 1,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT uq_colleges_name UNIQUE (name),
    CONSTRAINT uq_colleges_code UNIQUE (code),
    CONSTRAINT uq_colleges_domain UNIQUE (domain),
    CONSTRAINT chk_colleges_name_not_blank CHECK (BTRIM(name) <> ''),
    CONSTRAINT chk_colleges_code_not_blank CHECK (BTRIM(code) <> ''),
    CONSTRAINT chk_colleges_domain_normalized CHECK (domain = LOWER(BTRIM(domain)) AND domain <> ''),
    CONSTRAINT chk_colleges_status CHECK (status IN ('PENDING_VERIFICATION', 'ACTIVE', 'INACTIVE')),
    CONSTRAINT chk_colleges_academic_year_start_month CHECK (academic_year_start_month BETWEEN 1 AND 12)
);

CREATE UNIQUE INDEX uq_colleges_normalized_name
    ON colleges (LOWER(BTRIM(name)));

CREATE UNIQUE INDEX uq_colleges_normalized_code
    ON colleges (LOWER(BTRIM(code)));

CREATE TABLE departments (
    id UUID PRIMARY KEY,
    college_id UUID NOT NULL,
    name VARCHAR(150) NOT NULL,
    code VARCHAR(30) NOT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT fk_departments_college FOREIGN KEY (college_id)
        REFERENCES colleges (id) ON DELETE RESTRICT,
    CONSTRAINT uq_departments_college_name UNIQUE (college_id, name),
    CONSTRAINT uq_departments_college_code UNIQUE (college_id, code),
    CONSTRAINT uq_departments_id_college UNIQUE (id, college_id),
    CONSTRAINT chk_departments_name_not_blank CHECK (BTRIM(name) <> ''),
    CONSTRAINT chk_departments_code_not_blank CHECK (BTRIM(code) <> '')
);

CREATE UNIQUE INDEX uq_departments_college_normalized_name
    ON departments (college_id, LOWER(BTRIM(name)));

CREATE UNIQUE INDEX uq_departments_college_normalized_code
    ON departments (college_id, LOWER(BTRIM(code)));