package imagegen

import (
	"context"
	"encoding/json"
	"errors"
	"image"
	"strings"
	"sync"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"golang.org/x/image/font/opentype"

	"lumen/backend/internal/overlay"
	"lumen/backend/internal/prompt"
	repository "lumen/backend/internal/repository/generated"
)

// Resolved is a template body with its brand kit applied: what prompts and renders use.
type Resolved struct {
	ID      uuid.UUID
	Version int32 // 0 = never saved: the built-in default body
	Body    prompt.Template
	Kit     prompt.BrandKit
}

// Template kinds: product photos (scenes) or banners (layouts). Each kind has its own default.
const (
	KindProduct = "product"
	KindBanner  = "banner"
)

// DefaultTemplateID is the workspace's default template of kind, created on first use.
func DefaultTemplateID(ctx context.Context, q *repository.Queries, ws uuid.UUID, kind string) (uuid.UUID, error) {
	t, err := q.DefaultTemplate(ctx, repository.DefaultTemplateParams{WorkspaceID: ws, Kind: kind})
	if errors.Is(err, pgx.ErrNoRows) {
		if err = q.EnsureDefaultTemplate(ctx, repository.EnsureDefaultTemplateParams{WorkspaceID: ws, Kind: kind}); err != nil {
			return uuid.Nil, err
		}
		t, err = q.DefaultTemplate(ctx, repository.DefaultTemplateParams{WorkspaceID: ws, Kind: kind})
	}
	return t.ID, err
}

// TemplateIDOf is a product's or banner's own template, else the workspace default of that kind.
func TemplateIDOf(ctx context.Context, q *repository.Queries, ws uuid.UUID, kind string, own *uuid.UUID) (uuid.UUID, error) {
	if own != nil {
		return *own, nil
	}
	return DefaultTemplateID(ctx, q, ws, kind)
}

// LoadKit returns a kit's current version; no kit or a kit never saved is the built-in one.
func LoadKit(ctx context.Context, q *repository.Queries, id *uuid.UUID) (prompt.BrandKit, int32, error) {
	k := prompt.DefaultKit()
	if id == nil {
		return k, 0, nil
	}
	row, err := q.CurrentBrandKitVersion(ctx, *id)
	if errors.Is(err, pgx.ErrNoRows) {
		return k, 0, nil
	}
	if err != nil {
		return k, 0, err
	}
	return k, row.Version, json.Unmarshal(row.Body, &k)
}

// LoadTemplate returns template id's current version resolved with its kit.
func LoadTemplate(ctx context.Context, q *repository.Queries, ws, id uuid.UUID) (Resolved, error) {
	r := Resolved{ID: id, Body: prompt.Default()}
	row, err := q.CurrentTemplateVersion(ctx, id)
	switch {
	case err == nil:
		r.Version = row.Version
		if err := json.Unmarshal(row.Body, &r.Body); err != nil {
			return r, err
		}
	case !errors.Is(err, pgx.ErrNoRows):
		return r, err
	}
	return ResolveBody(ctx, q, ws, id, r.Version, r.Body)
}

// ResolveBody applies template id's kit to body, saved or not (prompt preview, template previews).
func ResolveBody(ctx context.Context, q *repository.Queries, ws, id uuid.UUID, version int32, body prompt.Template) (Resolved, error) {
	t, err := q.GetTemplate(ctx, repository.GetTemplateParams{ID: id, WorkspaceID: ws})
	if err != nil {
		return Resolved{}, err
	}
	k, _, err := LoadKit(ctx, q, t.BrandKitID)
	return Resolved{ID: id, Version: version, Body: body.Resolve(k), Kit: k}, err
}

// TemplateFor is what a generation renders with: its template's current version, or for a
// template preview the body it was made from.
func TemplateFor(ctx context.Context, q *repository.Queries, g repository.Generation) (Resolved, error) {
	if g.PreviewTemplateID != nil {
		var in struct {
			Body prompt.Template `json:"body"`
		}
		if err := json.Unmarshal(g.Inputs, &in); err != nil {
			return Resolved{}, err
		}
		return ResolveBody(ctx, q, g.WorkspaceID, *g.PreviewTemplateID, g.TemplateVersion, in.Body)
	}
	return LoadTemplate(ctx, q, g.WorkspaceID, g.TemplateID)
}

// Templates memoizes TemplateFor across the images of one request.
type Templates struct {
	Q *repository.Queries
	m map[uuid.UUID]Resolved
}

func (t *Templates) For(ctx context.Context, g repository.Generation) (Resolved, error) {
	if g.PreviewTemplateID != nil {
		return TemplateFor(ctx, t.Q, g)
	}
	return t.Get(ctx, g.WorkspaceID, g.TemplateID)
}

func (t *Templates) Get(ctx context.Context, ws, id uuid.UUID) (Resolved, error) {
	if r, ok := t.m[id]; ok {
		return r, nil
	}
	r, err := LoadTemplate(ctx, t.Q, ws, id)
	if err == nil {
		if t.m == nil {
			t.m = map[uuid.UUID]Resolved{}
		}
		t.m[id] = r
	}
	return r, err
}

// assets caches parsed uploaded fonts and logos by storage key; keys hold a content hash, so entries never go stale.
var assets sync.Map

// BrandFor loads what the overlay draws with for kit k; uploaded fonts and logos come from get.
func BrandFor(ctx context.Context, get func(context.Context, string) ([]byte, error), k prompt.BrandKit) (overlay.Brand, error) {
	b, err := overlay.DefaultBrand()
	if err != nil {
		return b, err
	}
	b.Primary, b.Accent, b.AccentLight, b.Text = overlay.Hex(k.Colors.Primary), overlay.Hex(k.Colors.Accent), overlay.Hex(k.Colors.AccentLight), overlay.Hex(k.Colors.Text)
	b.ButtonFill, b.ButtonText, b.ButtonRadius = overlay.Hex(k.Button.Fill), overlay.Hex(k.Button.Text), k.Button.Radius
	asset := func(key string, parse func([]byte) (any, error)) (any, error) {
		if v, ok := assets.Load(key); ok {
			return v, nil
		}
		if get == nil {
			return nil, errors.New("chưa cấu hình R2: không đọc được font hoặc logo đã upload")
		}
		raw, err := get(ctx, key)
		if err != nil {
			return nil, err
		}
		v, err := parse(raw)
		if err == nil {
			assets.Store(key, v)
		}
		return v, err
	}
	for _, f := range []struct {
		dst  **opentype.Font
		name string
	}{{&b.Heading, k.Fonts.Heading}, {&b.Body, k.Fonts.Body}, {&b.BodyBold, k.Fonts.BodyBold}, {&b.Script, k.Fonts.Script}} {
		if !strings.HasPrefix(f.name, prompt.AssetPrefix) {
			if *f.dst, err = overlay.BuiltinFont(f.name); err != nil {
				return b, err
			}
			continue
		}
		v, err := asset(f.name, func(raw []byte) (any, error) { return overlay.ParseFont(raw) })
		if err != nil {
			return b, err
		}
		*f.dst = v.(*opentype.Font)
	}
	logo := k.Logo.Light // the scrim is the primary colour: a dark scrim wants the light logo
	if !overlay.Dark(b.Primary) && k.Logo.Dark != "" {
		logo = k.Logo.Dark
	}
	b.LogoTint = k.Logo.Tint || logo == "" // the built-in logo is a shape only
	if logo != "" {
		v, err := asset(logo, func(raw []byte) (any, error) { return overlay.DecodeLogo(raw) })
		if err != nil {
			return b, err
		}
		b.Logo = v.(image.Image)
	}
	return b, nil
}
