// Package legacy imports the data of the old Node CLI (legacy/): template, products and their
// source photos. Re-running is safe: existing products and saved templates are left untouched.
package legacy

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"lumen/backend/internal/handlers"
	"lumen/backend/internal/imagegen"
	"lumen/backend/internal/media"
	"lumen/backend/internal/prompt"
	repository "lumen/backend/internal/repository/generated"
)

type oldTemplate struct {
	Brand, NoText, People, Negative string
	Finish                          struct{ Grain, Vignette float64 }
	Scenes                          map[string]string
	Layouts                         map[string]prompt.Layout
	Checklists                      struct{ Product, Banner, Cover []string }
}

type oldBanner struct {
	ID, Layout, Scene string
	Products          []string
	Text              json.RawMessage
}

type oldProduct struct {
	SKU, Name, Subject, Type, Accessories string
	Locks, Scenes                         []string
}

var sourceExts = []string{".jpg", ".jpeg", ".png", ".webp", ".gif", ".tif", ".tiff"}

// ConvertTemplate maps the legacy object-keyed template to ordered arrays. Map order is not
// stored in JSON objects reliably, so scenes and layouts follow the order of the raw file.
func ConvertTemplate(raw []byte) (prompt.Template, error) {
	var old oldTemplate
	if err := json.Unmarshal(raw, &old); err != nil {
		return prompt.Template{}, err
	}
	var order struct {
		Scenes, Layouts json.RawMessage
	}
	_ = json.Unmarshal(raw, &order)
	t := prompt.Template{Brand: old.Brand, NoText: old.NoText, People: old.People, Negative: old.Negative}
	t.Finish.Grain, t.Finish.Vignette = old.Finish.Grain, old.Finish.Vignette
	for _, name := range keysInOrder(order.Scenes) {
		t.Scenes = append(t.Scenes, prompt.Scene{Name: name, Prompt: old.Scenes[name]})
	}
	for _, name := range keysInOrder(order.Layouts) {
		l := old.Layouts[name]
		l.Name = name
		t.Layouts = append(t.Layouts, l)
	}
	t.Checklists.Product, t.Checklists.Banner, t.Checklists.Cover = old.Checklists.Product, old.Checklists.Banner, old.Checklists.Cover
	return t, t.Validate()
}

func keysInOrder(obj json.RawMessage) []string {
	dec := json.NewDecoder(strings.NewReader(string(obj)))
	var keys []string
	if _, err := dec.Token(); err != nil { // {
		return nil
	}
	for dec.More() {
		tok, err := dec.Token()
		if err != nil {
			return keys
		}
		keys = append(keys, tok.(string))
		var skip json.RawMessage
		if err := dec.Decode(&skip); err != nil {
			return keys
		}
	}
	return keys
}

type Report struct{ Lines []string }

func (r *Report) add(format string, a ...any) { r.Lines = append(r.Lines, fmt.Sprintf(format, a...)) }

func Import(ctx context.Context, q *repository.Queries, st *media.Storage, ws uuid.UUID, dir string, maxBytes int64) (Report, error) {
	var rep Report
	tpl := prompt.Default()
	tid, err := imagegen.DefaultTemplateID(ctx, q, ws, imagegen.KindProduct)
	if err != nil {
		return rep, err
	}
	bannerTid, err := imagegen.DefaultTemplateID(ctx, q, ws, imagegen.KindBanner)
	if err != nil {
		return rep, err
	}
	row, err := q.CurrentTemplateVersion(ctx, tid)
	switch {
	case err == nil:
		rep.add("template: workspace đã có version, bỏ qua")
		if err := json.Unmarshal(row.Body, &tpl); err != nil {
			return rep, err
		}
	case !errors.Is(err, pgx.ErrNoRows):
		return rep, err
	default:
		raw, err := os.ReadFile(filepath.Join(dir, "template.json"))
		if err != nil {
			return rep, err
		}
		if tpl, err = ConvertTemplate(raw); err != nil {
			return rep, fmt.Errorf("legacy template.json: %w", err)
		}
		body, _ := json.Marshal(tpl)
		for _, id := range []uuid.UUID{tid, bannerTid} { // the legacy template held both scenes and layouts
			if _, err := q.AppendTemplateVersion(ctx, repository.AppendTemplateVersionParams{WorkspaceID: ws, TemplateID: id, Body: body, Note: "Import từ CLI cũ"}); err != nil {
				return rep, err
			}
		}
		rep.add("template: đã import thành version 1")
	}

	raw, err := os.ReadFile(filepath.Join(dir, "products.json"))
	if err != nil {
		return rep, err
	}
	var products []oldProduct
	if err := json.Unmarshal(raw, &products); err != nil {
		return rep, fmt.Errorf("legacy products.json: %w", err)
	}
	existing, err := q.ListProducts(ctx, ws)
	if err != nil {
		return rep, err
	}
	for _, op := range products {
		if slices.ContainsFunc(existing, func(p repository.Product) bool { return p.Sku == op.SKU }) {
			rep.add("%s: đã có, bỏ qua", op.SKU)
			continue
		}
		var scenes []string
		for _, s := range op.Scenes {
			if _, ok := tpl.Scene(s); ok {
				scenes = append(scenes, s)
			}
		}
		if len(op.Scenes) == 0 { // legacy default: every template scene
			for _, s := range tpl.Scenes {
				scenes = append(scenes, s.Name)
			}
		}
		p, err := q.CreateProduct(ctx, repository.CreateProductParams{
			WorkspaceID: ws, Sku: op.SKU, Name: op.Name, Subject: op.Subject, Type: op.Type,
			Locks: nonNil(op.Locks), Accessories: op.Accessories, Scenes: nonNil(scenes),
		})
		if err != nil {
			return rep, fmt.Errorf("%s: %w", op.SKU, err)
		}
		photos := 0
		files, _ := os.ReadDir(filepath.Join(dir, "products", op.SKU))
		for _, f := range files {
			ext := strings.ToLower(filepath.Ext(f.Name()))
			scene := strings.ToLower(strings.TrimSuffix(f.Name(), filepath.Ext(f.Name())))
			if f.IsDir() || !slices.Contains(sourceExts, ext) || (scene != handlers.FallbackScene && !slices.Contains(scenes, scene)) {
				continue
			}
			b, err := os.ReadFile(filepath.Join(dir, "products", op.SKU, f.Name()))
			if err == nil {
				err = handlers.SaveSource(ctx, q, st, p, scene, b, maxBytes)
			}
			if err != nil {
				return rep, fmt.Errorf("%s/%s: %w", op.SKU, f.Name(), err)
			}
			photos++
		}
		rep.add("%s: đã tạo, %d ảnh gốc", op.SKU, photos)
	}
	return rep, importBanners(ctx, q, ws, dir, tpl, &rep)
}

func importBanners(ctx context.Context, q *repository.Queries, ws uuid.UUID, dir string, tpl prompt.Template, rep *Report) error {
	raw, err := os.ReadFile(filepath.Join(dir, "banners.json"))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var banners []oldBanner
	if err := json.Unmarshal(raw, &banners); err != nil {
		return fmt.Errorf("legacy banners.json: %w", err)
	}
	products, err := q.ListProducts(ctx, ws)
	if err != nil {
		return err
	}
	existing, err := q.ListBanners(ctx, ws)
	if err != nil {
		return err
	}
	for _, ob := range banners {
		if slices.ContainsFunc(existing, func(b repository.Banner) bool { return b.Slug == ob.ID }) {
			rep.add("banner %s: đã có, bỏ qua", ob.ID)
			continue
		}
		if _, ok := tpl.Layout(ob.Layout); !ok {
			rep.add("banner %s: layout %q không có trong template, bỏ qua", ob.ID, ob.Layout)
			continue
		}
		ids := []uuid.UUID{}
		for _, sku := range ob.Products {
			if i := slices.IndexFunc(products, func(p repository.Product) bool { return p.Sku == sku }); i >= 0 {
				ids = append(ids, products[i].ID)
			}
		}
		text := ob.Text
		if len(text) == 0 {
			text = json.RawMessage("{}")
		}
		title := ob.ID
		var t struct{ Headline string }
		if json.Unmarshal(text, &t) == nil && t.Headline != "" {
			title = t.Headline
		}
		if _, err := q.CreateBanner(ctx, repository.CreateBannerParams{WorkspaceID: ws, Slug: ob.ID, Title: title, Layout: ob.Layout, Scene: ob.Scene, ProductIds: ids, Text: text}); err != nil {
			return fmt.Errorf("banner %s: %w", ob.ID, err)
		}
		rep.add("banner %s: đã tạo (%d sản phẩm tham chiếu)", ob.ID, len(ids))
	}
	return nil
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
