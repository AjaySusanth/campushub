package security

import (
	"errors"
	"strings"
	"testing"
)

func testArgon2idParams() Argon2idParams {
	return Argon2idParams{
		MemoryKiB:   8 * 1024, // lightweight for fast unit tests
		Iterations:  1,
		Parallelism: 1,
		SaltLength:  16,
		KeyLength:   32,
	}
}

func TestPasswordHasher_HashAndVerify(t *testing.T) {
	hasher := NewPasswordHasher(testArgon2idParams())

	hash1, err := hasher.Hash("CorrectHorseBatteryStaple!")
	if err != nil {
		t.Fatalf("Hash failed: %v", err)
	}
	if !strings.HasPrefix(hash1, "$argon2id$v=19$") {
		t.Fatalf("unexpected PHC prefix: %q", hash1)
	}

	hash2, err := hasher.Hash("CorrectHorseBatteryStaple!")
	if err != nil {
		t.Fatalf("second Hash failed: %v", err)
	}
	if hash1 == hash2 {
		t.Fatal("expected distinct salts so two hashes of the same password differ")
	}

	ok, err := hasher.Verify("CorrectHorseBatteryStaple!", hash1)
	if err != nil || !ok {
		t.Fatalf("expected Verify=true, nil; got ok=%v err=%v", ok, err)
	}

	ok, err = hasher.Verify("WrongPassword!", hash1)
	if err != nil || ok {
		t.Fatalf("expected Verify=false, nil for wrong password; got ok=%v err=%v", ok, err)
	}
}

func TestPasswordHasher_Errors(t *testing.T) {
	hasher := NewPasswordHasher(testArgon2idParams())

	if _, err := hasher.Hash(""); !errors.Is(err, ErrEmptyPassword) {
		t.Fatalf("expected ErrEmptyPassword, got %v", err)
	}

	if _, err := hasher.Verify("secret", "not-a-valid-hash"); !errors.Is(err, ErrInvalidHashFormat) {
		t.Fatalf("expected ErrInvalidHashFormat, got %v", err)
	}

	if _, err := hasher.Verify("secret", "$argon2id$v=18$m=8192,t=1,p=1$c2FsdA$aGFzaA"); !errors.Is(err, ErrIncompatibleVersion) {
		t.Fatalf("expected ErrIncompatibleVersion, got %v", err)
	}
}