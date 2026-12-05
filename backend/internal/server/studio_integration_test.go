//go:build integration

package server

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/png"
	"log/slog"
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
	"lumen/backend/internal/imagegen"
	"lumen/backend/internal/media"
	repository "lumen/backend/internal/repository/generated"
	"lumen/backend/internal/suggest"
)

// form posts multipart fields (and a file under "file" or "image" when given); raw is the body as is.
func (c *client) form(path string, fields map[string]string, fileField string, file []byte) (int, map[string]any) {
	c.t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	for k, v := range fields {
		_ = w.WriteField(k, v)
	}
	if fileField != "" {
		part, _ := w.CreateFormFile(fileField, "upload.bin")
		_, _ = part.Write(file)
	}
	_ = w.Close()
	req := httptest.NewRequest("POST", path, &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.Header.Set("X-Lumen-Request", "1")
	req.AddCookie(c.cookie)
	rec := httptest.NewRecorder()
	c.h.ServeHTTP(rec, req)
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	return rec.Code, out
}

func (c *client) raw(path string, body any) (int, string, []byte) {
	c.t.Helper()
	var buf bytes.Buffer
	_ = json.NewEncoder(&buf).Encode(body)
	req := httptest.NewRequest("POST", path, &buf)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Lumen-Request", "1")
	req.AddCookie(c.cookie)
	rec := httptest.NewRecorder()
	c.h.ServeHTTP(rec, req)
	return rec.Code, rec.Header().Get("Content-Type"), rec.Body.Bytes()
}

func TestTemplateStudio(t *testing.T) {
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
	if _, err := pool.Exec(ctx, "TRUNCATE generations, jobs, templates, brand_kits, workspace_settings, products, banners, sessions, accounts CASCADE"); err != nil {
		t.Fatal(err)
	}
	storage, _ := media.NewStorage(media.StorageConfig{Endpoint: s3url, Bucket: "lumen-test", AccessKeyID: "lumen", SecretAccessKey: "lumen-secret", PublicOrigin: s3url + "/lumen-test"})
	_, _ = storage.Client.CreateBucket(ctx, &s3.CreateBucketInput{Bucket: aws.String("lumen-test")})
	q := repository.New(pool)
	ws, _ := q.GetWorkspaceBySlug(ctx, "tran-vang")
	hash, _ := auth.HashPassword("password-123456")
	if _, err := q.CreateAccount(ctx, repository.CreateAccountParams{WorkspaceID: ws.ID, Email: "admin@lumen.vn", DisplayName: "Admin", PasswordHash: hash, Role: "admin"}); err != nil {
		t.Fatal(err)
	}
	fake := &imagegen.Fake{}
	providers := map[string]imagegen.Provider{"openai": fake}
	worker := &imagegen.Worker{Q: q, Storage: storage, Providers: providers, Log: slog.Default(), Slots: 3, Poll: 50 * time.Millisecond}
	go worker.Run(ctx)
	h := Router(Deps{Pool: pool, API: &handlers.API{Q: q, Limiter: auth.NewLoginLimiter(20, time.Minute), Storage: storage, MaxUploadBytes: 1 << 20,
		Providers: providers, Wake: worker.Wake, Render: worker.Render, Stylist: &suggest.Fake{}}})
	a := &client{t: t, h: h}
	a.do("POST", "/api/v1/auth/login", map[string]string{"email": "admin@lumen.vn", "password": "password-123456"}, true)
	errCode := func(body map[string]any) any { return body["error"].(map[string]any)["code"] }

	// The default template is created on first use, never saved (version 0).
	_, list := a.doList("GET", "/api/v1/templates")
	if len(list) != 1 || list[0]["isDefault"] != true || list[0]["version"].(float64) != 0 {
		t.Fatalf("library = %v", list)
	}
	def := list[0]["id"].(string)

	// A new template starts from the default with styles on; a copy keeps the body.
	code, tet := a.do("POST", "/api/v1/templates", map[string]any{"name": "Tết", "tags": []string{"Tết", " Tết ", ""}}, true)
	if code != 201 || tet["version"].(float64) != 1 || tet["body"].(map[string]any)["style"] == nil || len(tet["tags"].([]any)) != 1 {
		t.Fatalf("create = %d %v", code, tet)
	}
	tid := tet["id"].(string)
	code, cp := a.do("POST", "/api/v1/templates", map[string]any{"name": "Chỉ hero", "fromId": tid}, true)
	if code != 201 || !strings.HasPrefix(cp["note"].(string), "Nhân bản") {
		t.Fatalf("duplicate = %d %v", code, cp)
	}
	cid := cp["id"].(string)
	body := cp["body"].(map[string]any)
	body["scenes"] = body["scenes"].([]any)[:1] // hero only
	if code, _ := a.do("PUT", "/api/v1/templates/"+cid, map[string]any{"body": body, "note": "hero"}, true); code != 200 {
		t.Fatalf("save copy = %d", code)
	}
	if code, b := a.do("PATCH", "/api/v1/templates/"+def, map[string]any{"name": "Mặc định", "archived": true}, true); code != 400 || errCode(b) != "default_template" {
		t.Fatalf("archive default = %d %v", code, b)
	}
	if code, _ := a.do("POST", "/api/v1/templates/"+tid+"/default", nil, true); code != 200 {
		t.Fatalf("set default = %d", code)
	}
	if _, list = a.doList("GET", "/api/v1/templates"); list[0]["id"] != tid || list[0]["isDefault"] != true {
		t.Fatalf("default moved = %v", list)
	}

	// Products and banners pick a template; scenes and layouts are checked against it.
	if code, b := a.do("POST", "/api/v1/products", map[string]any{"sku": "cua", "name": "Cua", "locks": []string{"one crab"}, "scenes": []string{"macro"}, "templateId": cid}, true); code != 400 || errCode(b) != "unknown_scene" {
		t.Fatalf("scene outside template = %d %v", code, b)
	}
	code, p := a.do("POST", "/api/v1/products", map[string]any{"sku": "cua", "name": "Cua", "subject": "mud crab", "locks": []string{"exactly one crab"}, "scenes": []string{"hero", "topdown"}}, true)
	if code != 201 || p["templateId"] != nil {
		t.Fatalf("product = %d %v", code, p)
	}
	pid := p["id"].(string)
	if code, b := a.do("POST", "/api/v1/banners", map[string]any{"slug": "tet", "title": "Tết", "layout": "single_slider", "templateId": cid}, true); code != 201 || b["templateId"] != cid {
		t.Fatalf("banner = %d %v", code, b)
	}

	// The prompt preview writes the brand block from the kit and the style.
	style := tet["body"].(map[string]any)["style"].(map[string]any)
	style["warmth"] = 2
	draft := tet["body"].(map[string]any)
	if code, b := a.do("POST", "/api/v1/templates/"+tid+"/preview", map[string]any{"productId": pid, "scene": "hero", "body": draft}, true); code != 200 ||
		!strings.HasPrefix(b["prompt"].(string), "Premium Vietnamese") || !strings.Contains(b["brand"].(string), "Warm golden light.") {
		t.Fatalf("preview prompt = %d %v", code, b)
	}

	// Brand kit: fonts must set Vietnamese, assets must be this workspace's, templates see the kit's negatives.
	code, kit := a.do("POST", "/api/v1/brand-kits", map[string]any{"name": "Trần Vàng"}, true)
	if code != 201 || kit["version"].(float64) != 1 {
		t.Fatalf("kit = %d %v", code, kit)
	}
	kid := kit["id"].(string)
	var pngBuf bytes.Buffer
	_ = png.Encode(&pngBuf, image.NewRGBA(image.Rect(0, 0, 32, 32)))
	if code, b := a.form("/api/v1/brand-kits/assets", map[string]string{"kind": "font"}, "file", pngBuf.Bytes()); code != 400 || errCode(b) != "invalid_font" {
		t.Fatalf("bad font = %d %v", code, b)
	}
	ttf, _ := os.ReadFile("../overlay/assets/fonts/be-vietnam-pro-600.ttf")
	code, asset := a.form("/api/v1/brand-kits/assets", map[string]string{"kind": "font"}, "file", ttf)
	if code != 201 || !strings.HasPrefix(asset["key"].(string), "brand/tran-vang/fonts/") {
		t.Fatalf("font upload = %d %v", code, asset)
	}
	kb := kit["body"].(map[string]any)
	kb["negative"] = "neon signs"
	kb["fonts"].(map[string]any)["heading"] = asset["key"]
	kb["colors"].(map[string]any)["primary"] = "#123456"
	if code, b := a.do("PUT", "/api/v1/brand-kits/"+kid, map[string]any{"body": kb, "note": "font"}, true); code != 200 || b["version"].(float64) != 2 || b["assets"].(map[string]any)[asset["key"].(string)] == nil {
		t.Fatalf("save kit = %d %v", code, b)
	}
	kb["fonts"].(map[string]any)["body"] = "brand/other-shop/fonts/x.ttf"
	if code, _ := a.do("PUT", "/api/v1/brand-kits/"+kid, map[string]any{"body": kb}, true); code != 400 {
		t.Fatalf("foreign asset = %d", code)
	}
	if code, _ := a.do("PATCH", "/api/v1/templates/"+tid, map[string]any{"name": "Tết", "tags": []string{"Tết"}, "brandKitId": kid}, true); code != 200 {
		t.Fatalf("assign kit = %d", code)
	}
	if _, b := a.do("GET", "/api/v1/brand-kits/"+kid, nil, false); len(b["templates"].([]any)) != 1 {
		t.Fatalf("kit users = %v", b["templates"])
	}
	if _, b := a.do("POST", "/api/v1/templates/"+tid+"/preview", map[string]any{"productId": pid, "scene": "hero"}, true); !strings.Contains(b["prompt"].(string), "neon signs") {
		t.Fatalf("kit negative missing: %v", b["prompt"])
	}

	// Free text sample with the kit's uploaded font.
	layout := tet["body"].(map[string]any)["layouts"].([]any)[0]
	code, ctype, img := a.raw("/api/v1/templates/overlay-sample", map[string]any{"layout": layout, "brandKitId": kid})
	if code != 200 || ctype != "image/png" {
		t.Fatalf("overlay sample = %d %s %s", code, ctype, img)
	}
	if _, err := png.Decode(bytes.NewReader(img)); err != nil {
		t.Fatal(err)
	}
	// A layout still being edited (no name, no prompt) can be sampled; one without a text zone cannot.
	draftLayout := map[string]any{"name": "", "prompt": "", "width": 1600, "height": 900, "overlay": true, "textZone": map[string]any{"x": 6, "y": 12, "w": 46, "h": 76}}
	if code, _, img := a.raw("/api/v1/templates/overlay-sample", map[string]any{"layout": draftLayout}); code != 200 {
		t.Fatalf("draft layout sample = %d %s", code, img)
	}
	delete(draftLayout, "textZone")
	if code, _, _ := a.raw("/api/v1/templates/overlay-sample", map[string]any{"layout": draftLayout}); code != 400 {
		t.Fatalf("sample without zone = %d, want 400", code)
	}

	// Previews: drafts only, capped, owned by the template, never by the product.
	a.upload("/api/v1/products/"+pid+"/sources/source", pngBuf.Bytes())
	prev := func(path string, in map[string]any) (int, map[string]any) {
		return a.do("POST", "/api/v1/templates/"+tid+"/previews"+path, in, true)
	}
	if code, b := prev("", map[string]any{"quality": "final", "productId": pid}); code != 400 {
		t.Fatalf("final preview = %d %v", code, b)
	}
	if code, b := prev("", map[string]any{"quality": "draft", "productId": pid, "variants": 7}); code != 400 || errCode(b) != "too_many" {
		t.Fatalf("too many = %d %v", code, b)
	}
	if code, b := prev("/estimate", map[string]any{"quality": "draft", "productId": pid, "body": draft}); code != 200 || b["queued"].(float64) != 2 {
		t.Fatalf("estimate = %d %v", code, b)
	}
	if code, b := prev("", map[string]any{"quality": "draft", "productId": pid, "body": draft, "scenes": []string{"hero"}}); code != 202 || b["queued"].(float64) != 1 {
		t.Fatalf("preview = %d %v", code, b)
	}
	var previews []map[string]any
	for deadline := time.Now().Add(10 * time.Second); ; {
		_, previews = a.doList("GET", "/api/v1/templates/"+tid+"/previews")
		if len(previews) == 1 && previews[0]["status"] == "done" && previews[0]["renderUrl"] != "" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("previews = %v", previews)
		}
		time.Sleep(50 * time.Millisecond)
	}
	g := previews[0]
	if !strings.Contains(g["url"].(string), "/minh-hoa-") || g["inputs"].(map[string]any)["body"].(map[string]any)["style"].(map[string]any)["warmth"].(float64) != 2 || g["renderStale"] != false {
		t.Fatalf("preview = %v", g)
	}
	if _, gens := a.doList("GET", "/api/v1/products/"+pid+"/generations"); len(gens) != 0 {
		t.Fatalf("preview leaked into the product: %v", gens)
	}
	if code, b := a.do("POST", "/api/v1/templates/"+tid+"/cover", map[string]any{"generationId": g["id"]}, true); code != 200 || b["coverUrl"] == "" {
		t.Fatalf("cover = %d %v", code, b)
	}

	// AI reads a description into choices; last round's AI choices are replaced.
	code, an := a.form("/api/v1/templates/analyze", map[string]string{"description": "Tết ấm cúng", "custom": `[{"group":"mood","id":"old_ai","label":"x","prompt":"x","ai":true}]`}, "", nil)
	st, _ := an["style"].(map[string]any)
	if code != 200 || an["name"] != "Tết sum vầy" || st["background"] != "wood" || len(st["custom"].([]any)) != 1 {
		t.Fatalf("analyze = %d %v", code, an)
	}
}
