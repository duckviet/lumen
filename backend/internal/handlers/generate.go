package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"lumen/backend/internal/imagegen"
	"lumen/backend/internal/prompt"
	repository "lumen/backend/internal/repository/generated"
)

const productOutputEdge = imagegen.ProductOutputEdge

type GenerateResult struct {
	Queued        int     `json:"queued"`
	Cached        int     `json:"cached"`
	EstimateUSD   float64 `json:"estimateUsd"`
	MonthSpentUSD float64 `json:"monthSpentUsd"`
	BudgetUSD     float64 `json:"budgetUsd"`
	Model         string  `json:"model"`
}

type plannedImage struct {
	params repository.QueueGenerationParams
	isNew  bool
}

// slot is one scene (product) or layout (banner) to generate, with its prompt and input photos.
type slot struct {
	name         string
	prompt       string
	keys, hashes []string // source photos in R2
	outW, outH   int      // delivered size; the model size derives from it
}

// owner is what images are generated for: exactly one of productID / bannerID / previewOf.
type owner struct {
	productID, bannerID, previewOf *uuid.UUID
	tpl                            imagegen.Resolved
	slots                          []slot
	defaultVariants                int
	inputs                         []byte // the owner's form as JSON, stored on each queued image
}

type generateInput struct {
	Quality  string   `json:"quality"`
	Variants int      `json:"variants"`
	Scenes   []string `json:"scenes"` // products and template previews
	// Template previews only: the product to show and the (unsaved) template body.
	ProductID string           `json:"productId"`
	Body      *prompt.Template `json:"body"`
}

// planGeneration counts new vs cached images, checks the budget and queues the new ones.
// resolve builds the owner's slots and writes its own error response.
func (a *API) planGeneration(c *gin.Context, dryRun bool, resolve func(*gin.Context, generateInput) (owner, bool)) {
	var in generateInput
	if err := c.ShouldBindJSON(&in); err != nil || (in.Quality != "draft" && in.Quality != "final") {
		fail(c, http.StatusBadRequest, "invalid_input", "Chọn chất lượng nháp hoặc final")
		return
	}
	if in.Variants < 0 || in.Variants > 10 {
		fail(c, http.StatusBadRequest, "invalid_input", "Số biến thể từ 1 đến 10")
		return
	}
	ctx, acc := c.Request.Context(), current(c)
	settings, ok := a.loadSettings(c)
	if !ok {
		return
	}
	provider := a.Providers[settings.Provider]
	if provider == nil {
		fail(c, http.StatusBadRequest, "provider_unavailable", "Provider "+settings.Provider+" chưa có API key trên server")
		return
	}
	o, ok := resolve(c, in)
	if !ok {
		return
	}
	if in.Variants == 0 {
		in.Variants = o.defaultVariants
	}
	q := imagegen.Quality(in.Quality)
	var plan []plannedImage
	var keys []string
	for _, s := range o.slots {
		w, h := imagegen.GenSize(s.outW, s.outH, q)
		for v := 1; v <= in.Variants; v++ {
			keyed := s.prompt
			if o.previewOf != nil {
				// shortcut: a preview never reuses a product image with the same prompt (it may cost again); fine while previews are drafts.
				keyed += "\x00preview:" + o.previewOf.String()
			}
			key := imagegen.CacheKey(settings.Provider, settings.Model, keyed, s.hashes, q, w, h, v)
			keys = append(keys, key)
			plan = append(plan, plannedImage{params: repository.QueueGenerationParams{
				WorkspaceID: acc.WorkspaceID, ProductID: o.productID, BannerID: o.bannerID, Scene: s.name, Variant: int32(v), Quality: in.Quality, //nolint:gosec // ≤ 10
				Provider: settings.Provider, Model: settings.Model, Width: int32(w), Height: int32(h), //nolint:gosec // ≤ 2560
				Prompt: s.prompt, TemplateVersion: o.tpl.Version, InputKeys: s.keys, InputHashes: s.hashes,
				CacheKey: key, EstimateUsd: provider.Estimate(settings.Model, q, w, h, len(s.keys)), Inputs: o.inputs,
				TemplateID: o.tpl.ID, PreviewTemplateID: o.previewOf,
			}})
		}
	}
	if o.previewOf != nil && len(plan) > maxPreviewImages {
		fail(c, http.StatusBadRequest, "too_many", fmt.Sprintf("Mỗi lần tối đa %d ảnh minh hoạ (đang chọn %d): bớt scene hoặc biến thể", maxPreviewImages, len(plan)))
		return
	}
	existing, err := a.Q.FindGenerationsByKeys(ctx, repository.FindGenerationsByKeysParams{WorkspaceID: acc.WorkspaceID, Keys: keys})
	if err != nil {
		internal(c, err)
		return
	}
	status := map[string]string{}
	for _, e := range existing {
		status[e.CacheKey] = e.Status
	}
	res := GenerateResult{BudgetUSD: settings.BudgetUSD, Model: settings.Model}
	for i := range plan {
		st, seen := status[plan[i].params.CacheKey]
		plan[i].isNew = !seen || st == "failed" // failed images are retried
		if plan[i].isNew {
			res.Queued++
			res.EstimateUSD += plan[i].params.EstimateUsd
		} else {
			res.Cached++
		}
	}
	if res.MonthSpentUSD, err = a.Q.MonthSpend(ctx, acc.WorkspaceID); err != nil {
		internal(c, err)
		return
	}
	if dryRun || res.Queued == 0 {
		c.JSON(http.StatusOK, res)
		return
	}
	if res.MonthSpentUSD+res.EstimateUSD > settings.BudgetUSD {
		fail(c, http.StatusConflict, "budget_exceeded", fmt.Sprintf(
			"Vượt trần ngân sách: tháng này đã dùng $%.2f (gồm ảnh đang chờ) + ước tính $%.2f > $%.2f. Giảm số ảnh hoặc admin tăng trần trong Cài đặt.",
			res.MonthSpentUSD, res.EstimateUSD, settings.BudgetUSD))
		return
	}
	job, err := a.Q.CreateJob(ctx, repository.CreateJobParams{WorkspaceID: acc.WorkspaceID, CreatedBy: &acc.ID, ProductID: o.productID, BannerID: o.bannerID, Quality: in.Quality, EstimateUsd: res.EstimateUSD})
	if err != nil {
		internal(c, err)
		return
	}
	for _, img := range plan {
		if !img.isNew {
			continue
		}
		img.params.JobID = job.ID
		if _, err := a.Q.QueueGeneration(ctx, img.params); err != nil {
			internal(c, err)
			return
		}
	}
	if a.Wake != nil {
		a.Wake()
	}
	c.JSON(http.StatusAccepted, res)
}

// sourceFor returns the photo for scene, falling back to the product's "source" photo.
func (a *API) sourceFor(c *gin.Context, productID uuid.UUID, scene string) (repository.GetSourceForGenerationRow, error) {
	src, err := a.Q.GetSourceForGeneration(c.Request.Context(), repository.GetSourceForGenerationParams{ProductID: productID, Scene: scene})
	if notFound(err) && scene != FallbackScene {
		return a.Q.GetSourceForGeneration(c.Request.Context(), repository.GetSourceForGenerationParams{ProductID: productID, Scene: FallbackScene})
	}
	return src, err
}

func (a *API) resolveProduct(c *gin.Context, in generateInput) (owner, bool) {
	p, ok := a.loadProduct(c)
	if !ok {
		return owner{}, false
	}
	tpl, ok := a.templateOf(c, imagegen.KindProduct, p.TemplateID)
	if !ok {
		return owner{}, false
	}
	scenes := in.Scenes
	if len(scenes) == 0 {
		scenes = p.Scenes
	}
	if len(scenes) == 0 {
		fail(c, http.StatusBadRequest, "no_scene", "Sản phẩm chưa chọn scene nào")
		return owner{}, false
	}
	// Without locks the model is free to change count and colour: the exact mistake fidelity exists to stop.
	if len(p.Locks) == 0 {
		fail(c, http.StatusBadRequest, "no_locks", "Sản phẩm chưa có lock nào: thêm số con, màu, cách buộc trước khi tạo ảnh")
		return owner{}, false
	}
	inputs, err := json.Marshal(productInput{Name: p.Name, Subject: p.Subject, Type: p.Type, Locks: p.Locks, Accessories: p.Accessories, Scenes: p.Scenes, TemplateID: idString(p.TemplateID)})
	if err != nil {
		internal(c, err)
		return owner{}, false
	}
	o := owner{productID: &p.ID, tpl: tpl, defaultVariants: 2, inputs: inputs}
	for _, scene := range scenes {
		if !slices.Contains(p.Scenes, scene) {
			fail(c, http.StatusBadRequest, "unknown_scene", fmt.Sprintf("Sản phẩm không có scene %q", scene))
			return o, false
		}
	}
	o.slots, ok = a.productSlots(c, p, scenes, tpl.Body)
	return o, ok
}

// productSlots builds one slot per scene from the product's photo for it (or its shared photo). Answers errors itself.
func (a *API) productSlots(c *gin.Context, p repository.Product, scenes []string, tpl prompt.Template) ([]slot, bool) {
	var slots []slot
	for _, scene := range scenes {
		src, err := a.sourceFor(c, p.ID, scene)
		if notFound(err) {
			fail(c, http.StatusBadRequest, "missing_source", fmt.Sprintf("Scene %q chưa có ảnh gốc (và chưa có ảnh chung)", scene))
			return nil, false
		}
		if err != nil {
			internal(c, err)
			return nil, false
		}
		text, err := tpl.ProductPrompt(prompt.Product{Name: p.Name, Subject: p.Subject, Locks: p.Locks, Accessories: p.Accessories}, scene)
		if err != nil {
			fail(c, http.StatusBadRequest, "unknown_scene", err.Error())
			return nil, false
		}
		slots = append(slots, slot{name: scene, prompt: text, keys: []string{src.Key}, hashes: []string{src.Sha256}, outW: productOutputEdge, outH: productOutputEdge})
	}
	return slots, true
}

func (a *API) EstimateGeneration(c *gin.Context) { a.planGeneration(c, true, a.resolveProduct) }
func (a *API) Generate(c *gin.Context)           { a.planGeneration(c, false, a.resolveProduct) }

type Generation struct {
	ID              string  `json:"id"`
	Scene           string  `json:"scene"`
	Variant         int32   `json:"variant"`
	Quality         string  `json:"quality"`
	Status          string  `json:"status"`
	Error           string  `json:"error"`
	URL             string  `json:"url"`
	Model           string  `json:"model"`
	Width           int32   `json:"width"`
	Height          int32   `json:"height"`
	Prompt          string  `json:"prompt"`
	TemplateID      string  `json:"templateId"`
	TemplateVersion int32   `json:"templateVersion"`
	CostUSD         float64 `json:"costUsd"`
	CreatedAt       string  `json:"createdAt"`
	RenderURL       string  `json:"renderUrl"`
	RenderError     string  `json:"renderError"`
	RenderStale     bool    `json:"renderStale"` // made with a finish that differs from the current template
	// The product or banner form when the image was queued; absent for images made before it was recorded.
	Inputs json.RawMessage `json:"inputs,omitempty"`
}

// listGenerations answers the images of one owner; renderStale compares each render with the
// target its template's current version, layout, brand kit and banner text would produce.
func (a *API) listGenerations(c *gin.Context, rows []repository.Generation) {
	ctx := c.Request.Context()
	tpls := imagegen.Templates{Q: a.Q}
	labels := map[string]string{} // per template and scene/layout: same owner, same target
	out := make([]Generation, len(rows))
	for i, g := range rows {
		k := g.TemplateID.String() + "/" + g.Scene
		label, ok := labels[k]
		if !ok || g.PreviewTemplateID != nil {
			if tpl, err := tpls.For(ctx, g); err == nil {
				if t, err := imagegen.TargetFor(ctx, a.Q, tpl, g); err == nil {
					label = t.Label
				}
			}
			labels[k] = label // empty when the layout is gone: everything shows stale
		}
		url, renderURL := "", ""
		if g.OutputKey != "" {
			url = a.publicURL(g.OutputKey)
		}
		if g.RenderKey != "" {
			renderURL = a.publicURL(g.RenderKey)
		}
		out[i] = Generation{
			ID: g.ID.String(), Scene: g.Scene, Variant: g.Variant, Quality: g.Quality, Status: g.Status, Error: g.Error,
			URL: url, Model: g.Model, Width: g.Width, Height: g.Height, Prompt: g.Prompt, TemplateID: g.TemplateID.String(), TemplateVersion: g.TemplateVersion,
			CostUSD: g.CostUsd, CreatedAt: iso(g.CreatedAt),
			RenderURL: renderURL, RenderError: g.RenderError, RenderStale: g.Status == "done" && g.RenderFinish != label,
		}
		if len(g.Inputs) > 2 { // not '{}'
			out[i].Inputs = g.Inputs
		}
	}
	c.JSON(http.StatusOK, out)
}

func (a *API) ListGenerations(c *gin.Context) {
	p, ok := a.loadProduct(c)
	if !ok {
		return
	}
	rows, err := a.Q.ListProductGenerations(c.Request.Context(), repository.ListProductGenerationsParams{ProductID: &p.ID, WorkspaceID: p.WorkspaceID})
	if err != nil {
		internal(c, err)
		return
	}
	a.listGenerations(c, rows)
}

// renderAll re-renders done images whose render is missing or stale. No provider call: free.
func (a *API) renderAll(c *gin.Context, rows []repository.Generation) {
	if a.Render == nil || a.Storage == nil {
		fail(c, http.StatusServiceUnavailable, "render_unavailable", "Chưa cấu hình R2 hoặc renderer")
		return
	}
	ctx := c.Request.Context()
	tpls := imagegen.Templates{Q: a.Q}
	rendered, failed := 0, 0
	for _, g := range rows {
		if tpl, err := tpls.For(ctx, g); err == nil {
			if t, err := imagegen.TargetFor(ctx, a.Q, tpl, g); err == nil && g.RenderKey != "" && g.RenderFinish == t.Label {
				continue
			}
		}
		if err := a.Render(ctx, g, nil); err != nil {
			failed++
			continue
		}
		rendered++
	}
	c.JSON(http.StatusOK, gin.H{"rendered": rendered, "failed": failed})
}

func (a *API) RenderProduct(c *gin.Context) {
	p, ok := a.loadProduct(c)
	if !ok {
		return
	}
	rows, err := a.Q.ListDoneGenerationsOfProduct(c.Request.Context(), repository.ListDoneGenerationsOfProductParams{ProductID: &p.ID, WorkspaceID: p.WorkspaceID})
	if err != nil {
		internal(c, err)
		return
	}
	a.renderAll(c, rows)
}
