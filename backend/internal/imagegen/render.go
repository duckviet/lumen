package imagegen

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	_ "image/png"
	"strconv"

	"lumen/backend/internal/overlay"
	"lumen/backend/internal/prompt"
	"lumen/backend/internal/render"
	repository "lumen/backend/internal/repository/generated"
)

// ProductOutputEdge: product photos are delivered at 1200×1200.
const ProductOutputEdge = 1200

// FinishLabel identifies the finish a render was made with.
func FinishLabel(f render.Finish) string {
	return fmt.Sprintf("grain=%g vignette=%g", f.Grain, f.Vignette)
}

// Target is how one generation is delivered: owner slug, output size, optional text overlay, and
// Label, which changes whenever any of that (or the finish) changes, marking older renders stale.
type Target struct {
	Slug    string
	W, H    int
	Overlay bool
	Zone    prompt.Box
	Text    overlay.Text
	Finish  render.Finish
	Kit     prompt.BrandKit
	Label   string
}

// OwnerSlug is the product SKU, banner slug or template preview name that names the generation's files.
func OwnerSlug(ctx context.Context, q *repository.Queries, g repository.Generation) (string, error) {
	if g.PreviewTemplateID != nil {
		return "minh-hoa-" + g.PreviewTemplateID.String()[:8], nil
	}
	if g.ProductID != nil {
		p, err := q.GetProduct(ctx, repository.GetProductParams{ID: *g.ProductID, WorkspaceID: g.WorkspaceID})
		return p.Sku, err
	}
	if g.BannerID == nil {
		return "", errors.New("generation has no owner")
	}
	b, err := q.GetBanner(ctx, repository.GetBannerParams{ID: *g.BannerID, WorkspaceID: g.WorkspaceID})
	return b.Slug, err
}

// TargetFor is how g is delivered under template r (see TemplateFor).
func TargetFor(ctx context.Context, q *repository.Queries, r Resolved, g repository.Generation) (Target, error) {
	tpl := r.Body
	t := Target{Finish: render.Finish{Grain: tpl.Finish.Grain, Vignette: tpl.Finish.Vignette}, Kit: r.Kit}
	t.Label = FinishLabel(t.Finish)
	slug, err := OwnerSlug(ctx, q, g)
	if err != nil {
		return t, err
	}
	t.Slug = slug
	if g.BannerID == nil {
		t.W, t.H = ProductOutputEdge, ProductOutputEdge
		return t, nil
	}
	b, err := q.GetBanner(ctx, repository.GetBannerParams{ID: *g.BannerID, WorkspaceID: g.WorkspaceID})
	if err != nil {
		return t, err
	}
	l, ok := tpl.Layout(g.Scene)
	if !ok {
		return t, fmt.Errorf("Layout %q không còn trong template", g.Scene)
	}
	t.W, t.H, t.Overlay = l.Width, l.Height, l.Overlay && l.TextZone != nil
	if t.Overlay {
		t.Zone = overlay.Intersect(*l.TextZone, overlay.SafeZone(l.Width, l.Height, l.AlsoShownAt))
		if err := json.Unmarshal(b.Text, &t.Text); err != nil {
			return t, err
		}
	}
	drawn := r.Kit // the overlay draws colours, fonts, logo and button; the kit's prompt words do not reach it
	drawn.Prompt, drawn.Negative = "", ""
	id, _ := json.Marshal([]any{l, t.Text, drawn})
	sum := sha256.Sum256(id)
	t.Label += " layout+text=" + hex.EncodeToString(sum[:4])
	return t, nil
}

// Render produces the WebP deliverable of a done generation. raw is the generated PNG when the
// caller already has it; otherwise it is read from storage. Rendering never calls a provider.
func (w *Worker) Render(ctx context.Context, g repository.Generation, raw []byte) error {
	err := w.render(ctx, g, raw)
	if err != nil {
		_ = w.Q.SetRenderError(context.WithoutCancel(ctx), repository.SetRenderErrorParams{ID: g.ID, RenderError: err.Error()})
	}
	return err
}

func (w *Worker) render(ctx context.Context, g repository.Generation, raw []byte) error {
	if raw == nil {
		var err error
		if raw, err = w.Storage.Get(ctx, g.OutputKey); err != nil {
			return err
		}
	}
	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return fmt.Errorf("ảnh gen không đọc được: %w", err)
	}
	tpl, err := TemplateFor(ctx, w.Q, g)
	if err != nil {
		return err
	}
	t, err := TargetFor(ctx, w.Q, tpl, g)
	if err != nil {
		return err
	}
	seed, _ := strconv.ParseUint(g.CacheKey[:16], 16, 64) // same inputs => same bytes => reviews stay valid
	var out image.Image = render.Apply(img, t.W, t.H, t.Finish, seed)
	if t.Overlay {
		var get func(context.Context, string) ([]byte, error)
		if w.Storage != nil {
			get = w.Storage.Get
		}
		brand, err := BrandFor(ctx, get, t.Kit)
		if err != nil {
			return err
		}
		if out, err = overlay.Render(ctx, out, t.W, t.H, t.Zone, t.Text, brand); err != nil {
			return err
		}
	}
	webp, err := render.EncodeWebP(ctx, out, 88)
	if err != nil {
		return err
	}
	sum := sha256.Sum256(webp)
	sha := hex.EncodeToString(sum[:])
	ws, err := w.Q.GetWorkspace(ctx, g.WorkspaceID)
	if err != nil {
		return err
	}
	key := fmt.Sprintf("renders/%s/%s/%s/%s-v%d-%s.webp", ws.Slug, t.Slug, g.Scene, g.Quality, g.Variant, sha[:8])
	if err := w.Storage.Put(ctx, key, webp, "image/webp"); err != nil {
		return err
	}
	return w.Q.SetRender(ctx, repository.SetRenderParams{ID: g.ID, RenderKey: key, RenderSha256: sha, RenderFinish: t.Label})
}
