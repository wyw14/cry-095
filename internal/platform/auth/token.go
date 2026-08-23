package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"github.com/wyw14/cry-095/internal/middleware"
	"strings"
	"time"
)

type Signer struct {
	secret []byte
	now    func() time.Time
}

func NewSigner(secret string, now func() time.Time) *Signer {
	return &Signer{secret: []byte(secret), now: now}
}
func (s *Signer) Issue(user string, roles []string, ttl time.Duration) (string, error) {
	if user == "" || ttl <= 0 {
		return "", errors.New("invalid token request")
	}
	claims := middleware.Claims{UserID: user, Roles: roles, ExpiresAt: s.now().Add(ttl).Unix()}
	payload, err := json.Marshal(claims)
	if err != nil {
		return "", err
	}
	encoded := base64.RawURLEncoding.EncodeToString(payload)
	mac := hmac.New(sha256.New, s.secret)
	_, _ = mac.Write([]byte(encoded))
	return encoded + "." + base64.RawURLEncoding.EncodeToString(mac.Sum(nil)), nil
}
func (s *Signer) Verify(token string) (middleware.Claims, error) {
	var claims middleware.Claims
	parts := strings.Split(token, ".")
	if len(parts) != 2 {
		return claims, errors.New("malformed token")
	}
	signature, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return claims, err
	}
	mac := hmac.New(sha256.New, s.secret)
	_, _ = mac.Write([]byte(parts[0]))
	if !hmac.Equal(signature, mac.Sum(nil)) {
		return claims, errors.New("invalid signature")
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return claims, err
	}
	if err = json.Unmarshal(payload, &claims); err != nil {
		return claims, err
	}
	if claims.ExpiresAt <= s.now().Unix() {
		return claims, errors.New("token expired")
	}
	return claims, nil
}
