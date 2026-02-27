package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
)

func HashPassword(password string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}

	h := sha256.New()
	h.Write(salt)
	h.Write([]byte(password))
	sum := h.Sum(nil)

	return hex.EncodeToString(salt) + ":" + hex.EncodeToString(sum), nil
}

func VerifyPassword(password, storedHash string) bool {
	parts := strings.Split(storedHash, ":")
	if len(parts) != 2 {
		return false
	}

	salt, err := hex.DecodeString(parts[0])
	if err != nil {
		return false
	}
	expected, err := hex.DecodeString(parts[1])
	if err != nil {
		return false
	}

	h := sha256.New()
	h.Write(salt)
	h.Write([]byte(password))
	actual := h.Sum(nil)

	if len(actual) != len(expected) {
		return false
	}

	matched := byte(0)
	for i := range actual {
		matched |= actual[i] ^ expected[i]
	}

	return matched == 0
}

var ErrWeakPassword = errors.New("password must be at least 8 characters")
