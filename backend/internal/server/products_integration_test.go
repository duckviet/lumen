//go:build integration

package server

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/png"
	"mime/multipart"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"

	"lumen/backend/internal/auth"
	"lumen/backend/internal/database"
	"lumen/backend/internal/handlers"
	"lumen/backend/internal/media"
	repository "lumen/backend/internal/repository/generated"
	"lumen/backend/internal/suggest"
)

func (c *client) upload(path string, file []byte) (int, map[string]any) {
	c.t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	part, _ := w.CreateFormFile("file", "photo.bin")
	_, _ = part.Write(file)
	_ = w.Close()
	req := httptest.NewRequest("PUT", path, &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.Header.Set("X-Lumen-Request", "1")
	req.AddCookie(c.cookie)
	rec := httptest.NewRecorder()
	c.h.ServeHTTP(rec, req)
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

func TestProductsAndSources(t *testing.T) {
	url, s3url := os.Getenv("TEST_DATABASE_URL"), os.Getenv("TEST_S3_ENDPOINT")
	if url == "" || s3url == "" {
		t.Skip("TEST_DATABASE_URL / TEST_S3_ENDPOINT not set")
	}
	ctx := context.Background()
	pool, err := database.NewPool(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if _, err := pool.Exec(ctx, "TRUNCATE products, sessions, accounts CASCADE"); err != nil {
		t.Fatal(err)
	}
	storage, err := media.NewStorage(media.StorageConfig{Endpoint: s3url, Bucket: "lumen-test", AccessKeyID: "lumen", SecretAccessKey: "lumen-secret", PublicOrigin: s3url + "/lumen-test"})
	if err != nil {
		t.Fatal(err)
	}
	_, _ = storage.Client.CreateBucket(ctx, &s3.CreateBucketInput{Bucket: aws.String("lumen-test")})

	q := repository.New(pool)
	ws, _ := q.GetWorkspaceBySlug(ctx, "tran-vang")
	hash, _ := auth.HashPassword("editor-password-1")
	if _, err := q.CreateAccount(ctx, repository.CreateAccountParams{WorkspaceID: ws.ID, Email: "ed@lumen.vn", DisplayName: "Ed", PasswordHash: hash, Role: "editor"}); err != nil {
		t.Fatal(err)
	}
	h := Router(Deps{Pool: pool, API: &handlers.API{Q: q, Limiter: auth.NewLoginLimiter(20, time.Minute), Storage: storage, MaxUploadBytes: 1 << 20}})
	e := &client{t: t, h: h}
	e.do("POST", "/api/v1/auth/login", map[string]string{"email": "ed@lumen.vn", "password": "editor-password-1"}, true)

	if code, _ := e.do("POST", "/api/v1/products", map[string]any{"sku": "Tôm Sú", "name": "x"}, true); code != 400 {
		t.Fatalf("bad sku = %d, want 400", code)
	}
	code, p := e.do("POST", "/api/v1/products", map[string]any{
		"sku": "cua-thit-ca-mau", "name": " Cua thịt Cà Mau ", "subject": "live mud crabs",
		"locks": []string{"exactly three crabs", "  ", "zip ties"}, "scenes": []string{"topdown", "topdown"},
	}, true)
	if code != 201 || p["name"] != "Cua thịt Cà Mau" || len(p["locks"].([]any)) != 2 || len(p["scenes"].([]any)) != 1 {
		t.Fatalf("create = %d %v", code, p)
	}
	if code, _ := e.do("POST", "/api/v1/products", map[string]any{"sku": "cua-thit-ca-mau", "name": "dup"}, true); code != 409 {
		t.Fatalf("duplicate sku = %d, want 409", code)
	}
	id := p["id"].(string)

	var img bytes.Buffer
	_ = png.Encode(&img, image.NewRGBA(image.Rect(0, 0, 64, 48)))
	code, p = e.upload("/api/v1/products/"+id+"/sources/topdown", img.Bytes())
	if code != 200 || len(p["sources"].([]any)) != 1 {
		t.Fatalf("upload = %d %v", code, p)
	}
	src := p["sources"].([]any)[0].(map[string]any)
	if src["scene"] != "topdown" || src["width"].(float64) != 64 || !strings.Contains(src["url"].(string), "sources/tran-vang/cua-thit-ca-mau/topdown-") {
		t.Fatalf("source = %v", src)
	}
	key := strings.TrimPrefix(src["url"].(string), s3url+"/lumen-test/")
	stored, err := storage.Get(ctx, key)
	if err != nil || !bytes.Equal(stored, img.Bytes()) {
		t.Fatalf("stored object differs: %v", err)
	}
	if code, body := e.upload("/api/v1/products/"+id+"/sources/source", []byte("\x00\x00\x00\x1cftypheic0000heicmif1")); code != 400 || !strings.Contains(body["error"].(map[string]any)["message"].(string), "HEIC") {
		t.Fatalf("heic = %d %v", code, body)
	}
	if code, _ := e.upload("/api/v1/products/"+id+"/sources/source", make([]byte, 2<<20)); code != 400 {
		t.Fatalf("too large = %d, want 400", code)
	}

	code, p = e.do("PUT", "/api/v1/products/"+id, map[string]any{"sku": "ignored", "name": "Cua", "locks": []string{"a"}, "scenes": []string{"hero"}}, true)
	if code != 200 || p["sku"] != "cua-thit-ca-mau" || p["scenes"].([]any)[0] != "hero" {
		t.Fatalf("update = %d %v", code, p)
	}
	if code, p = e.do("DELETE", "/api/v1/products/"+id+"/sources/topdown", nil, true); code != 200 || len(p["sources"].([]any)) != 0 {
		t.Fatalf("delete source = %d %v", code, p)
	}
	if code, _ := e.do("DELETE", "/api/v1/products/"+id, nil, true); code != 204 {
		t.Fatalf("delete product = %d", code)
	}
	if code, _ := e.do("GET", "/api/v1/products/"+id, nil, false); code != 404 {
		t.Fatalf("get deleted = %d, want 404", code)
	}
}

func TestSuggestLocks(t *testing.T) {
	url, s3url := os.Getenv("TEST_DATABASE_URL"), os.Getenv("TEST_S3_ENDPOINT")
	if url == "" || s3url == "" {
		t.Skip("TEST_DATABASE_URL / TEST_S3_ENDPOINT not set")
	}
	ctx := context.Background()
	pool, err := database.NewPool(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if _, err := pool.Exec(ctx, "TRUNCATE reviews, generations, jobs, banners, template_versions, products, sessions, accounts CASCADE"); err != nil {
		t.Fatal(err)
	}
	storage, _ := media.NewStorage(media.StorageConfig{Endpoint: s3url, Bucket: "lumen-test", AccessKeyID: "lumen", SecretAccessKey: "lumen-secret", PublicOrigin: s3url + "/lumen-test"})
	_, _ = storage.Client.CreateBucket(ctx, &s3.CreateBucketInput{Bucket: aws.String("lumen-test")})
	q := repository.New(pool)
	ws, _ := q.GetWorkspaceBySlug(ctx, "tran-vang")
	hash, _ := auth.HashPassword("editor-password-1")
	_, _ = q.CreateAccount(ctx, repository.CreateAccountParams{WorkspaceID: ws.ID, Email: "ed@lumen.vn", DisplayName: "Ed", PasswordHash: hash, Role: "editor"})
	fake := &suggest.Fake{}
	h := Router(Deps{Pool: pool, API: &handlers.API{Q: q, Limiter: auth.NewLoginLimiter(20, time.Minute), Storage: storage, MaxUploadBytes: 1 << 20, Suggester: fake}})
	e := &client{t: t, h: h}
	e.do("POST", "/api/v1/auth/login", map[string]string{"email": "ed@lumen.vn", "password": "editor-password-1"}, true)
	_, p := e.do("POST", "/api/v1/products", map[string]any{"sku": "cua", "name": "Cua thịt", "locks": []string{"keep me"}}, true)
	id := p["id"].(string)
	if code, _ := e.do("POST", "/api/v1/products/"+id+"/suggest", nil, true); code != 400 {
		t.Fatalf("no source = %d, want 400", code)
	}
	var img bytes.Buffer
	_ = png.Encode(&img, image.NewRGBA(image.Rect(0, 0, 2000, 1500)))
	e.upload("/api/v1/products/"+id+"/sources/source", img.Bytes())
	code, s := e.do("POST", "/api/v1/products/"+id+"/suggest", nil, true)
	if code != 200 || s["subject"] != "live mud crabs" || len(s["locks"].([]any)) != 1 || len(s["scenes"].([]any)) != 1 || s["scenes"].([]any)[0] != "topdown" {
		t.Fatalf("suggest = %d %v", code, s)
	}
	if fake.Got.ProductName != "Cua thịt" || len(fake.Got.Photos) != 1 || fake.Got.Photos[0].Scene != "source" || len(fake.Got.Scenes) != 3 {
		t.Fatalf("request to model = %+v", fake.Got)
	}
	if b := fake.Got.Photos[0].JPEG; len(b) < 3 || b[0] != 0xFF || b[1] != 0xD8 {
		t.Fatal("photo must be sent as a downscaled JPEG")
	}
	if _, saved := e.do("GET", "/api/v1/products/"+id, nil, false); saved["locks"].([]any)[0] != "keep me" {
		t.Fatal("suggest must not change the saved product")
	}
}
