package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"io"
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"lumen/backend/internal/imagegen"
	"lumen/backend/internal/media"
	"lumen/backend/internal/overlay"
	"lumen/backend/internal/prompt"
	repository "lumen/backend/internal/repository/generated"
	"lumen/backend/internal/suggest"
)

// maxPreviewImages caps one preview request: trying combinations multiplies quickly.
const maxPreviewImages = 12

// previewInputs is stored on each preview image: clicking it in the history restores this body.
type previewInputs struct {
	Body        prompt.Template `json:"body"`
	ProductID   string          `json:"productId"`
	ProductName string          `json:"productName"`
	Scenes      []string        `json:"scenes"`
}

// resolvePreview shows a real product (its photos and locks) in an unsaved template body. Drafts only:
// previews are illustrations, never delivered.
func (a *API) resolvePreview(c *gin.Context, in generateInput) (owner, bool) {
	t, ok := a.loadTemplateRow(c)
	if !ok {
		return owner{}, false
	}
	if in.Quality != "draft" {
		fail(c, http.StatusBadRequest, "invalid_input", "Ảnh minh hoạ chỉ tạo ở chất lượng Nháp")
		return owner{}, false
	}
	ctx, ws := c.Request.Context(), t.WorkspaceID
	body, version, err := a.rawBody(ctx, t.ID)
	if err != nil {
		internal(c, err)
		return owner{}, false
	}
	if in.Body != nil {
		body = *in.Body
	}
	if err := body.Validate(); err != nil {
		fail(c, http.StatusBadRequest, "invalid_template", err.Error())
		return owner{}, false
	}
	pid, err := uuid.Parse(in.ProductID)
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_input", "Chọn sản phẩm để xem thử")
		return owner{}, false
	}
	p, err := a.Q.GetProduct(ctx, repository.GetProductParams{ID: pid, WorkspaceID: ws})
	if notFound(err) {
		fail(c, http.StatusBadRequest, "invalid_input", "Sản phẩm không tồn tại")
		return owner{}, false
	}
	if err != nil {
		internal(c, err)
		return owner{}, false
	}
	if len(p.Locks) == 0 {
		fail(c, http.StatusBadRequest, "no_locks", "Sản phẩm mẫu chưa có lock nào: chọn sản phẩm đã có số con, màu, cách buộc")
		return owner{}, false
	}
	scenes := in.Scenes
	if len(scenes) == 0 { // the product's scenes this template has, else its first scene
		for _, s := range p.Scenes {
			if _, ok := body.Scene(s); ok {
				scenes = append(scenes, s)
			}
		}
		if len(scenes) == 0 && len(body.Scenes) > 0 {
			scenes = []string{body.Scenes[0].Name}
		}
	}
	if len(scenes) == 0 {
		fail(c, http.StatusBadRequest, "no_scene", "Template chưa có scene nào")
		return owner{}, false
	}
	r, err := imagegen.ResolveBody(ctx, a.Q, ws, t.ID, version, body)
	if err != nil {
		internal(c, err)
		return owner{}, false
	}
	inputs, err := json.Marshal(previewInputs{Body: body, ProductID: p.ID.String(), ProductName: p.Name, Scenes: scenes})
	if err != nil {
		internal(c, err)
		return owner{}, false
	}
	o := owner{previewOf: &t.ID, tpl: r, defaultVariants: 1, inputs: inputs}
	o.slots, ok = a.productSlots(c, p, scenes, r.Body)
	return o, ok
}

func (a *API) EstimateTemplatePreview(c *gin.Context) { a.planGeneration(c, true, a.resolvePreview) }
func (a *API) GenerateTemplatePreview(c *gin.Context) { a.planGeneration(c, false, a.resolvePreview) }

func (a *API) ListTemplatePreviews(c *gin.Context) {
	t, ok := a.loadTemplateRow(c)
	if !ok {
		return
	}
	rows, err := a.Q.ListTemplatePreviews(c.Request.Context(), repository.ListTemplatePreviewsParams{PreviewTemplateID: &t.ID, WorkspaceID: t.WorkspaceID})
	if err != nil {
		internal(c, err)
		return
	}
	a.listGenerations(c, rows)
}

// OverlaySample draws banner copy over a plain background with a template's layout and a brand kit:
// no image model, so it is free. Used to place the text zone and to check a kit.
func (a *API) OverlaySample(c *gin.Context) {
	var in struct {
		TemplateID string           `json:"templateId"`
		Layout     *prompt.Layout   `json:"layout"`
		Text       *overlay.Text    `json:"text"`
		BrandKitID string           `json:"brandKitId"`
		Kit        *prompt.BrandKit `json:"kit"`
	}
	if err := c.ShouldBindJSON(&in); err != nil || in.Layout == nil {
		fail(c, http.StatusBadRequest, "invalid_input", "Thiếu layout")
		return
	}
	ctx, ws := c.Request.Context(), current(c).WorkspaceID
	l := *in.Layout
	check := l // a layout being edited may not have a name or prompt yet; only its size and zone matter here
	check.Name, check.Prompt = "sample", "sample"
	if (prompt.Template{Brand: "x", Layouts: []prompt.Layout{check}}).Validate() != nil || l.TextZone == nil {
		fail(c, http.StatusBadRequest, "invalid_input", "Layout cần kích thước hợp lệ và vùng chữ")
		return
	}
	kit := prompt.DefaultKit()
	switch {
	case in.Kit != nil:
		if err := in.Kit.Validate(); err != nil {
			fail(c, http.StatusBadRequest, "invalid_brand_kit", err.Error())
			return
		}
		kit = *in.Kit
	case in.BrandKitID != "" || in.TemplateID != "":
		var kitID *uuid.UUID
		if in.BrandKitID != "" {
			id, err := uuid.Parse(in.BrandKitID)
			if err != nil {
				fail(c, http.StatusBadRequest, "unknown_brand_kit", "Brand kit không tồn tại")
				return
			}
			kitID = &id
		} else {
			c.Params = append(c.Params, gin.Param{Key: "id", Value: in.TemplateID})
			t, ok := a.loadTemplateRow(c)
			if !ok {
				return
			}
			kitID = t.BrandKitID
		}
		if kitID != nil {
			if _, err := a.Q.GetBrandKit(ctx, repository.GetBrandKitParams{ID: *kitID, WorkspaceID: ws}); err != nil {
				fail(c, http.StatusBadRequest, "unknown_brand_kit", "Brand kit không tồn tại")
				return
			}
		}
		var err error
		if kit, _, err = imagegen.LoadKit(ctx, a.Q, kitID); err != nil {
			internal(c, err)
			return
		}
	}
	text := overlay.Text{Tagline: "Hải sản tươi mỗi ngày", Headline: "Cua Cà Mau", Subline: "Giao nhanh trong 2 giờ, nguyên con, đúng cân", CTA: "Đặt ngay", Note: "Áp dụng đến 31/12"}
	if in.Text != nil && (in.Text.Headline+in.Text.Tagline+in.Text.Subline+in.Text.CTA+in.Text.Note) != "" {
		text = *in.Text
	}
	var get func(context.Context, string) ([]byte, error)
	if a.Storage != nil {
		get = a.Storage.Get
	}
	brand, err := imagegen.BrandFor(ctx, get, kit)
	if err != nil {
		fail(c, http.StatusBadRequest, "invalid_brand_kit", "Không đọc được font hoặc logo: "+err.Error())
		return
	}
	// Half size is enough to judge placement and keeps this request fast.
	w, h := l.Width/2, l.Height/2
	bg := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(bg, bg.Bounds(), image.NewUniform(color.NRGBA{0x5b, 0x6b, 0x78, 0xff}), image.Point{}, draw.Src) // mid slate: hides neither scrim nor copy
	zone := overlay.Intersect(*l.TextZone, overlay.SafeZone(l.Width, l.Height, l.AlsoShownAt))
	out, err := overlay.Render(ctx, bg, w, h, zone, text, brand)
	if err != nil {
		internal(c, err)
		return
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, out); err != nil {
		internal(c, err)
		return
	}
	c.Data(http.StatusOK, "image/png", buf.Bytes())
}

// AnalyzeStyle drafts style settings from a reference image and/or a description. Nothing is saved.
func (a *API) AnalyzeStyle(c *gin.Context) {
	if a.Stylist == nil {
		fail(c, http.StatusServiceUnavailable, "suggest_unavailable", "Chưa cấu hình OPENAI_API_KEY trên server")
		return
	}
	req := suggest.StyleRequest{Description: c.PostForm("description")}
	if len([]rune(req.Description)) > 1000 {
		fail(c, http.StatusBadRequest, "invalid_input", "Mô tả tối đa 1000 ký tự")
		return
	}
	if fh, err := c.FormFile("image"); err == nil {
		if fh.Size > a.MaxUploadBytes {
			fail(c, http.StatusRequestEntityTooLarge, "too_large", "Ảnh quá lớn")
			return
		}
		f, err := fh.Open()
		if err != nil {
			internal(c, err)
			return
		}
		raw, err := io.ReadAll(io.LimitReader(f, a.MaxUploadBytes+1))
		_ = f.Close()
		if err != nil {
			internal(c, err)
			return
		}
		img, _, err := image.Decode(bytes.NewReader(raw))
		if err != nil {
			fail(c, http.StatusBadRequest, "invalid_image", "Không đọc được ảnh (JPG, PNG, WebP, GIF)")
			return
		}
		if req.JPEG, err = media.Thumbnail(img, 768); err != nil {
			internal(c, err)
			return
		}
	}
	if len(req.JPEG) == 0 && req.Description == "" {
		fail(c, http.StatusBadRequest, "invalid_input", "Tải ảnh mẫu hoặc viết mô tả")
		return
	}
	var keep []prompt.Option
	if raw := c.PostForm("custom"); raw != "" {
		_ = json.Unmarshal([]byte(raw), &keep)
		keep = slices.DeleteFunc(keep, func(o prompt.Option) bool { return o.AI }) // last round's AI choices are replaced
	}
	d, err := a.Stylist.Style(c.Request.Context(), req)
	if err != nil {
		_ = c.Error(err)
		fail(c, http.StatusBadGateway, "suggest_failed", "Không phân tích được: "+err.Error())
		return
	}
	style, name, summary := d.Clean(keep)
	c.JSON(http.StatusOK, gin.H{"style": style, "name": name, "summary": summary})
}
