//go:build integration

package server

import (
	"bytes"
	"context"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"

	"lumen/backend/internal/database"
	"lumen/backend/internal/imagegen"
	"lumen/backend/internal/legacy"
	"lumen/backend/internal/media"
	repository "lumen/backend/internal/repository/generated"
)

func TestLegacyImport(t *testing.T) {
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
	if _, err := pool.Exec(ctx, "TRUNCATE reviews, generations, jobs, banners, template_versions, products CASCADE"); err != nil {
		t.Fatal(err)
	}
	st, _ := media.NewStorage(media.StorageConfig{Endpoint: s3url, Bucket: "lumen-test", AccessKeyID: "lumen", SecretAccessKey: "lumen-secret", PublicOrigin: s3url + "/lumen-test"})
	_, _ = st.Client.CreateBucket(ctx, &s3.CreateBucketInput{Bucket: aws.String("lumen-test")})

	dir := t.TempDir()
	write := func(name, body string) {
		_ = os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755)
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("template.json", `{"brand":"LEGACY BRAND","noText":"N","people":"P","negative":"X","finish":{"grain":10,"vignette":0.32},
		"scenes":{"hero":"H","topdown":"T"},"layouts":{"wide":{"width":1600,"height":1000,"overlay":true,"prompt":"W","textZone":{"x":4,"y":10,"w":46,"h":80}}},"checklists":{"product":["a"],"banner":[],"cover":[]}}`)
	write("products.json", `[{"sku":"tom","name":"Tôm","subject":"prawns","type":"song","locks":["two"],"scenes":["topdown","gone"]},
		{"sku":"cua","name":"Cua","locks":[]}]`)
	write("banners.json", `[{"id":"khai-truong","layout":"wide","scene":"Seafood platter","products":["tom","missing"],"text":{"headline":"Khai trương"}},
		{"id":"old","layout":"gone","scene":"x"}]`)
	var img bytes.Buffer
	_ = png.Encode(&img, image.NewRGBA(image.Rect(0, 0, 40, 30)))
	write("products/tom/source.png", img.String())
	write("products/tom/topdown.PNG", img.String())
	write("products/tom/macro.png", img.String()) // scene not selected: ignored
	write("products/tom/notes.txt", "ignored")

	q := repository.New(pool)
	ws, _ := q.GetWorkspaceBySlug(ctx, "tran-vang")
	rep, err := legacy.Import(ctx, q, st, ws.ID, dir, 1<<20)
	if err != nil {
		t.Fatal(err, rep.Lines)
	}
	if got := strings.Join(rep.Lines, "\n"); !strings.Contains(got, "version 1") || !strings.Contains(got, "tom: đã tạo, 2 ảnh gốc") || !strings.Contains(got, "cua: đã tạo, 0 ảnh gốc") {
		t.Fatalf("report:\n%s", got)
	}
	products, _ := q.ListProducts(ctx, ws.ID)
	for _, p := range products {
		switch p.Sku {
		case "tom":
			if len(p.Scenes) != 1 || p.Scenes[0] != "topdown" || p.Locks[0] != "two" {
				t.Fatalf("tom = %+v", p)
			}
			srcs, _ := q.ListSourcesOfProduct(ctx, p.ID)
			if len(srcs) != 2 {
				t.Fatalf("tom sources = %d", len(srcs))
			}
		case "cua":
			if len(p.Scenes) != 2 { // no scenes in legacy = every template scene
				t.Fatalf("cua scenes = %v", p.Scenes)
			}
		}
	}
	banners, _ := q.ListBanners(ctx, ws.ID)
	if len(banners) != 1 || banners[0].Title != "Khai trương" || len(banners[0].ProductIds) != 1 {
		t.Fatalf("banners = %+v", banners)
	}
	// Second run changes nothing.
	rep, err = legacy.Import(ctx, q, st, ws.ID, dir, 1<<20)
	if err != nil || !strings.Contains(strings.Join(rep.Lines, "\n"), "tom: đã có, bỏ qua") || !strings.Contains(rep.Lines[0], "bỏ qua") {
		t.Fatalf("rerun: %v %v", err, rep.Lines)
	}
	def, _ := q.DefaultTemplate(ctx, repository.DefaultTemplateParams{WorkspaceID: ws.ID, Kind: imagegen.KindBanner})
	versions, _ := q.ListTemplateVersions(ctx, def.ID)
	if len(versions) != 1 {
		t.Fatalf("template versions = %d, want 1", len(versions))
	}
}
