package security

import (
	"errors"
	"strings"
	"testing"
)

func testTokenService(t *testing.T) *TokenService {
	t.Helper()
	svc, err := NewTokenService([]byte("0123456789abcdef0123456789abcdef"))
	if err != nil {
		t.Fatalf("NewTokenService: %v", err)
	}
	return svc
}

func TestTokenService_WeakSecretRejected(t *testing.T) {
	if _, err := NewTokenService([]byte("too-short")); !errors.Is(err, ErrWeakHMACSecret) {
		t.Fatalf("expected ErrWeakHMACSecret, got %v", err)
	}
}

func TestTokenService_OTPGenerationAndContextBinding(t *testing.T) {
	svc := testTokenService(t)

	otp, err := svc.GenerateOTP()
	if err != nil {
		t.Fatalf("GenerateOTP: %v", err)
	}
	if len(otp) != 6 {
		t.Fatalf("expected 6-digit OTP, got %q", otp)
	}
	for i := 0; i < len(otp); i++ {
		if otp[i] < '0' || otp[i] > '9' {
			t.Fatalf("expected numeric OTP, got %q", otp)
		}
	}

	hash := svc.HashOTP("Alice@AIT.edu", "PRIMARY_EMAIL_VERIFICATION", otp)
	if !svc.VerifyOTP("alice@ait.edu", "PRIMARY_EMAIL_VERIFICATION", otp, hash) {
		t.Fatal("expected normalized email OTP verification to succeed")
	}
	if svc.VerifyOTP("alice@ait.edu", "COLLEGE_EMAIL_VERIFICATION", otp, hash) {
		t.Fatal("expected different purpose to fail verification")
	}
	if svc.VerifyOTP("bob@ait.edu", "PRIMARY_EMAIL_VERIFICATION", otp, hash) {
		t.Fatal("expected different email to fail verification")
	}
	if svc.VerifyOTP("alice@ait.edu", "PRIMARY_EMAIL_VERIFICATION", "000000", hash) && otp != "000000" {
		t.Fatal("expected wrong OTP to fail verification")
	}
}

func TestTokenService_OpaqueTokenRoundTrip(t *testing.T) {
	svc := testTokenService(t)

	raw, hash, err := svc.GenerateOpaqueToken()
	if err != nil {
		t.Fatalf("GenerateOpaqueToken: %v", err)
	}
	if raw == "" || strings.Contains(raw, "=") || raw == hash {
		t.Fatalf("unexpected opaque token format: raw=%q hash=%q", raw, hash)
	}
	if !svc.VerifyOpaqueToken(raw, hash) {
		t.Fatal("expected opaque token verification to succeed")
	}
	if svc.VerifyOpaqueToken(raw+"tampered", hash) {
		t.Fatal("expected tampered token to fail verification")
	}
}