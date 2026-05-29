package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type TokenPair struct {
	SessionID     string
	AccessToken   string
	RefreshRaw    string
	AccessExpires time.Time
	RefreshExpires time.Time
}

func (p TokenPair) RefreshCookieValue() string {
	return p.SessionID + "." + p.RefreshRaw
}

type Claims struct {
	Role string `json:"role"`
	jwt.RegisteredClaims
}

type TokenService struct {
	secret         []byte
	accessTTL      time.Duration
	refreshTTL     time.Duration
}

func NewTokenService(secret string, accessTTL, refreshTTL time.Duration) *TokenService {
	return &TokenService{
		secret:     []byte(secret),
		accessTTL:  accessTTL,
		refreshTTL: refreshTTL,
	}
}

func (t *TokenService) Issue(userID, role string) (TokenPair, string, error) {
	sessionID, err := newID()
	if err != nil {
		return TokenPair{}, "", err
	}

	refreshRaw, refreshHash, err := newRefreshToken()
	if err != nil {
		return TokenPair{}, "", err
	}

	now := time.Now().UTC()
	accessExpires := now.Add(t.accessTTL)
	refreshExpires := now.Add(t.refreshTTL)

	claims := Claims{
		Role: role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID,
			ExpiresAt: jwt.NewNumericDate(accessExpires),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	access, err := token.SignedString(t.secret)
	if err != nil {
		return TokenPair{}, "", fmt.Errorf("sign access token: %w", err)
	}

	return TokenPair{
		SessionID:      sessionID,
		AccessToken:    access,
		RefreshRaw:     refreshRaw,
		AccessExpires:  accessExpires,
		RefreshExpires: refreshExpires,
	}, refreshHash, nil
}

func (t *TokenService) ParseAccess(token string) (userID, role string, err error) {
	parsed, err := jwt.ParseWithClaims(token, &Claims{}, func(token *jwt.Token) (any, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return t.secret, nil
	})
	if err != nil {
		return "", "", ErrUnauthorized
	}
	claims, ok := parsed.Claims.(*Claims)
	if !ok || !parsed.Valid || claims.Subject == "" {
		return "", "", ErrUnauthorized
	}
	return claims.Subject, claims.Role, nil
}

func ParseRefreshCookie(value string) (sessionID, refreshRaw string, err error) {
	parts := strings.SplitN(value, ".", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", ErrUnauthorized
	}
	return parts[0], parts[1], nil
}

func HashRefreshToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func newRefreshToken() (raw, hash string, err error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", "", err
	}
	raw = base64.RawURLEncoding.EncodeToString(buf)
	return raw, HashRefreshToken(raw), nil
}

func newID() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}
