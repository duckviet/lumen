package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	"lumen/backend/internal/imagegen"
	"lumen/backend/internal/overlay"
	"lumen/backend/internal/prompt"
	repository "lumen/backend/internal/repository/generated"
)

type Banner struct {
	ID         string       `json:"id"`
	Slug       string       `json:"slug"`
	Title      string       `json:"title"`
	Layout     string       `json:"layout"`
	Scene      string       `json:"scene"`
	ProductIDs []string     `json:"productIds"`
	Text       overlay.Text `json:"text"`
	TemplateID *string      `json:"templateId"` // null = the workspace default template
	UpdatedAt  string       `json:"updatedAt"`
}

func toBanner(b repository.Banner) Banner {
	out := Banner{ID: b.ID.String(), Slug: b.Slug, Title: b.Title, Layout: b.Layout, Scene: b.Scene, ProductIDs: []string{}, TemplateID: idString(b.TemplateID), UpdatedAt: iso(b.UpdatedAt)}
	for _, id := range b.ProductIds {
		out.ProductIDs = append(out.ProductIDs, id.String())
	}
	_ = json.Unmarshal(b.Text, &out.Text)
	return out
}

type bannerInput struct {
	Slug       string       `json:"slug,omitempty"`
	Title      string       `json:"title"`
	Layout     string       `json:"layout"`
	Scene      string       `json:"scene"`
	ProductIDs []string     `json:"productIds"`
	Text       overlay.Text `json:"text"`
	TemplateID *string      `json:"templateId,omitempty"`
}

// cleanedBanner is a banner input checked against its template and the workspace's products.
type cleanedBanner struct {
	ids      []uuid.UUID
	text     []byte
	template *uuid.UUID
}

// clean validates the input against the chosen template and workspace products; it answers 400 itself.
func (a *API) cleanBanner(c *gin.Context, in *bannerInput) (cleanedBanner, bool) {
	var out cleanedBanner
	in.Title, in.Scene = strings.TrimSpace(in.Title), strings.TrimSpace(in.Scene)
	for _, f := range []*string{&in.Text.Tagline, &in.Text.Headline, &in.Text.Subline, &in.Text.CTA, &in.Text.Note} {
		*f = strings.TrimSpace(*f)
		if len(*f) > 300 {
			fail(c, http.StatusBadRequest, "invalid_input", "Mỗi dòng chữ tối đa 300 ký tự")
			return out, false
		}
	}
	if in.Title == "" {
		fail(c, http.StatusBadRequest, "invalid_input", "Cần tên banner")
		return out, false
	}
	ctx, ws := c.Request.Context(), current(c).WorkspaceID
	tid, ok := a.parseTemplateID(c, imagegen.KindBanner, in.TemplateID)
	if !ok {
		return out, false
	}
	tpl, ok := a.templateOf(c, imagegen.KindBanner, tid)
	if !ok {
		return out, false
	}
	if _, ok := tpl.Body.Layout(in.Layout); !ok {
		fail(c, http.StatusBadRequest, "unknown_layout", "Layout \""+in.Layout+"\" không có trong template")
		return out, false
	}
	products, err := a.Q.ListProducts(ctx, ws)
	if err != nil {
		internal(c, err)
		return out, false
	}
	ids := []uuid.UUID{}
	for _, raw := range in.ProductIDs {
		id, err := uuid.Parse(raw)
		if err != nil || !slices.ContainsFunc(products, func(p repository.Product) bool { return p.ID == id }) {
			fail(c, http.StatusBadRequest, "unknown_product", "Sản phẩm tham chiếu không tồn tại")
			return out, false
		}
		if !slices.Contains(ids, id) {
			ids = append(ids, id)
		}
	}
	if len(ids) > 4 {
		fail(c, http.StatusBadRequest, "invalid_input", "Tối đa 4 sản phẩm tham chiếu")
		return out, false
	}
	out.ids, out.template = ids, tid
	out.text, _ = json.Marshal(in.Text)
	return out, true
}

func (a *API) ListBanners(c *gin.Context) {
	rows, err := a.Q.ListBanners(c.Request.Context(), current(c).WorkspaceID)
	if err != nil {
		internal(c, err)
		return
	}
	out := make([]Banner, len(rows))
	for i, b := range rows {
		out[i] = toBanner(b)
	}
	c.JSON(http.StatusOK, out)
}

func (a *API) loadBanner(c *gin.Context) (repository.Banner, bool) {
	id, err := uuid.Parse(c.Param("id"))
	if err == nil {
		b, err := a.Q.GetBanner(c.Request.Context(), repository.GetBannerParams{ID: id, WorkspaceID: current(c).WorkspaceID})
		if err == nil {
			return b, true
		}
		if !notFound(err) {
			internal(c, err)
			return b, false
		}
	}
	fail(c, http.StatusNotFound, "not_found", "Không tìm thấy banner")
	return repository.Banner{}, false
}

func (a *API) GetBanner(c *gin.Context) {
	if b, ok := a.loadBanner(c); ok {
		c.JSON(http.StatusOK, toBanner(b))
	}
}

func (a *API) CreateBanner(c *gin.Context) {
	var in bannerInput
	if err := c.ShouldBindJSON(&in); err != nil {
		fail(c, http.StatusBadRequest, "invalid_input", "Dữ liệu không hợp lệ")
		return
	}
	in.Slug = strings.TrimSpace(in.Slug)
	if !skuPattern.MatchString(in.Slug) {
		fail(c, http.StatusBadRequest, "invalid_input", "Mã banner chỉ gồm chữ thường không dấu, số và '-' (2-81 ký tự)")
		return
	}
	cb, ok := a.cleanBanner(c, &in)
	if !ok {
		return
	}
	b, err := a.Q.CreateBanner(c.Request.Context(), repository.CreateBannerParams{
		WorkspaceID: current(c).WorkspaceID, Slug: in.Slug, Title: in.Title, Layout: in.Layout, Scene: in.Scene, ProductIds: cb.ids, Text: cb.text, TemplateID: cb.template,
	})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		fail(c, http.StatusConflict, "slug_taken", "Mã banner này đã tồn tại")
		return
	}
	if err != nil {
		internal(c, err)
		return
	}
	c.JSON(http.StatusCreated, toBanner(b))
}

// UpdateBanner: the slug is fixed (it names exported files). Changing only the text needs no new
// images: the overlay is re-rendered for free.
func (a *API) UpdateBanner(c *gin.Context) {
	b, ok := a.loadBanner(c)
	if !ok {
		return
	}
	var in bannerInput
	if err := c.ShouldBindJSON(&in); err != nil {
		fail(c, http.StatusBadRequest, "invalid_input", "Dữ liệu không hợp lệ")
		return
	}
	cb, ok := a.cleanBanner(c, &in)
	if !ok {
		return
	}
	b, err := a.Q.UpdateBanner(c.Request.Context(), repository.UpdateBannerParams{
		ID: b.ID, WorkspaceID: b.WorkspaceID, Title: in.Title, Layout: in.Layout, Scene: in.Scene, ProductIds: cb.ids, Text: cb.text, TemplateID: cb.template,
	})
	if err != nil {
		internal(c, err)
		return
	}
	c.JSON(http.StatusOK, toBanner(b))
}

func (a *API) DeleteBanner(c *gin.Context) {
	b, ok := a.loadBanner(c)
	if !ok {
		return
	}
	_, err := a.Q.DeleteBanner(c.Request.Context(), repository.DeleteBannerParams{ID: b.ID, WorkspaceID: b.WorkspaceID})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		fail(c, http.StatusConflict, "has_generations", "Banner đã có ảnh gen nên không xoá được (giữ lịch sử để tái tạo)")
		return
	}
	if err != nil {
		internal(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// resolveBanner: one slot (the banner's layout). Reference products contribute their photo
// ("source", else the first scene photo) and their locks.
func (a *API) resolveBanner(c *gin.Context, _ generateInput) (owner, bool) {
	b, ok := a.loadBanner(c)
	if !ok {
		return owner{}, false
	}
	r, ok := a.templateOf(c, imagegen.KindBanner, b.TemplateID)
	if !ok {
		return owner{}, false
	}
	tpl := r.Body
	l, ok := tpl.Layout(b.Layout)
	if !ok {
		fail(c, http.StatusBadRequest, "unknown_layout", "Layout \""+b.Layout+"\" không còn trong template")
		return owner{}, false
	}
	ctx := c.Request.Context()
	s := slot{name: b.Layout, outW: l.Width, outH: l.Height, keys: []string{}, hashes: []string{}}
	var refs []prompt.Product
	for _, id := range b.ProductIds {
		p, err := a.Q.GetProduct(ctx, repository.GetProductParams{ID: id, WorkspaceID: b.WorkspaceID})
		if notFound(err) {
			continue // product deleted since: just drop the reference
		}
		if err != nil {
			internal(c, err)
			return owner{}, false
		}
		refs = append(refs, prompt.Product{Name: p.Name, Subject: p.Subject, Locks: p.Locks})
		srcs, err := a.Q.ListSourcesOfProduct(ctx, p.ID)
		if err != nil {
			internal(c, err)
			return owner{}, false
		}
		if i := slices.IndexFunc(srcs, func(s repository.ProductSource) bool { return s.Scene == FallbackScene }); i >= 0 {
			srcs[0] = srcs[i]
		}
		if len(srcs) > 0 {
			s.keys, s.hashes = append(s.keys, srcs[0].Key), append(s.hashes, srcs[0].Sha256)
		}
	}
	text, err := tpl.BannerPrompt(b.Layout, b.Scene, refs)
	if err != nil {
		fail(c, http.StatusBadRequest, "unknown_layout", err.Error())
		return owner{}, false
	}
	s.prompt = text
	full := toBanner(b)
	inputs, err := json.Marshal(bannerInput{Title: full.Title, Layout: full.Layout, Scene: full.Scene, ProductIDs: full.ProductIDs, Text: full.Text, TemplateID: full.TemplateID})
	if err != nil {
		internal(c, err)
		return owner{}, false
	}
	return owner{bannerID: &b.ID, tpl: r, slots: []slot{s}, defaultVariants: 2, inputs: inputs}, true
}

func (a *API) EstimateBannerGeneration(c *gin.Context) { a.planGeneration(c, true, a.resolveBanner) }
func (a *API) GenerateBanner(c *gin.Context)           { a.planGeneration(c, false, a.resolveBanner) }

func (a *API) ListBannerGenerations(c *gin.Context) {
	b, ok := a.loadBanner(c)
	if !ok {
		return
	}
	rows, err := a.Q.ListBannerGenerations(c.Request.Context(), repository.ListBannerGenerationsParams{BannerID: &b.ID, WorkspaceID: b.WorkspaceID})
	if err != nil {
		internal(c, err)
		return
	}
	a.listGenerations(c, rows)
}

func (a *API) RenderBanner(c *gin.Context) {
	b, ok := a.loadBanner(c)
	if !ok {
		return
	}
	rows, err := a.Q.ListDoneGenerationsOfBanner(c.Request.Context(), repository.ListDoneGenerationsOfBannerParams{BannerID: &b.ID, WorkspaceID: b.WorkspaceID})
	if err != nil {
		internal(c, err)
		return
	}
	a.renderAll(c, rows)
}
