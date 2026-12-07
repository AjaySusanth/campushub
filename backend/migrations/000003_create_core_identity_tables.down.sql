DROP TRIGGER IF EXISTS ctrg_faculty_profiles_consistency ON faculty_profiles;
DROP TRIGGER IF EXISTS ctrg_student_profiles_consistency ON student_profiles;
DROP TRIGGER IF EXISTS ctrg_users_profile_consistency ON users;

DROP FUNCTION IF EXISTS trg_enforce_user_profile_consistency();
DROP FUNCTION IF EXISTS assert_user_profile_consistency(UUID);

DROP TABLE IF EXISTS faculty_profiles;
DROP TABLE IF EXISTS student_profiles;
DROP TABLE IF EXISTS user_profiles;
DROP TABLE IF EXISTS user_emails;
DROP TABLE IF EXISTS users;