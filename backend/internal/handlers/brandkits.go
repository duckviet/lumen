package handlers

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	"lumen/backend/internal/imagegen"
	"lumen/backend/internal/overlay"
	"lumen/backend/internal/prompt"
	repository "lumen/backend/internal/repository/generated"
)

type BrandKitSummary struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Version   int32  `json:"version"`
	Templates int32  `json:"templates"`
	CreatedAt string `json:"createdAt"`
}

// BrandKitVersion is a kit with one version of its body; Templates are the live templates using it.
type BrandKitVersion struct {
	ID        string            `json:"id"`
	Name      string            `json:"name"`
	Version   int32             `json:"version"` // 0 = never saved: the built-in kit
	Body      prompt.BrandKit   `json:"body"`
	Note      string            `json:"note"`
	CreatedAt string            `json:"createdAt,omitempty"`
	Templates []NamedRef        `json:"templates"`
	Assets    map[string]string `json:"assets"` // storage key -> public URL of the uploaded logos and fonts in Body
}

type NamedRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// DefaultBrandKit is the built-in kit, for templates without one of their own.
func (a *API) DefaultBrandKit(c *gin.Context) {
	c.JSON(http.StatusOK, BrandKitVersion{Name: "Mặc định (có sẵn)", Body: prompt.DefaultKit(), Templates: []NamedRef{}, Assets: map[string]string{}})
}

func (a *API) ListBrandKits(c *gin.Context) {
	rows, err := a.Q.ListBrandKits(c.Request.Context(), current(c).WorkspaceID)
	if err != nil {
		internal(c, err)
		return
	}
	out := make([]BrandKitSummary, len(rows))
	for i, r := range rows {
		out[i] = BrandKitSummary{ID: r.ID.String(), Name: r.Name, Version: r.Version, Templates: r.Templates, CreatedAt: iso(r.CreatedAt)}
	}
	c.JSON(http.StatusOK, out)
}

func (a *API) loadBrandKit(c *gin.Context) (repository.BrandKit, bool) {
	id, err := uuid.Parse(c.Param("id"))
	if err == nil {
		k, err := a.Q.GetBrandKit(c.Request.Context(), repository.GetBrandKitParams{ID: id, WorkspaceID: current(c).WorkspaceID})
		if err == nil {
			return k, true
		}
		if !notFound(err) {
			internal(c, err)
			return k, false
		}
	}
	fail(c, http.StatusNotFound, "not_found", "Không tìm thấy brand kit")
	return repository.BrandKit{}, false
}

func (a *API) respondKit(c *gin.Context, status int, k repository.BrandKit, version int32, body prompt.BrandKit, note string, at string) {
	refs, err := a.Q.TemplatesOfBrandKit(c.Request.Context(), &k.ID)
	if err != nil {
		internal(c, err)
		return
	}
	out := BrandKitVersion{ID: k.ID.String(), Name: k.Name, Version: version, Body: body, Note: note, CreatedAt: at, Templates: []NamedRef{}, Assets: map[string]string{}}
	for _, r := range refs {
		out.Templates = append(out.Templates, NamedRef{ID: r.ID.String(), Name: r.Name})
	}
	for _, key := range []string{body.Logo.Light, body.Logo.Dark, body.Fonts.Heading, body.Fonts.Body, body.Fonts.BodyBold, body.Fonts.Script} {
		if strings.HasPrefix(key, prompt.AssetPrefix) {
			out.Assets[key] = a.publicURL(key)
		}
	}
	c.JSON(status, out)
}

func (a *API) GetBrandKit(c *gin.Context) {
	k, ok := a.loadBrandKit(c)
	if !ok {
		return
	}
	row, err := a.Q.CurrentBrandKitVersion(c.Request.Context(), k.ID)
	if notFound(err) {
		a.respondKit(c, http.StatusOK, k, 0, prompt.DefaultKit(), "", "")
		return
	}
	if err != nil {
		internal(c, err)
		return
	}
	a.kitVersion(c, http.StatusOK, k, row)
}

func (a *API) kitVersion(c *gin.Context, status int, k repository.BrandKit, row repository.BrandKitVersion) {
	var body prompt.BrandKit
	if err := json.Unmarshal(row.Body, &body); err != nil {
		internal(c, err)
		return
	}
	a.respondKit(c, status, k, row.Version, body, row.Note, iso(row.CreatedAt))
}

// CreateBrandKit starts a kit from the built-in look or a copy of another kit's current version.
func (a *API) CreateBrandKit(c *gin.Context) {
	var in struct {
		Name   string `json:"name"`
		FromID string `json:"fromId"`
	}
	_ = c.ShouldBindJSON(&in)
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" || len([]rune(in.Name)) > 80 {
		fail(c, http.StatusBadRequest, "invalid_input", "Tên brand kit từ 1 đến 80 ký tự")
		return
	}
	ctx, acc := c.Request.Context(), current(c)
	body := prompt.DefaultKit()
	note := "Tạo từ brand có sẵn"
	if in.FromID != "" {
		c.Params = append(c.Params, gin.Param{Key: "id", Value: in.FromID})
		from, ok := a.loadBrandKit(c)
		if !ok {
			return
		}
		var err error
		if body, _, err = imagegen.LoadKit(ctx, a.Q, &from.ID); err != nil {
			internal(c, err)
			return
		}
		note = "Nhân bản từ " + from.Name
	}
	raw, _ := json.Marshal(body)
	k, err := a.Q.CreateBrandKit(ctx, repository.CreateBrandKitParams{WorkspaceID: acc.WorkspaceID, Name: in.Name})
	if err != nil {
		internal(c, err)
		return
	}
	row, err := a.Q.AppendBrandKitVersion(ctx, repository.AppendBrandKitVersionParams{BrandKitID: k.ID, Body: raw, Note: note, AuthorID: &acc.ID})
	if err != nil {
		internal(c, err)
		return
	}
	a.kitVersion(c, http.StatusCreated, k, row)
}

func (a *API) RenameBrandKit(c *gin.Context) {
	k, ok := a.loadBrandKit(c)
	if !ok {
		return
	}
	var in struct {
		Name string `json:"name"`
	}
	_ = c.ShouldBindJSON(&in)
	if in.Name = strings.TrimSpace(in.Name); in.Name == "" || len([]rune(in.Name)) > 80 {
		fail(c, http.StatusBadRequest, "invalid_input", "Tên brand kit từ 1 đến 80 ký tự")
		return
	}
	k, err := a.Q.RenameBrandKit(c.Request.Context(), repository.RenameBrandKitParams{ID: k.ID, WorkspaceID: k.WorkspaceID, Name: in.Name})
	if err != nil {
		internal(c, err)
		return
	}
	c.JSON(http.StatusOK, BrandKitSummary{ID: k.ID.String(), Name: k.Name, CreatedAt: iso(k.CreatedAt)})
}

// SaveBrandKit appends a version. Templates using the kit change their next prompts and banner renders.
func (a *API) SaveBrandKit(c *gin.Context) {
	k, ok := a.loadBrandKit(c)
	if !ok {
		return
	}
	var in struct {
		Body prompt.BrandKit `json:"body"`
		Note string          `json:"note"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		fail(c, http.StatusBadRequest, "invalid_input", "Brand kit không đúng định dạng")
		return
	}
	if err := in.Body.Validate(); err != nil {
		fail(c, http.StatusBadRequest, "invalid_brand_kit", err.Error())
		return
	}
	ws, err := a.Q.GetWorkspace(c.Request.Context(), k.WorkspaceID)
	if err != nil {
		internal(c, err)
		return
	}
	for _, key := range []string{in.Body.Logo.Light, in.Body.Logo.Dark, in.Body.Fonts.Heading, in.Body.Fonts.Body, in.Body.Fonts.BodyBold, in.Body.Fonts.Script} {
		if strings.HasPrefix(key, prompt.AssetPrefix) && !strings.HasPrefix(key, assetDir(ws.Slug)) {
			fail(c, http.StatusBadRequest, "invalid_brand_kit", "Font hoặc logo không thuộc workspace này")
			return
		}
	}
	raw, _ := json.Marshal(in.Body)
	acc := current(c)
	row, err := a.Q.AppendBrandKitVersion(c.Request.Context(), repository.AppendBrandKitVersionParams{BrandKitID: k.ID, Body: raw, Note: strings.TrimSpace(in.Note), AuthorID: &acc.ID})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		fail(c, http.StatusConflict, "concurrent_save", "Có người vừa lưu brand kit, tải lại rồi thử lại")
		return
	}
	if err != nil {
		internal(c, err)
		return
	}
	a.kitVersion(c, http.StatusOK, k, row)
}

func (a *API) ListBrandKitVersions(c *gin.Context) {
	k, ok := a.loadBrandKit(c)
	if !ok {
		return
	}
	rows, err := a.Q.ListBrandKitVersions(c.Request.Context(), k.ID)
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

func (a *API) GetBrandKitVersion(c *gin.Context) {
	k, ok := a.loadBrandKit(c)
	if !ok {
		return
	}
	v, err := strconv.Atoi(c.Param("version"))
	if err != nil || v < 1 {
		fail(c, http.StatusNotFound, "not_found", "Không có version này")
		return
	}
	row, err := a.Q.GetBrandKitVersion(c.Request.Context(), repository.GetBrandKitVersionParams{BrandKitID: k.ID, Version: int32(v)}) //nolint:gosec // small positive
	if notFound(err) {
		fail(c, http.StatusNotFound, "not_found", "Không có version này")
		return
	}
	if err != nil {
		internal(c, err)
		return
	}
	a.kitVersion(c, http.StatusOK, k, row)
}

func assetDir(wsSlug string) string { return prompt.AssetPrefix + wsSlug + "/" }

// UploadBrandAsset stores a logo (PNG) or a font (TTF/OTF that sets Vietnamese); a kit then refers to its key.
func (a *API) UploadBrandAsset(c *gin.Context) {
	if a.Storage == nil {
		fail(c, http.StatusServiceUnavailable, "storage_unavailable", "Chưa cấu hình R2")
		return
	}
	kind := c.PostForm("kind")
	if kind != "logo" && kind != "font" {
		fail(c, http.StatusBadRequest, "invalid_input", "kind là logo hoặc font")
		return
	}
	fh, err := c.FormFile("file")
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_input", "Chọn file")
		return
	}
	const maxAsset = 5 << 20
	if fh.Size > maxAsset {
		fail(c, http.StatusRequestEntityTooLarge, "too_large", "File tối đa 5 MB")
		return
	}
	f, err := fh.Open()
	if err != nil {
		internal(c, err)
		return
	}
	raw, err := io.ReadAll(io.LimitReader(f, maxAsset+1))
	_ = f.Close()
	if err != nil {
		internal(c, err)
		return
	}
	ext, mime := ".png", "image/png"
	if kind == "logo" {
		img, err := overlay.DecodeLogo(raw)
		if err != nil {
			fail(c, http.StatusBadRequest, "invalid_logo", err.Error())
			return
		}
		if b := img.Bounds(); b.Dx() > 4096 || b.Dy() > 4096 || b.Dx() < 16 || b.Dy() < 16 {
			fail(c, http.StatusBadRequest, "invalid_logo", "Logo từ 16 đến 4096 px mỗi chiều")
			return
		}
	} else {
		if _, err := overlay.ParseFont(raw); err != nil {
			fail(c, http.StatusBadRequest, "invalid_font", err.Error())
			return
		}
		ext, mime = ".ttf", "font/ttf"
	}
	ws, err := a.Q.GetWorkspace(c.Request.Context(), current(c).WorkspaceID)
	if err != nil {
		internal(c, err)
		return
	}
	sum := sha256.Sum256(raw)
	key := assetDir(ws.Slug) + kind + "s/" + hex.EncodeToString(sum[:8]) + ext // content-addressed: never overwritten
	if err := a.Storage.Put(c.Request.Context(), key, raw, mime); err != nil {
		internal(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"key": key, "url": a.publicURL(key), "name": fh.Filename})
}
