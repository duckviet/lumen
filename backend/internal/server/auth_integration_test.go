//go:build integration

package server

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"lumen/backend/internal/auth"
	"lumen/backend/internal/database"
	"lumen/backend/internal/handlers"
	repository "lumen/backend/internal/repository/generated"
)

type client struct {
	t      *testing.T
	h      http.Handler
	cookie *http.Cookie
}

func (c *client) do(method, path string, body any, csrf bool) (int, map[string]any) {
	c.t.Helper()
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	req.RemoteAddr = "203.0.113.9:1234"
	if csrf {
		req.Header.Set("X-Lumen-Request", "1")
	}
	if c.cookie != nil {
		req.AddCookie(c.cookie)
	}
	rec := httptest.NewRecorder()
	c.h.ServeHTTP(rec, req)
	for _, ck := range rec.Result().Cookies() {
		if ck.Name == "lumen_session" {
			c.cookie = ck
		}
	}
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

// doList is do() for endpoints that answer a JSON array.
func (c *client) doList(method, path string) (int, []map[string]any) {
	c.t.Helper()
	req := httptest.NewRequest(method, path, nil)
	req.AddCookie(c.cookie)
	rec := httptest.NewRecorder()
	c.h.ServeHTTP(rec, req)
	var out []map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

func TestAuthFlow(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	pool, err := database.NewPool(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if _, err := pool.Exec(ctx, "TRUNCATE sessions, accounts CASCADE"); err != nil {
		t.Fatal(err)
	}
	q := repository.New(pool)
	ws, err := q.GetWorkspaceBySlug(ctx, "tran-vang")
	if err != nil {
		t.Fatal(err)
	}
	hash, _ := auth.HashPassword("admin-password-123")
	admin, err := q.CreateAccount(ctx, repository.CreateAccountParams{WorkspaceID: ws.ID, Email: "admin@lumen.vn", DisplayName: "Admin", PasswordHash: hash, Role: "admin"})
	if err != nil {
		t.Fatal(err)
	}
	h := Router(Deps{Pool: pool, API: &handlers.API{Q: q, Limiter: auth.NewLoginLimiter(20, time.Minute)}})
	a := &client{t: t, h: h}

	if code, _ := a.do("GET", "/api/v1/auth/me", nil, false); code != 401 {
		t.Fatalf("me without session = %d, want 401", code)
	}
	if code, _ := a.do("POST", "/api/v1/auth/login", map[string]string{"email": "admin@lumen.vn", "password": "admin-password-123"}, false); code != 403 {
		t.Fatalf("login without CSRF header = %d, want 403", code)
	}
	if code, body := a.do("POST", "/api/v1/auth/login", map[string]string{"email": "admin@lumen.vn", "password": "wrong-password-xx"}, true); code != 401 || body["error"] == nil {
		t.Fatalf("wrong password = %d %v", code, body)
	}
	if code, body := a.do("POST", "/api/v1/auth/login", map[string]string{"email": " Admin@Lumen.vn ", "password": "admin-password-123"}, true); code != 200 || body["role"] != "admin" || body["passwordHash"] != nil {
		t.Fatalf("login = %d %v", code, body)
	}
	if code, body := a.do("GET", "/api/v1/auth/me", nil, false); code != 200 || body["email"] != "admin@lumen.vn" {
		t.Fatalf("me = %d %v", code, body)
	}

	// Admin creates an editor; the editor cannot manage accounts.
	code, ed := a.do("POST", "/api/v1/accounts", map[string]string{"email": "ed@lumen.vn", "displayName": "Ed", "role": "editor", "password": "editor-password-1"}, true)
	if code != 201 {
		t.Fatalf("create editor = %d %v", code, ed)
	}
	if code, _ := a.do("POST", "/api/v1/accounts", map[string]string{"email": "ed@lumen.vn", "displayName": "Ed", "role": "editor", "password": "editor-password-1"}, true); code != 409 {
		t.Fatalf("duplicate email = %d, want 409", code)
	}
	e := &client{t: t, h: h}
	if code, _ := e.do("POST", "/api/v1/auth/login", map[string]string{"email": "ed@lumen.vn", "password": "editor-password-1"}, true); code != 200 {
		t.Fatalf("editor login = %d", code)
	}
	if code, _ := e.do("GET", "/api/v1/accounts", nil, false); code != 403 {
		t.Fatalf("editor list accounts = %d, want 403", code)
	}

	// The last admin cannot be demoted or disabled.
	if code, _ := a.do("PATCH", "/api/v1/accounts/"+admin.ID.String(), map[string]any{"role": "editor"}, true); code != 409 {
		t.Fatalf("demote last admin = %d, want 409", code)
	}
	// Disabling the editor ends their session.
	if code, _ := a.do("PATCH", "/api/v1/accounts/"+ed["id"].(string), map[string]any{"disabled": true}, true); code != 200 {
		t.Fatalf("disable editor = %d", code)
	}
	if code, _ := e.do("GET", "/api/v1/auth/me", nil, false); code != 401 {
		t.Fatalf("disabled editor me = %d, want 401", code)
	}

	// Changing the password keeps this session and rejects the old password.
	if code, _ := a.do("POST", "/api/v1/auth/password", map[string]string{"currentPassword": "admin-password-123", "newPassword": "new-admin-password-1"}, true); code != 204 {
		t.Fatalf("change password = %d", code)
	}
	if code, _ := a.do("GET", "/api/v1/auth/me", nil, false); code != 200 {
		t.Fatalf("me after password change = %d", code)
	}
	if code, _ := (&client{t: t, h: h}).do("POST", "/api/v1/auth/login", map[string]string{"email": "admin@lumen.vn", "password": "admin-password-123"}, true); code != 401 {
		t.Fatalf("old password = %d, want 401", code)
	}

	if code, _ := a.do("POST", "/api/v1/auth/logout", nil, true); code != 204 {
		t.Fatalf("logout = %d", code)
	}
	if code, _ := a.do("GET", "/api/v1/auth/me", nil, false); code != 401 {
		t.Fatalf("me after logout = %d, want 401", code)
	}
}
