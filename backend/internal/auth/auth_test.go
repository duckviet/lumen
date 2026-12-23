package auth

import (
	"net/netip"
	"testing"
	"time"
)

func TestValidatePassword(t *testing.T) {
	for pw, ok := range map[string]bool{
		"short":                  false,
		"7-chars":                false, // one below the minimum of 8
		"8-chars!":               true,
		"mười hai ký tự":         true, // runes, not bytes
		"a@b.vn":                 false,
		string(make([]byte, 73)): false,
		"correct horse battery":  true,
	} {
		if got := ValidatePassword("a@b.vn", pw) == nil; got != ok {
			t.Errorf("ValidatePassword(%q) ok=%v, want %v", pw, got, ok)
		}
	}
	if ValidatePassword("Admin@Lumen.vn", "admin@lumen.vn") == nil {
		t.Error("password equal to email (case-insensitive) must be rejected")
	}
}

func TestTokenRoundTrip(t *testing.T) {
	tok, hash, err := NewToken()
	if err != nil {
		t.Fatal(err)
	}
	got, err := HashToken(tok)
	if err != nil || string(got) != string(hash) {
		t.Fatalf("HashToken mismatch: %v", err)
	}
	if _, err := HashToken("not-a-token"); err == nil {
		t.Error("garbage token must fail")
	}
	pw, _ := RandomPassword()
	if ValidatePassword("x@y.z", pw) != nil {
		t.Error("random password must satisfy the policy")
	}
}

func TestLoginLimiter(t *testing.T) {
	l := NewLoginLimiter(2, time.Minute)
	ip := netip.MustParseAddr("10.0.0.1")
	now := time.Now()
	if !l.Allow(ip, now) || !l.Allow(ip, now) || l.Allow(ip, now) {
		t.Fatal("third attempt inside the window must be blocked")
	}
	if !l.Allow(netip.MustParseAddr("10.0.0.2"), now) {
		t.Fatal("other IPs are independent")
	}
	if !l.Allow(ip, now.Add(time.Minute)) {
		t.Fatal("window must reset")
	}
	if l.Allow(netip.Addr{}, now) {
		t.Fatal("invalid IP must be refused")
	}
}
