package config

import (
	"net/url"
	"strings"
	"testing"
)

func TestDBConfig_DSN_Standard(t *testing.T) {
	cfg := DBConfig{
		Host:     "localhost",
		Port:     5432,
		User:     "campushub",
		Password: "dev_password123",
		Name:     "campushub",
		SSLMode:  "disable",
	}

	dsn := cfg.DSN()
	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatalf("expected valid URL, got error: %v", err)
	}

	if u.Scheme != "postgres" {
		t.Errorf("expected scheme postgres, got %q", u.Scheme)
	}
	if u.User.Username() != "campushub" {
		t.Errorf("expected username campushub, got %q", u.User.Username())
	}
	pass, _ := u.User.Password()
	if pass != "dev_password123" {
		t.Errorf("expected password dev_password123, got %q", pass)
	}
	if u.Host != "localhost:5432" {
		t.Errorf("expected host localhost:5432, got %q", u.Host)
	}
	if u.Query().Get("sslmode") != "disable" {
		t.Errorf("expected sslmode disable, got %q", u.Query().Get("sslmode"))
	}
}

func TestDBConfig_DSN_SpecialCharacters(t *testing.T) {
	// Credentials with URL reserved characters that would break raw string formatting
	cfg := DBConfig{
		Host:     "localhost",
		Port:     5432,
		User:     "campus/user@org",
		Password: "p@ss#word%1?2/3&4+5",
		Name:     "campushub",
		SSLMode:  "require",
	}

	dsn := cfg.DSN()

	// 1. Must parse without error
	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatalf("failed to parse DSN with special characters: %v", err)
	}

	// 2. Username and password must be fully recovered without corruption
	if u.User.Username() != "campus/user@org" {
		t.Errorf("expected username 'campus/user@org', got %q", u.User.Username())
	}

	pass, ok := u.User.Password()
	if !ok || pass != "p@ss#word%1?2/3&4+5" {
		t.Errorf("expected password 'p@ss#word%%1?2/3&4+5', got %q", pass)
	}

	// 3. Raw string must have escaped reserved characters
	if strings.Contains(u.RawPath, "#") || strings.Contains(dsn, "p@ss#word") {
		t.Errorf("raw DSN should not contain unescaped delimiters: %s", dsn)
	}
}

func TestDBConfig_DSN_IPv6(t *testing.T) {
	cfg := DBConfig{
		Host:     "::1",
		Port:     5432,
		User:     "campushub",
		Password: "password",
		Name:     "campushub",
	}

	dsn := cfg.DSN()
	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatalf("failed to parse IPv6 DSN: %v", err)
	}

	if u.Host != "[::1]:5432" {
		t.Errorf("expected IPv6 host [::1]:5432, got %q", u.Host)
	}
	if u.Hostname() != "::1" {
		t.Errorf("expected hostname ::1, got %q", u.Hostname())
	}
}

func TestDBConfig_RedactedDSN(t *testing.T) {
	secretPassword := "super_secret_p@ssword#99"
	cfg := DBConfig{
		Host:     "localhost",
		Port:     5432,
		User:     "campushub",
		Password: secretPassword,
		Name:     "campushub",
	}

	redacted := cfg.RedactedDSN()

	// Redacted DSN must NEVER contain the plaintext password
	if strings.Contains(redacted, secretPassword) {
		t.Errorf("RedactedDSN leaked plaintext password: %s", redacted)
	}

	// Must contain standard redaction marker
	if !strings.Contains(redacted, "xxxxx") {
		t.Errorf("expected 'xxxxx' in redacted DSN, got %s", redacted)
	}
}
