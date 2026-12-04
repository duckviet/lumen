//go:build integration

package server

import (
	"bytes"
	"context"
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

func TestReviewAndExport(t *testing.T) {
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
	if _, err := pool.Exec(ctx, "TRUNCATE reviews, generations, jobs, template_versions, workspace_settings, products, sessions, accounts CASCADE"); err != nil {
		t.Fatal(err)
	}
	storage, _ := media.NewStorage(media.StorageConfig{Endpoint: s3url, Bucket: "lumen-test", AccessKeyID: "lumen", SecretAccessKey: "lumen-secret", PublicOrigin: s3url + "/lumen-test"})
	_, _ = storage.Client.CreateBucket(ctx, &s3.CreateBucketInput{Bucket: aws.String("lumen-test")})
	q := repository.New(pool)
	ws, _ := q.GetWorkspaceBySlug(ctx, "tran-vang")
	for _, u := range []struct{ email, role string }{{"admin@lumen.vn", "admin"}, {"ed@lumen.vn", "editor"}} {
		hash, _ := auth.HashPassword("password-123456")
		if _, err := q.CreateAccount(ctx, repository.CreateAccountParams{WorkspaceID: ws.ID, Email: u.email, DisplayName: u.role, PasswordHash: hash, Role: u.role}); err != nil {
			t.Fatal(err)
		}
	}
	providers := map[string]imagegen.Provider{"openai": &imagegen.Fake{}}
	worker := &imagegen.Worker{Q: q, Storage: storage, Providers: providers, Log: slog.Default(), Slots: 3, Poll: 50 * time.Millisecond}
	go worker.Run(ctx)
	h := Router(Deps{Pool: pool, API: &handlers.API{Q: q, Limiter: auth.NewLoginLimiter(20, time.Minute), Storage: storage, MaxUploadBytes: 1 << 20, Providers: providers, Wake: worker.Wake, Render: worker.Render}})
	a, e := &client{t: t, h: h}, &client{t: t, h: h}
	a.do("POST", "/api/v1/auth/login", map[string]string{"email": "admin@lumen.vn", "password": "password-123456"}, true)
	e.do("POST", "/api/v1/auth/login", map[string]string{"email": "ed@lumen.vn", "password": "password-123456"}, true)

	_, p := e.do("POST", "/api/v1/products", map[string]any{"sku": "cua", "name": "Cua", "locks": []string{"three crabs"}, "scenes": []string{"topdown"}}, true)
	id := p["id"].(string)
	var img bytes.Buffer
	_ = png.Encode(&img, image.NewRGBA(image.Rect(0, 0, 32, 32)))
	e.upload("/api/v1/products/"+id+"/sources/source", img.Bytes())
	e.do("POST", "/api/v1/products/"+id+"/generate", map[string]any{"quality": "final", "variants": 2}, true)
	e.do("POST", "/api/v1/products/"+id+"/generate", map[string]any{"quality": "draft", "variants": 1}, true)

	items := func(status string) []map[string]any {
		_, list := e.doList("GET", "/api/v1/reviews?status="+status)
		return list
	}
	deadline := time.Now().Add(15 * time.Second)
	for len(items("pending")) < 2 {
		if time.Now().After(deadline) {
			t.Fatal("finals never became reviewable")
		}
		time.Sleep(100 * time.Millisecond)
	}
	pending := items("pending")
	if len(pending) != 2 || pending[0]["sourceUrl"] == "" || !strings.Contains(pending[0]["renderUrl"].(string), "/renders/") {
		t.Fatalf("pending = %v", pending)
	}
	byVariant := map[float64]string{}
	for _, it := range pending {
		byVariant[it["variant"].(float64)] = it["generationId"].(string)
	}
	v1, v2 := byVariant[1], byVariant[2]
	checklist := prompt.Default().Checklists.Product
	review := func(c *client, gen, status string, checks []string) (int, map[string]any) {
		return c.do("PUT", "/api/v1/generations/"+gen+"/review", map[string]any{"status": status, "checks": checks}, true)
	}

	if code, _ := review(e, v1, "approved", checklist); code != 403 {
		t.Fatalf("editor approve = %d, want 403", code)
	}
	if code, body := review(a, v1, "approved", checklist[:2]); code != 400 || body["error"].(map[string]any)["code"] != "checklist_incomplete" {
		t.Fatalf("incomplete checklist = %d %v", code, body)
	}
	if _, list := e.doList("GET", "/api/v1/products/"+id+"/generations"); true {
		for _, g := range list {
			if g["quality"] == "draft" {
				if code, _ := review(a, g["id"].(string), "approved", checklist); code != 400 {
					t.Fatalf("draft approve = %d, want 400", code)
				}
			}
		}
	}
	if code, _ := review(a, v1, "approved", checklist); code != 204 {
		t.Fatalf("approve = %d", code)
	}
	review(a, v2, "rejected", nil)
	approved := items("approved")
	if len(approved) != 1 || approved[0]["reviewer"] != "admin" || !strings.HasSuffix(approved[0]["exportUrl"].(string), "/exports/tran-vang/cua_topdown_v1.webp") {
		t.Fatalf("approved = %v", approved)
	}
	exportKey := "exports/tran-vang/cua_topdown_v1.webp"
	if b, err := storage.Get(ctx, exportKey); err != nil || string(b[8:12]) != "WEBP" {
		t.Fatalf("export object: %v", err)
	}
	if len(items("rejected")) != 1 {
		t.Fatal("rejected item missing")
	}

	// New finish -> new render bytes -> the approval no longer applies.
	tpl := prompt.Default()
	tpl.Finish.Vignette = 0.5
	a.do("PUT", "/api/v1/template", map[string]any{"body": tpl}, true)
	e.do("POST", "/api/v1/products/"+id+"/render", nil, true)
	if len(items("approved")) != 0 || len(items("pending")) != 2 {
		t.Fatalf("after re-render: approved %d pending %d", len(items("approved")), len(items("pending")))
	}
	if code, _ := review(a, v1, "approved", checklist); code != 204 {
		t.Fatalf("re-approve = %d", code)
	}

	// Another final with the same scene/variant (new prompt) cannot take the same export name.
	e.do("PUT", "/api/v1/products/"+id, map[string]any{"name": "Cua", "locks": []string{"three crabs", "zip ties"}, "scenes": []string{"topdown"}}, true)
	e.do("POST", "/api/v1/products/"+id+"/generate", map[string]any{"quality": "final", "variants": 1}, true)
	deadline = time.Now().Add(15 * time.Second)
	var newer string
	for newer == "" {
		for _, it := range items("pending") {
			if it["generationId"] != v2 && it["variant"].(float64) == 1 {
				newer = it["generationId"].(string)
			}
		}
		if time.Now().After(deadline) {
			t.Fatal("new final never rendered")
		}
		time.Sleep(100 * time.Millisecond)
	}
	if code, body := review(a, newer, "approved", checklist); code != 409 || body["error"].(map[string]any)["code"] != "export_taken" {
		t.Fatalf("export name clash = %d %v", code, body)
	}

	// Undoing the approval removes the exported file; then the newer image can take the name.
	if code, _ := a.do("DELETE", "/api/v1/generations/"+v1+"/review", nil, true); code != 204 {
		t.Fatalf("undo = %d", code)
	}
	if _, err := storage.Get(ctx, exportKey); err == nil {
		t.Fatal("export must be deleted after undo")
	}
	if code, _ := review(a, newer, "approved", checklist); code != 204 {
		t.Fatalf("approve newer = %d", code)
	}
	if _, err := storage.Get(ctx, exportKey); err != nil {
		t.Fatalf("export of newer image: %v", err)
	}
}
