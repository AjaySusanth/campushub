DROP TABLE IF EXISTS email_verifications;

DROP TRIGGER IF EXISTS trg_validate_student_reg_completion_college ON student_registration_requests;
DROP FUNCTION IF EXISTS validate_student_reg_completion_college();

DROP TABLE IF EXISTS student_registration_requests;
DROP TABLE IF EXISTS user_credentials;