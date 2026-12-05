//go:build integration

package server

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/png"
	"log/slog"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"

	"lumen/backend/internal/auth"
	"lumen/backend/internal/database"
	"lumen/backend/internal/handlers"
	"lumen/backend/internal/imagegen"
	"lumen/backend/internal/media"
	"lumen/backend/internal/prompt"
	repository "lumen/backend/internal/repository/generated"
)

func TestGenerationQueue(t *testing.T) {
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
	if _, err := pool.Exec(ctx, "TRUNCATE generations, jobs, template_versions, workspace_settings, products, sessions, accounts CASCADE"); err != nil {
		t.Fatal(err)
	}
	storage, _ := media.NewStorage(media.StorageConfig{Endpoint: s3url, Bucket: "lumen-test", AccessKeyID: "lumen", SecretAccessKey: "lumen-secret", PublicOrigin: s3url + "/lumen-test"})
	_, _ = storage.Client.CreateBucket(ctx, &s3.CreateBucketInput{Bucket: aws.String("lumen-test")})

	q := repository.New(pool)
	ws, _ := q.GetWorkspaceBySlug(ctx, "tran-vang")
	hash, _ := auth.HashPassword("password-123456")
	if _, err := q.CreateAccount(ctx, repository.CreateAccountParams{WorkspaceID: ws.ID, Email: "ed@lumen.vn", DisplayName: "Ed", PasswordHash: hash, Role: "editor"}); err != nil {
		t.Fatal(err)
	}
	fake := &imagegen.Fake{}
	providers := map[string]imagegen.Provider{"openai": fake}
	worker := &imagegen.Worker{Q: q, Storage: storage, Providers: providers, Log: slog.Default(), Slots: 3, Poll: 50 * time.Millisecond}
	go worker.Run(ctx)
	h := Router(Deps{Pool: pool, API: &handlers.API{Q: q, Limiter: auth.NewLoginLimiter(20, time.Minute), Storage: storage, MaxUploadBytes: 1 << 20, Providers: providers, Wake: worker.Wake, Render: worker.Render}})
	e := &client{t: t, h: h}
	e.do("POST", "/api/v1/auth/login", map[string]string{"email": "ed@lumen.vn", "password": "password-123456"}, true)

	_, p := e.do("POST", "/api/v1/products", map[string]any{"sku": "cua", "name": "Cua", "subject": "crabs", "locks": []string{"three crabs"}, "scenes": []string{"topdown"}}, true)
	id := p["id"].(string)
	gen := func(body map[string]any) (int, map[string]any) {
		return e.do("POST", "/api/v1/products/"+id+"/generate", body, true)
	}

	if code, body := gen(map[string]any{"quality": "draft"}); code != 400 || body["error"].(map[string]any)["code"] != "missing_source" {
		t.Fatalf("no source = %d %v", code, body)
	}
	var img bytes.Buffer
	_ = png.Encode(&img, image.NewRGBA(image.Rect(0, 0, 32, 32)))
	e.upload("/api/v1/products/"+id+"/sources/source", img.Bytes())

	if code, est := e.do("POST", "/api/v1/products/"+id+"/generate/estimate", map[string]any{"quality": "draft"}, true); code != 200 || est["queued"].(float64) != 2 || est["estimateUsd"].(float64) <= 0 {
		t.Fatalf("estimate = %d %v", code, est)
	}
	if fake.Calls.Load() != 0 {
		t.Fatal("estimate must not call the provider")
	}
	if code, res := gen(map[string]any{"quality": "draft"}); code != 202 || res["queued"].(float64) != 2 {
		t.Fatalf("generate = %d %v", code, res)
	}
	if _, list := e.doList("GET", "/api/v1/products/"+id+"/generations"); len(list) == 0 || list[0]["inputs"].(map[string]any)["locks"].([]any)[0] != "three crabs" {
		t.Fatalf("product form snapshot = %v", list)
	}
	waitFor := func(want map[string]int) []map[string]any {
		t.Helper()
		deadline := time.Now().Add(10 * time.Second)
		for {
			_, list := e.doList("GET", "/api/v1/products/"+id+"/generations")
			got := map[string]int{}
			for _, g := range list {
				got[g["status"].(string)]++
			}
			match := len(got) == len(want)
			for k, v := range want {
				match = match && got[k] == v
			}
			if match {
				return list
			}
			if time.Now().After(deadline) {
				t.Fatalf("statuses = %v, want %v", got, want)
			}
			time.Sleep(50 * time.Millisecond)
		}
	}
	list := waitFor(map[string]int{"done": 2})
	if !strings.Contains(list[0]["url"].(string), "/drafts/tran-vang/cua/topdown/v") || !strings.Contains(list[0]["prompt"].(string), "three crabs") {
		t.Fatalf("generation = %v", list[0])
	}
	if _, err := storage.Get(ctx, strings.TrimPrefix(list[0]["url"].(string), s3url+"/lumen-test/")); err != nil {
		t.Fatalf("output not stored: %v", err)
	}
	// Rendered right after generation: 1200×1200 WebP under renders/.
	renderURL := list[0]["renderUrl"].(string)
	if !strings.Contains(renderURL, "/renders/tran-vang/cua/topdown/draft-v") || list[0]["renderError"] != "" || list[0]["renderStale"] != false {
		t.Fatalf("render = %v / %v", renderURL, list[0]["renderError"])
	}
	webp, err := storage.Get(ctx, strings.TrimPrefix(renderURL, s3url+"/lumen-test/"))
	if err != nil || string(webp[8:12]) != "WEBP" {
		t.Fatalf("render object: %v", err)
	}
	// A finish change marks renders stale; re-rendering is free and fixes them.
	tpl := prompt.Default()
	tpl.Finish.Grain = 20
	a := &client{t: t, h: h}
	hashA, _ := auth.HashPassword("password-123456")
	if _, err := q.CreateAccount(ctx, repository.CreateAccountParams{WorkspaceID: ws.ID, Email: "admin@lumen.vn", DisplayName: "A", PasswordHash: hashA, Role: "admin"}); err != nil {
		t.Fatal(err)
	}
	a.do("POST", "/api/v1/auth/login", map[string]string{"email": "admin@lumen.vn", "password": "password-123456"}, true)
	if code, _ := a.do("PUT", "/api/v1/template", map[string]any{"body": tpl, "note": "grain 20"}, true); code != 200 {
		t.Fatalf("save template = %d", code)
	}
	if _, list = e.doList("GET", "/api/v1/products/"+id+"/generations"); list[0]["renderStale"] != true {
		t.Fatal("render must be stale after a finish change")
	}
	callsBefore := fake.Calls.Load()
	if code, res := e.do("POST", "/api/v1/products/"+id+"/render", nil, true); code != 200 || res["rendered"].(float64) != 2 {
		t.Fatalf("re-render = %d %v", code, res)
	}
	_, list = e.doList("GET", "/api/v1/products/"+id+"/generations")
	if list[0]["renderStale"] != false || list[0]["renderUrl"] == renderURL || fake.Calls.Load() != callsBefore {
		t.Fatalf("after re-render: %v (provider calls %d -> %d)", list[0], callsBefore, fake.Calls.Load())
	}
	// Same image + same finish renders to the same bytes, hence the same key.
	again := list[0]["renderUrl"]
	if _, err := pool.Exec(ctx, "UPDATE generations SET render_finish = ''"); err != nil {
		t.Fatal(err)
	}
	e.do("POST", "/api/v1/products/"+id+"/render", nil, true)
	if _, list = e.doList("GET", "/api/v1/products/"+id+"/generations"); list[0]["renderUrl"] != again {
		t.Fatalf("render not deterministic: %v vs %v", list[0]["renderUrl"], again)
	}

	// Same request again: cached, no new calls. One more variant: one call.
	if _, res := gen(map[string]any{"quality": "draft"}); res["queued"].(float64) != 0 || res["cached"].(float64) != 2 {
		t.Fatalf("repeat = %v", res)
	}
	gen(map[string]any{"quality": "draft", "variants": 3})
	waitFor(map[string]int{"done": 3})
	if fake.Calls.Load() != 3 {
		t.Fatalf("provider calls = %d, want 3", fake.Calls.Load())
	}

	// A failed image is recorded, then retried by asking again.
	fake.Fail = errors.New("OpenAI 400: content policy")
	gen(map[string]any{"quality": "draft", "variants": 4})
	list = waitFor(map[string]int{"done": 3, "failed": 1})
	fake.Fail = nil
	if _, res := gen(map[string]any{"quality": "draft", "variants": 4}); res["queued"].(float64) != 1 {
		t.Fatalf("retry = %v", res)
	}
	waitFor(map[string]int{"done": 4})

	// Budget: spent + estimate above the cap is refused before anything is queued.
	if _, err := q.UpsertSettings(ctx, repository.UpsertSettingsParams{WorkspaceID: ws.ID, Provider: "openai", Model: "gpt-image-2.5-sunburst", BudgetUsd: 0.05, Concurrency: 2}); err != nil {
		t.Fatal(err)
	}
	if code, body := gen(map[string]any{"quality": "final", "variants": 2}); code != 409 || body["error"].(map[string]any)["code"] != "budget_exceeded" {
		t.Fatalf("over budget = %d %v", code, body)
	}

	if code, _ := e.do("DELETE", "/api/v1/products/"+id, nil, true); code != 409 {
		t.Fatalf("delete product with generations = %d, want 409", code)
	}
}
