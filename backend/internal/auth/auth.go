// Package auth holds password policy, session tokens and the login rate limiter
// (adapted from daohaisan internal/auth).
package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/netip"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"
)

const (
	MinPasswordRunes = 12
	MaxPasswordBytes = 72 // bcrypt input limit
	SessionLifetime  = 7 * 24 * time.Hour
	tokenBytes       = 32
)

var (
	ErrPasswordPolicy = errors.New("Mật khẩu cần ít nhất 12 ký tự, tối đa 72 byte và khác email")
	ErrInvalidToken   = errors.New("invalid session token")
)

func ValidatePassword(email, password string) error {
	if utf8.RuneCountInString(password) < MinPasswordRunes || len(password) > MaxPasswordBytes ||
		strings.EqualFold(strings.TrimSpace(email), password) {
		return ErrPasswordPolicy
	}
	return nil
}

func HashPassword(password string) (string, error) {
	h, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(h), err
}

func CheckPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// dummyHash keeps login timing equal whether or not the email exists.
var dummyHash, _ = HashPassword("lumen-timing-equaliser")

func CheckPasswordOrDummy(hash *string, password string) bool {
	if hash == nil {
		CheckPassword(dummyHash, password)
		return false
	}
	return CheckPassword(*hash, password)
}

// NewToken returns a random session token for the cookie and the SHA-256 hash stored in the DB.
func NewToken() (string, []byte, error) {
	var raw [tokenBytes]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", nil, err
	}
	sum := sha256.Sum256(raw[:])
	return base64.RawURLEncoding.EncodeToString(raw[:]), sum[:], nil
}

func HashToken(token string) ([]byte, error) {
	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil || len(raw) != tokenBytes {
		return nil, ErrInvalidToken
	}
	sum := sha256.Sum256(raw)
	return sum[:], nil
}

// RandomPassword is used for bootstrap and admin resets; it satisfies the policy.
func RandomPassword() (string, error) {
	var raw [18]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(raw[:]), nil
}

// LoginLimiter allows `limit` attempts per IP per window.
type LoginLimiter struct {
	mu      sync.Mutex
	entries map[netip.Addr]attempt
	limit   int
	window  time.Duration
}

type attempt struct {
	started time.Time
	count   int
}

func NewLoginLimiter(limit int, window time.Duration) *LoginLimiter {
	return &LoginLimiter{entries: map[netip.Addr]attempt{}, limit: limit, window: window}
}

func (l *LoginLimiter) Allow(addr netip.Addr, now time.Time) bool {
	if !addr.IsValid() {
		return false
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	a, ok := l.entries[addr]
	if !ok || now.Sub(a.started) >= l.window {
		// Drop stale entries opportunistically so the map cannot grow without bound.
		for k, v := range l.entries {
			if now.Sub(v.started) >= l.window {
				delete(l.entries, k)
			}
		}
		l.entries[addr] = attempt{started: now, count: 1}
		return true
	}
	if a.count >= l.limit {
		return false
	}
	a.count++
	l.entries[addr] = a
	return true
}
