package handlers

import (
	"context"
	"errors"
	"io"
	"net/http"
	"regexp"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	"lumen/backend/internal/imagegen"
	"lumen/backend/internal/media"
	repository "lumen/backend/internal/repository/generated"
)

var (
	skuPattern   = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,80}$`)
	scenePattern = regexp.MustCompile(`^[a-z0-9_-]{1,40}$`)
)

// FallbackScene holds the photo used for every scene without its own photo.
const FallbackScene = "source"

type Source struct {
	Scene    string `json:"scene"`
	URL      string `json:"url"`
	ThumbURL string `json:"thumbUrl"`
	MIME     string `json:"mime"`
	Width    int32  `json:"width"`
	Height   int32  `json:"height"`
	Bytes    int64  `json:"bytes"`
}

type Product struct {
	ID          string   `json:"id"`
	SKU         string   `json:"sku"`
	Name        string   `json:"name"`
	Subject     string   `json:"subject"`
	Type        string   `json:"type"`
	Locks       []string `json:"locks"`
	Accessories string   `json:"accessories"`
	Scenes      []string `json:"scenes"`
	TemplateID  *string  `json:"templateId"` // null = the workspace default template
	Sources     []Source `json:"sources"`
	UpdatedAt   string   `json:"updatedAt"`
}

func (a *API) toProduct(p repository.Product, sources []repository.ProductSource) Product {
	out := Product{
		ID: p.ID.String(), SKU: p.Sku, Name: p.Name, Subject: p.Subject, Type: p.Type,
		Locks: p.Locks, Accessories: p.Accessories, Scenes: p.Scenes, TemplateID: idString(p.TemplateID), Sources: []Source{},
		UpdatedAt: iso(p.UpdatedAt),
	}
	for _, s := range sources {
		if s.ProductID != p.ID {
			continue
		}
		out.Sources = append(out.Sources, Source{
			Scene: s.Scene, URL: a.publicURL(s.Key), ThumbURL: a.publicURL(s.ThumbKey),
			MIME: s.Mime, Width: s.Width, Height: s.Height, Bytes: s.Bytes,
		})
	}
	return out
}

func (a *API) publicURL(key string) string {
	if a.Storage == nil {
		return ""
	}
	return a.Storage.PublicURL(key)
}

type productInput struct {
	SKU         string   `json:"sku,omitempty"`
	Name        string   `json:"name"`
	Subject     string   `json:"subject"`
	Type        string   `json:"type"`
	Locks       []string `json:"locks"`
	Accessories string   `json:"accessories"`
	Scenes      []string `json:"scenes"`
	TemplateID  *string  `json:"templateId,omitempty"`
}

// clean trims fields, drops empty locks and duplicate scenes; returns a user-facing error message.
func (in *productInput) clean() string {
	in.SKU = strings.TrimSpace(in.SKU)
	in.Name = strings.TrimSpace(in.Name)
	in.Subject = strings.TrimSpace(in.Subject)
	in.Type = strings.TrimSpace(in.Type)
	in.Accessories = strings.TrimSpace(in.Accessories)
	locks := []string{}
	for _, l := range in.Locks {
		if l = strings.TrimSpace(l); l != "" {
			if len(l) > 500 {
				return "Mỗi lock tối đa 500 ký tự"
			}
			locks = append(locks, l)
		}
	}
	if len(locks) > 30 {
		return "Tối đa 30 lock"
	}
	in.Locks = locks
	seen := map[string]bool{}
	scenes := []string{}
	for _, s := range in.Scenes {
		s = strings.TrimSpace(s)
		if !scenePattern.MatchString(s) || s == FallbackScene {
			return "Tên scene chỉ gồm chữ thường, số, '-' hoặc '_' (không dùng 'source')"
		}
		if !seen[s] {
			seen[s] = true
			scenes = append(scenes, s)
		}
	}
	in.Scenes = scenes
	if in.Name == "" {
		return "Cần tên sản phẩm"
	}
	return ""
}

// productTemplate checks the chosen template and that it has every scene; it answers 400 itself.
func (a *API) productTemplate(c *gin.Context, in productInput) (*uuid.UUID, bool) {
	id, ok := a.parseTemplateID(c, imagegen.KindProduct, in.TemplateID)
	if !ok {
		return nil, false
	}
	tpl, ok := a.templateOf(c, imagegen.KindProduct, id)
	if !ok {
		return nil, false
	}
	for _, s := range in.Scenes {
		if _, ok := tpl.Body.Scene(s); !ok {
			fail(c, http.StatusBadRequest, "unknown_scene", "Scene \""+s+"\" chưa có trong template")
			return nil, false
		}
	}
	return id, true
}

func (a *API) ListProducts(c *gin.Context) {
	ctx, ws := c.Request.Context(), current(c).WorkspaceID
	products, err := a.Q.ListProducts(ctx, ws)
	if err != nil {
		internal(c, err)
		return
	}
	sources, err := a.Q.ListProductSources(ctx, ws)
	if err != nil {
		internal(c, err)
		return
	}
	out := make([]Product, len(products))
	for i, p := range products {
		out[i] = a.toProduct(p, sources)
	}
	c.JSON(http.StatusOK, out)
}

// loadProduct answers 404 itself when the id is unknown in this workspace.
func (a *API) loadProduct(c *gin.Context) (repository.Product, bool) {
	id, err := uuid.Parse(c.Param("id"))
	if err == nil {
		p, err := a.Q.GetProduct(c.Request.Context(), repository.GetProductParams{ID: id, WorkspaceID: current(c).WorkspaceID})
		if err == nil {
			return p, true
		}
		if !notFound(err) {
			internal(c, err)
			return p, false
		}
	}
	fail(c, http.StatusNotFound, "not_found", "Không tìm thấy sản phẩm")
	return repository.Product{}, false
}

func (a *API) respondProduct(c *gin.Context, status int, p repository.Product) {
	sources, err := a.Q.ListSourcesOfProduct(c.Request.Context(), p.ID)
	if err != nil {
		internal(c, err)
		return
	}
	c.JSON(status, a.toProduct(p, sources))
}

func (a *API) GetProduct(c *gin.Context) {
	if p, ok := a.loadProduct(c); ok {
		a.respondProduct(c, http.StatusOK, p)
	}
}

func (a *API) CreateProduct(c *gin.Context) {
	var in productInput
	if err := c.ShouldBindJSON(&in); err != nil {
		fail(c, http.StatusBadRequest, "invalid_input", "Dữ liệu không hợp lệ")
		return
	}
	if msg := in.clean(); msg != "" {
		fail(c, http.StatusBadRequest, "invalid_input", msg)
		return
	}
	tid, ok := a.productTemplate(c, in)
	if !ok {
		return
	}
	if !skuPattern.MatchString(in.SKU) {
		fail(c, http.StatusBadRequest, "invalid_input", "SKU chỉ gồm chữ thường không dấu, số và '-' (2-81 ký tự)")
		return
	}
	p, err := a.Q.CreateProduct(c.Request.Context(), repository.CreateProductParams{
		WorkspaceID: current(c).WorkspaceID, Sku: in.SKU, Name: in.Name, Subject: in.Subject, Type: in.Type,
		Locks: in.Locks, Accessories: in.Accessories, Scenes: in.Scenes, TemplateID: tid,
	})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		fail(c, http.StatusConflict, "sku_taken", "SKU này đã tồn tại")
		return
	}
	if err != nil {
		internal(c, err)
		return
	}
	a.respondProduct(c, http.StatusCreated, p)
}

// UpdateProduct replaces every editable field; the SKU is fixed after creation
// because it names R2 keys and exported files.
func (a *API) UpdateProduct(c *gin.Context) {
	p, ok := a.loadProduct(c)
	if !ok {
		return
	}
	var in productInput
	if err := c.ShouldBindJSON(&in); err != nil {
		fail(c, http.StatusBadRequest, "invalid_input", "Dữ liệu không hợp lệ")
		return
	}
	if msg := in.clean(); msg != "" {
		fail(c, http.StatusBadRequest, "invalid_input", msg)
		return
	}
	tid, ok := a.productTemplate(c, in)
	if !ok {
		return
	}
	p, err := a.Q.UpdateProduct(c.Request.Context(), repository.UpdateProductParams{
		ID: p.ID, WorkspaceID: p.WorkspaceID, Name: in.Name, Subject: in.Subject, Type: in.Type,
		Locks: in.Locks, Accessories: in.Accessories, Scenes: in.Scenes, TemplateID: tid,
	})
	if err != nil {
		internal(c, err)
		return
	}
	a.respondProduct(c, http.StatusOK, p)
}

func (a *API) DeleteProduct(c *gin.Context) {
	p, ok := a.loadProduct(c)
	if !ok {
		return
	}
	_, err := a.Q.DeleteProduct(c.Request.Context(), repository.DeleteProductParams{ID: p.ID, WorkspaceID: p.WorkspaceID})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		fail(c, http.StatusConflict, "has_generations", "Sản phẩm đã có ảnh gen nên không xoá được (giữ lịch sử để tái tạo)")
		return
	}
	if err != nil {
		internal(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func validSourceScene(s string) bool { return s == FallbackScene || scenePattern.MatchString(s) }

// UploadSource stores the photo for one scene (multipart field "file") in R2.
func (a *API) UploadSource(c *gin.Context) {
	if a.Storage == nil {
		fail(c, http.StatusServiceUnavailable, "storage_unavailable", "Chưa cấu hình R2")
		return
	}
	p, ok := a.loadProduct(c)
	if !ok {
		return
	}
	scene := c.Param("scene")
	if !validSourceScene(scene) {
		fail(c, http.StatusBadRequest, "invalid_input", "Scene không hợp lệ")
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, a.MaxUploadBytes+1<<20) // + multipart overhead
	file, _, err := c.Request.FormFile("file")
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_input", "Cần một file ảnh (field \"file\") không quá giới hạn dung lượng")
		return
	}
	defer file.Close()
	raw, err := io.ReadAll(io.LimitReader(file, a.MaxUploadBytes+1))
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_input", "Không đọc được file")
		return
	}
	err = SaveSource(c.Request.Context(), a.Q, a.Storage, p, scene, raw, a.MaxUploadBytes)
	if errors.Is(err, media.ErrTooLarge) || errors.Is(err, media.ErrUnsupported) || errors.Is(err, media.ErrInvalid) {
		fail(c, http.StatusBadRequest, "invalid_image", err.Error())
		return
	}
	if err != nil {
		internal(c, err)
		return
	}
	a.respondProduct(c, http.StatusOK, p)
}

// SaveSource validates a photo, stores it and its thumbnail in R2 and makes it the product's
// source for scene. Shared by the upload endpoint and cmd/import.
func SaveSource(ctx context.Context, q *repository.Queries, st *media.Storage, p repository.Product, scene string, raw []byte, maxBytes int64) error {
	src, err := media.PrepareSource(raw, maxBytes)
	if err != nil {
		return err
	}
	ws, err := q.GetWorkspace(ctx, p.WorkspaceID)
	if err != nil {
		return err
	}
	base := "sources/" + ws.Slug + "/" + p.Sku + "/" + scene + "-" + src.SHA256[:8]
	key, thumbKey := base+"."+src.Ext, base+".thumb.jpg"
	if err := st.Put(ctx, key, src.Bytes, src.MIME); err != nil {
		return err
	}
	if err := st.Put(ctx, thumbKey, src.Thumb, "image/jpeg"); err != nil {
		return err
	}
	_, err = q.UpsertProductSource(ctx, repository.UpsertProductSourceParams{
		ProductID: p.ID, Scene: scene, Key: key, ThumbKey: thumbKey, Mime: src.MIME,
		Width: int32(src.Width), Height: int32(src.Height), Bytes: int64(len(src.Bytes)), Sha256: src.SHA256, //nolint:gosec // bounded by media.maxEdge
	})
	return err
}

func (a *API) DeleteSource(c *gin.Context) {
	p, ok := a.loadProduct(c)
	if !ok {
		return
	}
	n, err := a.Q.DeleteProductSource(c.Request.Context(), repository.DeleteProductSourceParams{ProductID: p.ID, Scene: c.Param("scene")})
	if err != nil {
		internal(c, err)
		return
	}
	if n == 0 {
		fail(c, http.StatusNotFound, "not_found", "Scene này chưa có ảnh")
		return
	}
	a.respondProduct(c, http.StatusOK, p)
}
