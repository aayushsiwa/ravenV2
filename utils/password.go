package utils

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"strings"

	"golang.org/x/crypto/pbkdf2"
)

func HashPassword(password string) (string, error) {
	salt := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return "", err
	}
	digest := pbkdf2.Key([]byte(password), salt, 240000, 32, sha256.New)
	saltEnc := base64.RawURLEncoding.EncodeToString(salt)
	digestEnc := base64.RawURLEncoding.EncodeToString(digest)
	return fmt.Sprintf("pbkdf2_sha256$%s$%s", saltEnc, digestEnc), nil
}

func VerifyPassword(password, passwordHash string) bool {
	parts := strings.Split(passwordHash, "$")
	if len(parts) != 3 {
		return false
	}
	if parts[0] != "pbkdf2_sha256" {
		return false
	}
	salt, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return false
	}
	expected, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return false
	}
	digest := pbkdf2.Key([]byte(password), salt, 240000, 32, sha256.New)
	return subtle.ConstantTimeCompare(digest, expected) == 1
}

func ValidatePassword(password string) error {
	if len(password) < 8 || len(password) > 128 {
		return errors.New("Password length must be 8..128")
	}
	if strings.Contains(password, " ") {
		return errors.New("Password must not include spaces")
	}
	hasUpper := false
	hasLower := false
	hasDigit := false
	hasSymbol := false
	for _, ch := range password {
		switch {
		case ch >= 'A' && ch <= 'Z':
			hasUpper = true
		case ch >= 'a' && ch <= 'z':
			hasLower = true
		case ch >= '0' && ch <= '9':
			hasDigit = true
		default:
			hasSymbol = true
		}
	}
	if !hasUpper {
		return errors.New("Password needs uppercase letter")
	}
	if !hasLower {
		return errors.New("Password needs lowercase letter")
	}
	if !hasDigit {
		return errors.New("Password needs digit")
	}
	if !hasSymbol {
		return errors.New("Password needs symbol")
	}
	return nil
}

func TimingSafeEqual(a, b string) bool {
	return hmac.Equal([]byte(a), []byte(b))
}
