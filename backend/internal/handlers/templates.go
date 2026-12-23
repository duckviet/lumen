package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	"lumen/backend/internal/imagegen"
	"lumen/backend/internal/prompt"
	repository "lumen/backend/internal/repository/generated"
)

// TemplateVersion is a template's meta with one version of its body (the saved body, before the kit is applied).
type TemplateVersion struct {
	ID         string          `json:"id"`
	Name       string          `json:"name"`
	Kind       string          `json:"kind"`
	Tags       []string        `json:"tags"`
	BrandKitID *string         `json:"brandKitId"`
	IsDefault  bool            `json:"isDefault"`
	Archived   bool            `json:"archived"`
	CoverURL   string          `json:"coverUrl"`
	Version    int32           `json:"version"` // 0 = built-in default, never saved
	Body       prompt.Template `json:"body"`
	Note       string          `json:"note"`
	CreatedAt  string          `json:"createdAt,omitempty"`
}

type TemplateSummary struct {
	ID         string   `json:"id"`
	Name       string   `json:"name"`
	Kind       string   `json:"kind"`
	Tags       []string `json:"tags"`
	BrandKitID *string  `json:"brandKitId"`
	IsDefault  bool     `json:"isDefault"`
	Archived   bool     `json:"archived"`
	CoverURL   string   `json:"coverUrl"`
	Version    int32    `json:"version"`
	Products   int32    `json:"products"`
	Banners    int32    `json:"banners"`
	CreatedAt  string   `json:"createdAt"`
}

type TemplateVersionSummary struct {
	Version   int32  `json:"version"`
	Note      string `json:"note"`
	Author    string `json:"author"`
	CreatedAt string `json:"createdAt"`
}

func idString(id *uuid.UUID) *string {
	if id == nil {
		return nil
	}
	s := id.String()
	return &s
}

// loadTemplateRow is the template named by :id, or the product default on the /template routes. Answers 404 itself.
func (a *API) loadTemplateRow(c *gin.Context) (repository.Template, bool) {
	ctx, ws := c.Request.Context(), current(c).WorkspaceID
	raw := c.Param("id")
	var id uuid.UUID
	var err error
	if raw == "" {
		id, err = imagegen.DefaultTemplateID(ctx, a.Q, ws, imagegen.KindProduct)
		if err != nil {
			internal(c, err)
			return repository.Template{}, false
		}
	} else if id, err = uuid.Parse(raw); err != nil {
		fail(c, http.StatusNotFound, "not_found", "Không tìm thấy template")
		return repository.Template{}, false
	}
	t, err := a.Q.GetTemplate(ctx, repository.GetTemplateParams{ID: id, WorkspaceID: ws})
	if notFound(err) {
		fail(c, http.StatusNotFound, "not_found", "Không tìm thấy template")
		return t, false
	}
	if err != nil {
		internal(c, err)
		return t, false
	}
	return t, true
}

// rawBody is template id's current saved body (not resolved with its kit), or the built-in default as version 0.
func (a *API) rawBody(ctx context.Context, id uuid.UUID) (prompt.Template, int32, error) {
	row, err := a.Q.CurrentTemplateVersion(ctx, id)
	if notFound(err) {
		return prompt.Default(), 0, nil
	}
	if err != nil {
		return prompt.Template{}, 0, err
	}
	var t prompt.Template
	return t, row.Version, json.Unmarshal(row.Body, &t)
}

func (a *API) templateMeta(t repository.Template) TemplateVersion {
	out := TemplateVersion{ID: t.ID.String(), Name: t.Name, Kind: t.Kind, Tags: t.Tags, BrandKitID: idString(t.BrandKitID), IsDefault: t.IsDefault, Archived: t.Archived}
	if t.CoverKey != "" {
		out.CoverURL = a.publicURL(t.CoverKey)
	}
	return out
}

func (a *API) respondVersion(c *gin.Context, status int, t repository.Template, row repository.TemplateVersion) {
	out := a.templateMeta(t)
	if err := json.Unmarshal(row.Body, &out.Body); err != nil {
		internal(c, err)
		return
	}
	out.Version, out.Note, out.CreatedAt = row.Version, row.Note, iso(row.CreatedAt)
	c.JSON(status, out)
}

func (a *API) GetTemplate(c *gin.Context) {
	t, ok := a.loadTemplateRow(c)
	if !ok {
		return
	}
	row, err := a.Q.CurrentTemplateVersion(c.Request.Context(), t.ID)
	if notFound(err) {
		out := a.templateMeta(t)
		out.Body, out.Note = prompt.Default(), "Template mặc định"
		c.JSON(http.StatusOK, out)
		return
	}
	if err != nil {
		internal(c, err)
		return
	}
	a.respondVersion(c, http.StatusOK, t, row)
}

func (a *API) ListTemplates(c *gin.Context) {
	ctx, ws := c.Request.Context(), current(c).WorkspaceID
	for _, kind := range []string{imagegen.KindProduct, imagegen.KindBanner} {
		if _, err := imagegen.DefaultTemplateID(ctx, a.Q, ws, kind); err != nil {
			internal(c, err)
			return
		}
	}
	rows, err := a.Q.ListTemplates(ctx, ws)
	if err != nil {
		internal(c, err)
		return
	}
	out := make([]TemplateSummary, len(rows))
	for i, r := range rows {
		out[i] = TemplateSummary{
			ID: r.ID.String(), Name: r.Name, Kind: r.Kind, Tags: r.Tags, BrandKitID: idString(r.BrandKitID), IsDefault: r.IsDefault, Archived: r.Archived,
			Version: r.Version, Products: r.Products, Banners: r.Banners, CreatedAt: iso(r.CreatedAt),
		}
		if r.CoverKey != "" {
			out[i].CoverURL = a.publicURL(r.CoverKey)
		}
	}
	c.JSON(http.StatusOK, out)
}

type templateMetaInput struct {
	Name       string   `json:"name"`
	Tags       []string `json:"tags"`
	BrandKitID *string  `json:"brandKitId"`
	Archived   bool     `json:"archived"`
}

// clean trims name and tags and resolves the kit id in this workspace; it answers 400 itself.
func (a *API) cleanTemplateMeta(c *gin.Context, in *templateMetaInput) (*uuid.UUID, bool) {
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" || len([]rune(in.Name)) > 80 {
		fail(c, http.StatusBadRequest, "invalid_input", "Tên template từ 1 đến 80 ký tự")
		return nil, false
	}
	tags := []string{}
	for _, t := range in.Tags {
		if t = strings.TrimSpace(t); t != "" && !slices.Contains(tags, t) {
			tags = append(tags, t)
		}
	}
	if len(tags) > 10 || slices.ContainsFunc(tags, func(t string) bool { return len([]rune(t)) > 30 }) {
		fail(c, http.StatusBadRequest, "invalid_input", "Tối đa 10 nhãn, mỗi nhãn tối đa 30 ký tự")
		return nil, false
	}
	in.Tags = tags
	if in.BrandKitID == nil || *in.BrandKitID == "" {
		return nil, true
	}
	id, err := uuid.Parse(*in.BrandKitID)
	if err != nil {
		fail(c, http.StatusBadRequest, "unknown_brand_kit", "Brand kit không tồn tại")
		return nil, false
	}
	if _, err := a.Q.GetBrandKit(c.Request.Context(), repository.GetBrandKitParams{ID: id, WorkspaceID: current(c).WorkspaceID}); notFound(err) {
		fail(c, http.StatusBadRequest, "unknown_brand_kit", "Brand kit không tồn tại")
		return nil, false
	} else if err != nil {
		internal(c, err)
		return nil, false
	}
	return &id, true
}

// CreateTemplate makes a template from a body (AI), a copy of another template, or the default with styles on.
func (a *API) CreateTemplate(c *gin.Context) {
	var in struct {
		templateMetaInput
		Kind   string           `json:"kind"`
		FromID *string          `json:"fromId"`
		Body   *prompt.Template `json:"body"`
		Note   string           `json:"note"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		fail(c, http.StatusBadRequest, "invalid_input", "Dữ liệu không hợp lệ")
		return
	}
	ctx, acc := c.Request.Context(), current(c)
	var body prompt.Template
	note := strings.TrimSpace(in.Note)
	switch {
	case in.Body != nil:
		body = *in.Body
	case in.FromID != nil && *in.FromID != "":
		c.Params = append(c.Params, gin.Param{Key: "id", Value: *in.FromID})
		from, ok := a.loadTemplateRow(c)
		if !ok {
			return
		}
		var err error
		if body, _, err = a.rawBody(ctx, from.ID); err != nil {
			internal(c, err)
			return
		}
		if in.BrandKitID == nil {
			in.BrandKitID = idString(from.BrandKitID)
		}
		in.Kind = from.Kind // a copy is always the same kind
		if note == "" {
			note = "Nhân bản từ " + from.Name
		}
	default:
		body = prompt.Default()
		s := prompt.DefaultStyle()
		body.Style, body.Brand = &s, ""
		if in.Kind == imagegen.KindBanner { // a new template starts with only its own kind's part
			body.Scenes = []prompt.Scene{}
		} else {
			body.Layouts = []prompt.Layout{}
		}
	}
	if in.Kind != imagegen.KindProduct && in.Kind != imagegen.KindBanner {
		fail(c, http.StatusBadRequest, "invalid_input", "Chọn loại template: ảnh sản phẩm hoặc banner")
		return
	}
	kit, ok := a.cleanTemplateMeta(c, &in.templateMetaInput)
	if !ok {
		return
	}
	if err := body.Validate(); err != nil {
		fail(c, http.StatusBadRequest, "invalid_template", err.Error())
		return
	}
	raw, err := json.Marshal(body)
	if err != nil {
		internal(c, err)
		return
	}
	t, err := a.Q.CreateTemplate(ctx, repository.CreateTemplateParams{WorkspaceID: acc.WorkspaceID, Name: in.Name, Tags: in.Tags, BrandKitID: kit, Kind: in.Kind})
	if err != nil {
		internal(c, err)
		return
	}
	if note == "" {
		note = "Tạo mới"
	}
	row, err := a.Q.AppendTemplateVersion(ctx, repository.AppendTemplateVersionParams{WorkspaceID: acc.WorkspaceID, TemplateID: t.ID, Body: raw, Note: note, AuthorID: &acc.ID})
	if err != nil {
		internal(c, err)
		return
	}
	a.respondVersion(c, http.StatusCreated, t, row)
}

// UpdateTemplateMeta renames, retags, archives or changes the kit; the body is versioned separately.
func (a *API) UpdateTemplateMeta(c *gin.Context) {
	t, ok := a.loadTemplateRow(c)
	if !ok {
		return
	}
	var in templateMetaInput
	if err := c.ShouldBindJSON(&in); err != nil {
		fail(c, http.StatusBadRequest, "invalid_input", "Dữ liệu không hợp lệ")
		return
	}
	kit, ok := a.cleanTemplateMeta(c, &in)
	if !ok {
		return
	}
	if in.Archived && t.IsDefault {
		fail(c, http.StatusBadRequest, "default_template", "Không lưu trữ được template mặc định: chọn template khác làm mặc định trước")
		return
	}
	row, err := a.Q.UpdateTemplateMeta(c.Request.Context(), repository.UpdateTemplateMetaParams{
		ID: t.ID, WorkspaceID: t.WorkspaceID, Name: in.Name, Tags: in.Tags, BrandKitID: kit, Archived: in.Archived,
	})
	if err != nil {
		internal(c, err)
		return
	}
	c.JSON(http.StatusOK, a.templateMeta(row))
}

func (a *API) SetDefaultTemplate(c *gin.Context) {
	t, ok := a.loadTemplateRow(c)
	if !ok {
		return
	}
	if t.Archived {
		fail(c, http.StatusBadRequest, "archived", "Template đã lưu trữ không làm mặc định được")
		return
	}
	ctx := c.Request.Context()
	if err := a.Q.ClearDefaultTemplate(ctx, repository.ClearDefaultTemplateParams{WorkspaceID: t.WorkspaceID, Kind: t.Kind}); err != nil {
		internal(c, err)
		return
	}
	if _, err := a.Q.MarkDefaultTemplate(ctx, repository.MarkDefaultTemplateParams{ID: t.ID, WorkspaceID: t.WorkspaceID}); err != nil {
		internal(c, err)
		return
	}
	t.IsDefault = true
	c.JSON(http.StatusOK, a.templateMeta(t))
}

func (a *API) GetTemplateVersion(c *gin.Context) {
	t, ok := a.loadTemplateRow(c)
	if !ok {
		return
	}
	v, err := strconv.Atoi(c.Param("version"))
	if err != nil || v < 1 {
		fail(c, http.StatusNotFound, "not_found", "Không có version này")
		return
	}
	row, err := a.Q.GetTemplateVersion(c.Request.Context(), repository.GetTemplateVersionParams{TemplateID: t.ID, Version: int32(v)}) //nolint:gosec // small positive
	if notFound(err) {
		fail(c, http.StatusNotFound, "not_found", "Không có version này")
		return
	}
	if err != nil {
		internal(c, err)
		return
	}
	a.respondVersion(c, http.StatusOK, t, row)
}

func (a *API) ListTemplateVersions(c *gin.Context) {
	t, ok := a.loadTemplateRow(c)
	if !ok {
		return
	}
	rows, err := a.Q.ListTemplateVersions(c.Request.Context(), t.ID)
	if err != nil {
		internal(c, err)
		return
	}
	out := make([]TemplateVersionSummary, len(rows))
	for i, r := range rows {
		out[i] = TemplateVersionSummary{Version: r.Version, Note: r.Note, Author: r.Author, CreatedAt: iso(r.CreatedAt)}
	}
	c.JSON(http.StatusOK, out)
}

// SaveTemplate appends a new version (admin only). Restoring an old version is saving its body again.
func (a *API) SaveTemplate(c *gin.Context) {
	t, ok := a.loadTemplateRow(c)
	if !ok {
		return
	}
	var in struct {
		Body prompt.Template `json:"body"`
		Note string          `json:"note"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		fail(c, http.StatusBadRequest, "invalid_input", "Template không đúng định dạng")
		return
	}
	if err := in.Body.Validate(); err != nil {
		fail(c, http.StatusBadRequest, "invalid_template", err.Error())
		return
	}
	body, err := json.Marshal(in.Body)
	if err != nil {
		internal(c, err)
		return
	}
	acc := current(c)
	row, err := a.Q.AppendTemplateVersion(c.Request.Context(), repository.AppendTemplateVersionParams{
		WorkspaceID: acc.WorkspaceID, TemplateID: t.ID, Body: body, Note: strings.TrimSpace(in.Note), AuthorID: &acc.ID,
	})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		fail(c, http.StatusConflict, "concurrent_save", "Có người vừa lưu template, tải lại rồi thử lại")
		return
	}
	if err != nil {
		internal(c, err)
		return
	}
	a.respondVersion(c, http.StatusOK, t, row)
}

// PreviewPrompt assembles the final prompt for a product and scene, from an unsaved body when given,
// with the template's brand kit applied. brand is the resolved brand block (written from the style).
func (a *API) PreviewPrompt(c *gin.Context) {
	var in struct {
		Body      *prompt.Template `json:"body"`
		ProductID string           `json:"productId"`
		Scene     string           `json:"scene"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		fail(c, http.StatusBadRequest, "invalid_input", "Dữ liệu không hợp lệ")
		return
	}
	ctx, ws := c.Request.Context(), current(c).WorkspaceID
	id, err := uuid.Parse(in.ProductID)
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_input", "Chọn một sản phẩm")
		return
	}
	p, err := a.Q.GetProduct(ctx, repository.GetProductParams{ID: id, WorkspaceID: ws})
	if notFound(err) {
		fail(c, http.StatusNotFound, "not_found", "Không tìm thấy sản phẩm")
		return
	}
	if err != nil {
		internal(c, err)
		return
	}
	var tid uuid.UUID
	if c.Param("id") != "" || p.TemplateID == nil {
		t, ok := a.loadTemplateRow(c)
		if !ok {
			return
		}
		tid = t.ID
	} else {
		tid = *p.TemplateID
	}
	var r imagegen.Resolved
	if in.Body != nil {
		r, err = imagegen.ResolveBody(ctx, a.Q, ws, tid, 0, *in.Body)
	} else {
		r, err = imagegen.LoadTemplate(ctx, a.Q, ws, tid)
	}
	if err != nil {
		internal(c, err)
		return
	}
	text, err := r.Body.ProductPrompt(prompt.Product{Name: p.Name, Subject: p.Subject, Locks: p.Locks, Accessories: p.Accessories}, in.Scene)
	if err != nil {
		fail(c, http.StatusBadRequest, "unknown_scene", err.Error())
		return
	}
	c.JSON(http.StatusOK, gin.H{"prompt": text, "brand": r.Body.Brand})
}

// StyleOptions is the catalogue the style editor and the AI analyzer pick from.
func (a *API) StyleOptions(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"groups": prompt.StyleGroups, "options": prompt.StyleOptions, "fonts": prompt.BuiltinFonts})
}

// SetTemplateCover uses one of the template's preview images as its card picture.
func (a *API) SetTemplateCover(c *gin.Context) {
	t, ok := a.loadTemplateRow(c)
	if !ok {
		return
	}
	var in struct {
		GenerationID string `json:"generationId"`
	}
	_ = c.ShouldBindJSON(&in)
	id, err := uuid.Parse(in.GenerationID)
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_input", "Chọn một ảnh minh hoạ")
		return
	}
	g, err := a.Q.GetGeneration(c.Request.Context(), repository.GetGenerationParams{ID: id, WorkspaceID: t.WorkspaceID})
	if err != nil && !notFound(err) {
		internal(c, err)
		return
	}
	if err != nil || g.PreviewTemplateID == nil || *g.PreviewTemplateID != t.ID || g.Status != "done" {
		fail(c, http.StatusBadRequest, "invalid_input", "Chỉ dùng được ảnh minh hoạ đã tạo xong của template này")
		return
	}
	key := cmpOr(g.RenderKey, g.OutputKey)
	if err := a.Q.SetTemplateCover(c.Request.Context(), repository.SetTemplateCoverParams{ID: t.ID, WorkspaceID: t.WorkspaceID, CoverKey: key}); err != nil {
		internal(c, err)
		return
	}
	t.CoverKey = key
	c.JSON(http.StatusOK, a.templateMeta(t))
}

func cmpOr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

// templateOf resolves the template a product or banner uses (own or the default of kind); it answers errors itself.
func (a *API) templateOf(c *gin.Context, kind string, own *uuid.UUID) (imagegen.Resolved, bool) {
	ctx, ws := c.Request.Context(), current(c).WorkspaceID
	id, err := imagegen.TemplateIDOf(ctx, a.Q, ws, kind, own)
	if err != nil {
		internal(c, err)
		return imagegen.Resolved{}, false
	}
	r, err := imagegen.LoadTemplate(ctx, a.Q, ws, id)
	if err != nil {
		internal(c, err)
		return r, false
	}
	return r, true
}

// parseTemplateID checks a product's or banner's chosen template of kind: "" or null = the default. Answers 400 itself.
func (a *API) parseTemplateID(c *gin.Context, kind string, raw *string) (*uuid.UUID, bool) {
	if raw == nil || *raw == "" {
		return nil, true
	}
	id, err := uuid.Parse(*raw)
	if err == nil {
		var t repository.Template
		t, err = a.Q.GetTemplate(c.Request.Context(), repository.GetTemplateParams{ID: id, WorkspaceID: current(c).WorkspaceID})
		if err == nil && !t.Archived && t.Kind == kind {
			return &id, true
		}
		if err != nil && !notFound(err) {
			internal(c, err)
			return nil, false
		}
	}
	fail(c, http.StatusBadRequest, "unknown_template", "Template không tồn tại, đã lưu trữ hoặc không đúng loại")
	return nil, false
}
