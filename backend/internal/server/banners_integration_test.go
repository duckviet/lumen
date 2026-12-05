//go:build integration

package server

import (
	"bytes"
	"context"
	"image"
	"log/slog"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	_ "golang.org/x/image/webp"

	"lumen/backend/internal/auth"
	"lumen/backend/internal/database"
	"lumen/backend/internal/handlers"
	"lumen/backend/internal/imagegen"
	"lumen/backend/internal/media"
	"lumen/backend/internal/prompt"
	repository "lumen/backend/internal/repository/generated"
)

func TestBanners(t *testing.T) {
	url, s3url := os.Getenv("TEST_DATABASE_URL"), os.Getenv("TEST_S3_ENDPOINT")
	if url == "" || s3url == "" {
		t.Skip("TEST_DATABASE_URL / TEST_S3_ENDPOINT not set")
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	pool, err := database.NewPool(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if _, err := pool.Exec(ctx, "TRUNCATE reviews, generations, jobs, banners, template_versions, workspace_settings, products, sessions, accounts CASCADE"); err != nil {
		t.Fatal(err)
	}
	storage, _ := media.NewStorage(media.StorageConfig{Endpoint: s3url, Bucket: "lumen-test", AccessKeyID: "lumen", SecretAccessKey: "lumen-secret", PublicOrigin: s3url + "/lumen-test"})
	_, _ = storage.Client.CreateBucket(ctx, &s3.CreateBucketInput{Bucket: aws.String("lumen-test")})
	q := repository.New(pool)
	ws, _ := q.GetWorkspaceBySlug(ctx, "tran-vang")
	hash, _ := auth.HashPassword("password-123456")
	if _, err := q.CreateAccount(ctx, repository.CreateAccountParams{WorkspaceID: ws.ID, Email: "admin@lumen.vn", DisplayName: "A", PasswordHash: hash, Role: "admin"}); err != nil {
		t.Fatal(err)
	}
	fake := &imagegen.Fake{}
	providers := map[string]imagegen.Provider{"openai": fake}
	worker := &imagegen.Worker{Q: q, Storage: storage, Providers: providers, Log: slog.Default(), Slots: 2, Poll: 50 * time.Millisecond}
	go worker.Run(ctx)
	h := Router(Deps{Pool: pool, API: &handlers.API{Q: q, Limiter: auth.NewLoginLimiter(20, time.Minute), Storage: storage, MaxUploadBytes: 1 << 20, Providers: providers, Wake: worker.Wake, Render: worker.Render}})
	a := &client{t: t, h: h}
	a.do("POST", "/api/v1/auth/login", map[string]string{"email": "admin@lumen.vn", "password": "password-123456"}, true)

	if code, _ := a.do("POST", "/api/v1/banners", map[string]any{"slug": "x", "title": "X", "layout": "nope"}, true); code != 400 {
		t.Fatalf("bad slug/layout = %d", code)
	}
	code, b := a.do("POST", "/api/v1/banners", map[string]any{
		"slug": "giao-nhanh", "title": "Giao nhanh", "layout": "hero_side", "scene": "A delivery rider at golden hour.",
		"text": map[string]string{"headline": "Giao hàng nhanh", "subline": "Trong 2 giờ"},
	}, true)
	if code != 201 || b["text"].(map[string]any)["headline"] != "Giao hàng nhanh" {
		t.Fatalf("create = %d %v", code, b)
	}
	id := b["id"].(string)
	if _, est := a.do("POST", "/api/v1/banners/"+id+"/generate/estimate", map[string]any{"quality": "final"}, true); est["queued"].(float64) != 2 {
		t.Fatalf("banner default variants = %v, want 2", est["queued"])
	}
	a.do("POST", "/api/v1/banners/"+id+"/generate", map[string]any{"quality": "final", "variants": 1}, true)

	list := func() []map[string]any { _, l := a.doList("GET", "/api/v1/banners/"+id+"/generations"); return l }
	deadline := time.Now().Add(60 * time.Second)
	for len(list()) == 0 || list()[0]["status"] != "done" {
		if time.Now().After(deadline) {
			t.Fatalf("banner never rendered: %v", list())
		}
		time.Sleep(200 * time.Millisecond)
	}
	g := list()[0]
	if g["renderError"] != "" || !strings.Contains(g["renderUrl"].(string), "/renders/tran-vang/giao-nhanh/hero_side/final-v1-") || !strings.Contains(g["prompt"].(string), "delivery rider") || strings.Contains(g["prompt"].(string), "Giao hàng") {
		t.Fatalf("generation = %v", g)
	}
	if in, _ := g["inputs"].(map[string]any); in == nil || in["title"] != "Giao nhanh" || in["text"].(map[string]any)["headline"] != "Giao hàng nhanh" || in["slug"] != nil {
		t.Fatalf("banner form snapshot = %v", g["inputs"])
	}
	raw, err := storage.Get(ctx, strings.TrimPrefix(g["renderUrl"].(string), s3url+"/lumen-test/"))
	if err != nil {
		t.Fatal(err)
	}
	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil || img.Bounds().Dx() != 800 || img.Bounds().Dy() != 500 {
		t.Fatalf("render size: %v %v", err, img.Bounds())
	}
	// Fake background is flat navy: text drawn by Chromium makes the left (text zone) brighter.
	bright := 0
	for y := 60; y < 440; y += 4 {
		for x := 40; x < 400; x += 4 {
			if r, _, _, _ := img.At(x, y).RGBA(); r>>8 > 150 {
				bright++
			}
		}
	}
	if bright < 50 {
		t.Fatalf("no text drawn in the text zone (%d bright samples)", bright)
	}

	// Editing the copy marks the render stale; re-rendering costs nothing and keeps the cache key.
	calls := fake.Calls.Load()
	a.do("PUT", "/api/v1/banners/"+id, map[string]any{"title": "Giao nhanh", "layout": "hero_side", "scene": "A delivery rider at golden hour.",
		"text": map[string]string{"headline": "Giao trong 2 giờ"}}, true)
	if list()[0]["renderStale"] != true {
		t.Fatal("text change must mark the render stale")
	}
	if _, est := a.do("POST", "/api/v1/banners/"+id+"/generate/estimate", map[string]any{"quality": "final", "variants": 1}, true); est["queued"].(float64) != 0 {
		t.Fatal("text change must not require a new generation")
	}
	if code, res := a.do("POST", "/api/v1/banners/"+id+"/render", nil, true); code != 200 || res["rendered"].(float64) != 1 {
		t.Fatalf("re-render = %d %v", code, res)
	}
	if g2 := list()[0]; g2["renderStale"] != false || g2["renderUrl"] == g["renderUrl"] || fake.Calls.Load() != calls {
		t.Fatalf("after re-render: %v", g2)
	}

	// Review uses the banner checklist; export is named after the banner slug and layout.
	_, items := a.doList("GET", "/api/v1/reviews?status=pending")
	if len(items) != 1 || items[0]["kind"] != "banner" || items[0]["width"].(float64) != 800 {
		t.Fatalf("review items = %v", items)
	}
	checks := prompt.Default().Checklists.Banner
	if code, _ := a.do("PUT", "/api/v1/generations/"+items[0]["generationId"].(string)+"/review", map[string]any{"status": "approved", "checks": prompt.Default().Checklists.Product}, true); code != 400 {
		t.Fatalf("product checklist on a banner = %d, want 400", code)
	}
	if code, _ := a.do("PUT", "/api/v1/generations/"+items[0]["generationId"].(string)+"/review", map[string]any{"status": "approved", "checks": checks}, true); code != 204 {
		t.Fatalf("approve banner = %d", code)
	}
	if _, err := storage.Get(ctx, "exports/tran-vang/giao-nhanh_hero_side_v1.webp"); err != nil {
		t.Fatalf("banner export: %v", err)
	}

	// A layout without text is a cover: no overlay, cover checklist, safe zone reported.
	_, cover := a.do("POST", "/api/v1/banners", map[string]any{"slug": "cam-nang", "title": "Cẩm nang", "layout": "article_cover", "scene": "Prawns on slate."}, true)
	a.do("POST", "/api/v1/banners/"+cover["id"].(string)+"/generate", map[string]any{"quality": "final", "variants": 1}, true)
	deadline = time.Now().Add(60 * time.Second)
	for {
		_, items = a.doList("GET", "/api/v1/reviews?status=pending")
		if len(items) == 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("cover never rendered")
		}
		time.Sleep(200 * time.Millisecond)
	}
	if items[0]["kind"] != "cover" || items[0]["safeZone"] == nil || items[0]["height"].(float64) != 900 {
		t.Fatalf("cover item = %v", items[0])
	}
	if code, _ := a.do("DELETE", "/api/v1/banners/"+id, nil, true); code != 409 {
		t.Fatalf("delete banner with images = %d, want 409", code)
	}
}
