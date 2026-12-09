package security

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"strings"
)

const (
	otpMaxValue        = 1_000_000
	opaqueTokenBytes   = 32
	minHMACSecretBytes = 32
)

var ErrWeakHMACSecret = errors.New("hmac secret must be at least 32 bytes")

type TokenService struct {
	secret []byte
}

func NewTokenService(hmacSecret []byte) (*TokenService,error) {
	if len(hmacSecret) < minHMACSecretBytes {
		return nil, ErrWeakHMACSecret
	}

	secretCopy := append([]byte(nil),hmacSecret...)
	return &TokenService{secret: secretCopy},nil
} 


//HMAC (Hash-based Message Authentication Code) is a method that combines a cryptographic hash function with a secret key to verify that a message is authentic and hasn't been changed

func (s *TokenService) hmacHex(payload string) string{
	mac := hmac.New(sha256.New, s.secret) //Create an HMAC instance, SHA256 hash along with the setup token secret
	_, _ = mac.Write([]byte(payload)) // payload string is converted to bytes
	return hex.EncodeToString(mac.Sum(nil)) // enocode it as hexadecimal
}

// Comparing 2 hexa encoded strings
func constantTimeEqualHex(aHex, bHex string) bool {
	aBytes, err := hex.DecodeString(aHex)
	if err != nil {
		return false
	}
	bBytes, err := hex.DecodeString(bHex)
	if err != nil {
		return false
	}
	return hmac.Equal(aBytes, bBytes)
}

func (s *TokenService) GenerateOTP() (string,error) {
	n, err := rand.Int(rand.Reader, big.NewInt(otpMaxValue))
	if err != nil {
		return "", fmt.Errorf("generate otp: %w", err)
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

func (s *TokenService) HashOTP(email,purpose, otp string) string {
	normalizedEmail := strings.ToLower(strings.TrimSpace(email))
	normalizedPurpose := strings.TrimSpace(purpose)

	payload := fmt.Sprintf("otp:%s:%s:%s",normalizedPurpose,normalizedEmail,otp)
	return s.hmacHex(payload)
}


func (s *TokenService) VerifyOTP (email, purpose, otp, storedHashHex string) bool {
	if len(otp) != 6 {
		return false
	}

	expectedHex := s.HashOTP(email,purpose,otp)
	return constantTimeEqualHex(expectedHex,storedHashHex)
}

func (s *TokenService) GenerateOpaqueToken() (rawToken string, tokenHashHex string, err error) {
	buf := make([]byte, opaqueTokenBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", "", fmt.Errorf("generate opaque token: %w", err)
	}
	rawToken = base64.RawURLEncoding.EncodeToString(buf)
	return rawToken, s.HashOpaqueToken(rawToken), nil
}

func (s *TokenService) HashOpaqueToken(rawToken string) string {
	return s.hmacHex("reg-token:" + rawToken)
}

func (s *TokenService) VerifyOpaqueToken(rawToken, storedHashHex string) bool {
	if rawToken == "" {
		return false
	}
	expectedHex := s.HashOpaqueToken(rawToken)
	return constantTimeEqualHex(expectedHex, storedHashHex)
}
