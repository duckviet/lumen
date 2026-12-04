//go:build integration

package server

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"lumen/backend/internal/auth"
	"lumen/backend/internal/database"
	"lumen/backend/internal/handlers"
	"lumen/backend/internal/prompt"
	repository "lumen/backend/internal/repository/generated"
)

func TestTemplatesAndSettings(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	t.Setenv("OPENAI_API_KEY", "test-key")
	ctx := context.Background()
	pool, err := database.NewPool(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if _, err := pool.Exec(ctx, "TRUNCATE template_versions, workspace_settings, products, sessions, accounts CASCADE"); err != nil {
		t.Fatal(err)
	}
	q := repository.New(pool)
	ws, _ := q.GetWorkspaceBySlug(ctx, "tran-vang")
	for _, u := range []struct{ email, role string }{{"admin@lumen.vn", "admin"}, {"ed@lumen.vn", "editor"}} {
		hash, _ := auth.HashPassword("password-123456")
		if _, err := q.CreateAccount(ctx, repository.CreateAccountParams{WorkspaceID: ws.ID, Email: u.email, DisplayName: u.role, PasswordHash: hash, Role: u.role}); err != nil {
			t.Fatal(err)
		}
	}
	h := Router(Deps{Pool: pool, API: &handlers.API{Q: q, Limiter: auth.NewLoginLimiter(20, time.Minute)}})
	a, e := &client{t: t, h: h}, &client{t: t, h: h}
	a.do("POST", "/api/v1/auth/login", map[string]string{"email": "admin@lumen.vn", "password": "password-123456"}, true)
	e.do("POST", "/api/v1/auth/login", map[string]string{"email": "ed@lumen.vn", "password": "password-123456"}, true)

	if code, body := e.do("GET", "/api/v1/template", nil, false); code != 200 || body["version"].(float64) != 0 {
		t.Fatalf("default template = %d %v", code, body)
	}
	tpl := prompt.Default()
	if code, _ := e.do("PUT", "/api/v1/template", map[string]any{"body": tpl, "note": "x"}, true); code != 403 {
		t.Fatalf("editor save = %d, want 403", code)
	}
	bad := prompt.Default()
	bad.Scenes = append(bad.Scenes, bad.Scenes[0])
	if code, _ := a.do("PUT", "/api/v1/template", map[string]any{"body": bad}, true); code != 400 {
		t.Fatalf("invalid template = %d, want 400", code)
	}
	if code, body := a.do("PUT", "/api/v1/template", map[string]any{"body": tpl, "note": "Khởi tạo"}, true); code != 200 || body["version"].(float64) != 1 {
		t.Fatalf("save v1 = %d %v", code, body)
	}
	tpl.Brand = "NEW BRAND"
	tpl.Scenes = tpl.Scenes[1:] // drop hero
	if code, body := a.do("PUT", "/api/v1/template", map[string]any{"body": tpl, "note": "Bỏ hero"}, true); code != 200 || body["version"].(float64) != 2 {
		t.Fatalf("save v2 = %d %v", code, body)
	}
	code, list := e.doList("GET", "/api/v1/template/versions")
	if code != 200 || len(list) != 2 || list[0]["note"] != "Bỏ hero" || list[0]["author"] != "admin" {
		t.Fatalf("versions = %d %v", code, list)
	}
	if code, body := e.do("GET", "/api/v1/template/versions/1", nil, false); code != 200 || !strings.HasPrefix(body["body"].(map[string]any)["brand"].(string), "Premium") {
		t.Fatalf("v1 = %d", code)
	}

	// Product scenes must exist in the current template.
	if code, _ := e.do("POST", "/api/v1/products", map[string]any{"sku": "tom", "name": "Tôm", "scenes": []string{"hero"}}, true); code != 400 {
		t.Fatalf("unknown scene = %d, want 400", code)
	}
	_, p := e.do("POST", "/api/v1/products", map[string]any{"sku": "tom", "name": "Tôm", "subject": "prawns", "locks": []string{"two prawns"}, "scenes": []string{"topdown"}}, true)
	code, body := e.do("POST", "/api/v1/template/preview", map[string]any{"productId": p["id"], "scene": "topdown"}, true)
	if code != 200 || !strings.HasPrefix(body["prompt"].(string), "NEW BRAND") || !strings.Contains(body["prompt"].(string), "two prawns") {
		t.Fatalf("preview = %d %v", code, body)
	}
	unsaved := prompt.Default()
	unsaved.Brand = "DRAFT"
	if _, body := e.do("POST", "/api/v1/template/preview", map[string]any{"body": unsaved, "productId": p["id"], "scene": "hero"}, true); !strings.HasPrefix(body["prompt"].(string), "DRAFT") {
		t.Fatalf("preview unsaved = %v", body)
	}

	if code, body := e.do("GET", "/api/v1/settings", nil, false); code != 200 || body["model"] != "gpt-image-2.5-sunburst" || body["providers"].([]any)[0].(map[string]any)["configured"] != true {
		t.Fatalf("settings = %d %v", code, body)
	}
	if code, _ := a.do("PUT", "/api/v1/settings", map[string]any{"provider": "openai", "model": "dall-e-2", "budgetUsd": 10, "concurrency": 3}, true); code != 400 {
		t.Fatalf("unknown model = %d, want 400", code)
	}
	if code, _ := e.do("PUT", "/api/v1/settings", map[string]any{"provider": "openai", "model": "gpt-image-2", "budgetUsd": 10, "concurrency": 3}, true); code != 403 {
		t.Fatalf("editor settings = %d, want 403", code)
	}
	if code, body := a.do("PUT", "/api/v1/settings", map[string]any{"provider": "openai", "model": "gpt-image-2", "budgetUsd": 12.5, "concurrency": 3}, true); code != 200 || body["budgetUsd"].(float64) != 12.5 || body["model"] != "gpt-image-2" {
		t.Fatalf("save settings = %d %v", code, body)
	}
}
