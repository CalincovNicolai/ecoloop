package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

var (
	ErrInvalidToken = errors.New("invalid token")
	ErrTokenExpired = errors.New("token expired")
)

type JWTManager struct {
	secret []byte
	ttl    time.Duration
}

func NewJWTManager(secret string, ttl time.Duration) *JWTManager {
	return &JWTManager{
		secret: []byte(secret),
		ttl:    ttl,
	}
}

func (m *JWTManager) GenerateToken(user User) (string, error) {
	now := time.Now().UTC()
	claims := Claims{
		Sub:              user.Email,
		Role:             user.Role,
		OrganizationName: user.OrganizationName,
		OrganizationType: user.OrganizationType,
		Iat:              now.Unix(),
		Exp:              now.Add(m.ttl).Unix(),
	}

	header := map[string]string{
		"alg": "HS256",
		"typ": "JWT",
	}

	headerJSON, err := json.Marshal(header)
	if err != nil {
		return "", err
	}
	claimsJSON, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}

	encodedHeader := encodeSegment(headerJSON)
	encodedClaims := encodeSegment(claimsJSON)
	signingInput := encodedHeader + "." + encodedClaims
	signature := m.sign(signingInput)

	return signingInput + "." + signature, nil
}

func (m *JWTManager) ParseToken(token string) (Claims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return Claims{}, ErrInvalidToken
	}

	signingInput := parts[0] + "." + parts[1]
	expected := m.sign(signingInput)
	if !hmac.Equal([]byte(parts[2]), []byte(expected)) {
		return Claims{}, ErrInvalidToken
	}

	payload, err := decodeSegment(parts[1])
	if err != nil {
		return Claims{}, ErrInvalidToken
	}

	var claims Claims
	if err := json.Unmarshal(payload, &claims); err != nil {
		return Claims{}, ErrInvalidToken
	}

	if claims.Exp <= time.Now().UTC().Unix() {
		return Claims{}, ErrTokenExpired
	}

	return claims, nil
}

func (m *JWTManager) sign(input string) string {
	h := hmac.New(sha256.New, m.secret)
	h.Write([]byte(input))
	return encodeSegment(h.Sum(nil))
}

func encodeSegment(data []byte) string {
	return strings.TrimRight(base64.URLEncoding.EncodeToString(data), "=")
}

func decodeSegment(value string) ([]byte, error) {
	padding := len(value) % 4
	if padding != 0 {
		value += strings.Repeat("=", 4-padding)
	}

	decoded, err := base64.URLEncoding.DecodeString(value)
	if err != nil {
		return nil, fmt.Errorf("decode segment: %w", err)
	}
	return decoded, nil
}
