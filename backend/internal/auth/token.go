package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
)

var ErrInvalidToken = errors.New("invalid token")

type Claims struct {
	UserID  uuid.UUID `json:"sub"`
	TokenID uuid.UUID `json:"jti"`
	Email   string    `json:"email"`
	Name    string    `json:"name"`
	Role    string    `json:"role"`
	Exp     int64     `json:"exp"`
}

func IssueToken(secret string, claims Claims, ttl time.Duration) (string, error) {
	claims.Exp = time.Now().Add(ttl).Unix()
	payload, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	encodedPayload := base64.RawURLEncoding.EncodeToString(payload)
	signature := sign(secret, encodedPayload)
	return encodedPayload + "." + signature, nil
}

func ParseBearer(header string, secret string) (Claims, error) {
	if !strings.HasPrefix(header, "Bearer ") {
		return Claims{}, ErrInvalidToken
	}
	return ValidateToken(strings.TrimSpace(strings.TrimPrefix(header, "Bearer ")), secret)
}

func ValidateToken(token string, secret string) (Claims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 2 {
		return Claims{}, ErrInvalidToken
	}
	expected := sign(secret, parts[0])
	if !hmac.Equal([]byte(expected), []byte(parts[1])) {
		return Claims{}, ErrInvalidToken
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return Claims{}, ErrInvalidToken
	}
	var claims Claims
	if err := json.Unmarshal(payload, &claims); err != nil {
		return Claims{}, ErrInvalidToken
	}
	if claims.UserID == uuid.Nil || claims.TokenID == uuid.Nil || claims.Role == "" || claims.Exp < time.Now().Unix() {
		return Claims{}, ErrInvalidToken
	}
	return claims, nil
}

func sign(secret string, payload string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(payload))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func UserContextKey() string {
	return "qumra.user"
}
