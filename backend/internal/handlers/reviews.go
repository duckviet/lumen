package handlers

import (
	"fmt"
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"lumen/backend/internal/imagegen"
	"lumen/backend/internal/overlay"
	"lumen/backend/internal/prompt"
	repository "lumen/backend/internal/repository/generated"
)

type ReviewItem struct {
	GenerationID string      `json:"generationId"`
	OwnerID      string      `json:"ownerId"` // product or banner id
	Kind         string      `json:"kind"`    // product | banner | cover (banner without text)
	Title        string      `json:"title"`
	Slug         string      `json:"slug"`
	Checklist    []string    `json:"checklist"`
	Width        int         `json:"width"`
	Height       int         `json:"height"`
	AlsoShownAt  [][2]int    `json:"alsoShownAt"`
	SafeZone     *prompt.Box `json:"safeZone"` // area that survives the site's crops; nil when never cropped
	Scene        string      `json:"scene"`
	Variant      int32       `json:"variant"`
	RenderURL    string      `json:"renderUrl"`
	RawURL       string      `json:"rawUrl"`
	SourceURL    string      `json:"sourceUrl"`
	SourceFull   string      `json:"sourceFullUrl"`
	Prompt       string      `json:"prompt"`
	Model        string      `json:"model"`
	CostUSD      float64     `json:"costUsd"`
	CreatedAt    string      `json:"createdAt"`
	Status       string      `json:"status"` // pending | approved | rejected (pending also when the render changed since review)
	Checks       []string    `json:"checks"`
	Reviewer     string      `json:"reviewer"`
	ReviewedAt   string      `json:"reviewedAt"`
	ExportURL    string      `json:"exportUrl"`
}

func exportName(sku, scene string, variant int32) string {
	return fmt.Sprintf("%s_%s_v%d.webp", sku, scene, variant)
}

// reviewKind and its checklist: products and banners are judged on different things.
func reviewKind(tpl prompt.Template, isProduct bool, layout string) (string, []string, prompt.Layout) {
	if isProduct {
		return "product", tpl.Checklists.Product, prompt.Layout{Width: imagegen.ProductOutputEdge, Height: imagegen.ProductOutputEdge}
	}
	l, _ := tpl.Layout(layout)
	if l.Overlay {
		return "banner", tpl.Checklists.Banner, l
	}
	return "cover", tpl.Checklists.Cover, l
}

func (a *API) ListReviewItems(c *gin.Context) {
	ctx, ws := c.Request.Context(), current(c).WorkspaceID
	rows, err := a.Q.ListReviewItems(ctx, ws)
	if err != nil {
		internal(c, err)
		return
	}
	tpls := imagegen.Templates{Q: a.Q}
	filter := c.Query("status")
	out := []ReviewItem{}
	for _, r := range rows {
		if r.RenderKey == "" {
			continue // nothing to review until the deliverable exists
		}
		tpl, err := tpls.Get(ctx, ws, r.TemplateID)
		if err != nil {
			internal(c, err)
			return
		}
		kind, checklist, l := reviewKind(tpl.Body, r.ProductID != nil, r.Scene)
		owner := r.ProductID
		if owner == nil {
			owner = r.BannerID
		}
		it := ReviewItem{
			GenerationID: r.ID.String(), OwnerID: owner.String(), Kind: kind, Title: r.Title, Slug: r.Slug,
			Checklist: checklist, Width: l.Width, Height: l.Height, AlsoShownAt: l.AlsoShownAt,
			Scene: r.Scene, Variant: r.Variant, RenderURL: a.publicURL(r.RenderKey), RawURL: a.publicURL(r.OutputKey),
			Prompt: r.Prompt, Model: r.Model, CostUSD: r.CostUsd, CreatedAt: iso(r.CreatedAt), Status: "pending", Checks: []string{},
		}
		if it.AlsoShownAt == nil {
			it.AlsoShownAt = [][2]int{}
		}
		if len(l.AlsoShownAt) > 0 {
			z := overlay.SafeZone(l.Width, l.Height, l.AlsoShownAt)
			it.SafeZone = &z
		}
		if r.SourceThumbKey != "" {
			it.SourceURL, it.SourceFull = a.publicURL(r.SourceThumbKey), a.publicURL(r.SourceKey)
		}
		if r.ReviewStatus != "" && r.ReviewSha256 == r.RenderSha256 {
			it.Status, it.Checks, it.Reviewer = r.ReviewStatus, r.ReviewChecks, r.Reviewer
			if r.ReviewedAt != nil {
				it.ReviewedAt = iso(*r.ReviewedAt)
			}
			if r.ReviewStatus == "approved" && r.ExportKey != "" {
				it.ExportURL = a.publicURL(r.ExportKey)
			}
		}
		if filter == "" || filter == "all" || filter == it.Status {
			out = append(out, it)
		}
	}
	c.JSON(http.StatusOK, out)
}

// loadReviewable answers 404/400 itself unless the generation is a rendered final of this workspace.
func (a *API) loadReviewable(c *gin.Context) (repository.GetGenerationForReviewRow, bool) {
	var g repository.GetGenerationForReviewRow
	id, err := uuid.Parse(c.Param("id"))
	if err == nil {
		g, err = a.Q.GetGenerationForReview(c.Request.Context(), repository.GetGenerationForReviewParams{ID: id, WorkspaceID: current(c).WorkspaceID})
	}
	if err != nil && !notFound(err) && id != uuid.Nil {
		internal(c, err)
		return g, false
	}
	if err != nil {
		fail(c, http.StatusNotFound, "not_found", "Không tìm thấy ảnh")
		return g, false
	}
	if g.Quality != "final" || g.Status != "done" || g.RenderKey == "" {
		fail(c, http.StatusBadRequest, "not_reviewable", "Chỉ duyệt được ảnh final đã tạo và render xong")
		return g, false
	}
	return g, true
}

func (a *API) ReviewGeneration(c *gin.Context) {
	g, ok := a.loadReviewable(c)
	if !ok {
		return
	}
	var in struct {
		Status string   `json:"status"`
		Checks []string `json:"checks"`
	}
	if err := c.ShouldBindJSON(&in); err != nil || (in.Status != "approved" && in.Status != "rejected") {
		fail(c, http.StatusBadRequest, "invalid_input", "Trạng thái phải là approved hoặc rejected")
		return
	}
	if in.Checks == nil {
		in.Checks = []string{} // column is NOT NULL; a rejection may come without ticks
	}
	ctx, acc := c.Request.Context(), current(c)
	if a.Storage == nil {
		fail(c, http.StatusServiceUnavailable, "storage_unavailable", "Chưa cấu hình R2")
		return
	}
	ws, err := a.Q.GetWorkspace(ctx, acc.WorkspaceID)
	if err != nil {
		internal(c, err)
		return
	}
	exportKey := ""
	if in.Status == "approved" {
		// QA is mandatory: every item of the checklist for this kind of image must be ticked.
		tpl, err := imagegen.LoadTemplate(ctx, a.Q, acc.WorkspaceID, g.TemplateID)
		if err != nil {
			internal(c, err)
			return
		}
		_, checklist, _ := reviewKind(tpl.Body, g.ProductID != nil, g.Scene)
		for _, item := range checklist {
			if !slices.Contains(in.Checks, item) {
				fail(c, http.StatusBadRequest, "checklist_incomplete", "Chưa tick: "+item)
				return
			}
		}
		exportKey = "exports/" + ws.Slug + "/" + exportName(g.Slug, g.Scene, g.Variant)
		other, err := a.Q.FindApprovedExport(ctx, repository.FindApprovedExportParams{WorkspaceID: acc.WorkspaceID, ExportKey: exportKey, GenerationID: g.ID})
		if err == nil {
			fail(c, http.StatusConflict, "export_taken", fmt.Sprintf("Đã có ảnh khác được duyệt với tên %s (ảnh %s). Bỏ duyệt ảnh đó trước.", exportName(g.Slug, g.Scene, g.Variant), other))
			return
		}
		if !notFound(err) {
			internal(c, err)
			return
		}
		webp, err := a.Storage.Get(ctx, g.RenderKey)
		if err == nil {
			err = a.Storage.PutMutable(ctx, exportKey, webp, "image/webp")
		}
		if err != nil {
			internal(c, err)
			return
		}
	} else if prev, err := a.Q.GetReview(ctx, g.ID); err == nil && prev.ExportKey != "" {
		a.removeExport(c, prev)
	}
	if _, err := a.Q.UpsertReview(ctx, repository.UpsertReviewParams{
		GenerationID: g.ID, WorkspaceID: acc.WorkspaceID, Status: in.Status, Checks: in.Checks,
		RenderSha256: g.RenderSha256, ExportKey: exportKey, ReviewerID: &acc.ID,
	}); err != nil {
		internal(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (a *API) DeleteReview(c *gin.Context) {
	g, ok := a.loadReviewable(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	if prev, err := a.Q.GetReview(ctx, g.ID); err == nil && prev.ExportKey != "" {
		a.removeExport(c, prev)
	}
	if err := a.Q.DeleteReview(ctx, g.ID); err != nil {
		internal(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// removeExport deletes the exported file unless another valid approval now owns that name.
func (a *API) removeExport(c *gin.Context, prev repository.Review) {
	if a.Storage == nil {
		return
	}
	ctx := c.Request.Context()
	if _, err := a.Q.FindApprovedExport(ctx, repository.FindApprovedExportParams{WorkspaceID: prev.WorkspaceID, ExportKey: prev.ExportKey, GenerationID: prev.GenerationID}); err == nil {
		return
	}
	if err := a.Storage.Delete(ctx, prev.ExportKey); err != nil {
		_ = c.Error(err) // logged; a stale export file is harmless
	}
}
