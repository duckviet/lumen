package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"lumen/backend/internal/imagegen"
	"lumen/backend/internal/providers"
	repository "lumen/backend/internal/repository/generated"
)

type ProviderOption struct {
	providers.Provider
	Models     []ModelOption `json:"models"` // shadows Provider.Models
	Configured bool          `json:"configured"`
}

// ModelOption carries the estimated cost of one product image (one source photo), so admins can
// compare models before choosing. Absent when the provider has no API key on this server.
type ModelOption struct {
	providers.Model
	DraftUSD float64 `json:"draftUsd,omitempty"`
	FinalUSD float64 `json:"finalUsd,omitempty"`
}

type Settings struct {
	Provider    string           `json:"provider"`
	Model       string           `json:"model"`
	BudgetUSD   float64          `json:"budgetUsd"`
	Concurrency int32            `json:"concurrency"`
	Providers   []ProviderOption `json:"providers"`
}

func (a *API) loadSettings(c *gin.Context) (Settings, bool) {
	s := Settings{Provider: providers.DefaultProvider, Model: providers.DefaultModel, BudgetUSD: providers.DefaultBudgetUSD, Concurrency: providers.DefaultConcurrency}
	row, err := a.Q.GetSettings(c.Request.Context(), current(c).WorkspaceID)
	if err != nil && !notFound(err) {
		internal(c, err)
		return s, false
	}
	if err == nil {
		s.Provider, s.Model, s.BudgetUSD, s.Concurrency = row.Provider, row.Model, row.BudgetUsd, row.Concurrency
	}
	for _, p := range providers.Catalog {
		opt := ProviderOption{Provider: p, Configured: p.Configured()}
		gen := a.Providers[p.Name]
		for _, m := range p.Models {
			mo := ModelOption{Model: m}
			if gen != nil {
				cost := func(q imagegen.Quality) float64 {
					w, h := imagegen.GenSize(productOutputEdge, productOutputEdge, q)
					return gen.Estimate(m.ID, q, w, h, 1)
				}
				mo.DraftUSD, mo.FinalUSD = cost(imagegen.Draft), cost(imagegen.Final)
			}
			opt.Models = append(opt.Models, mo)
		}
		s.Providers = append(s.Providers, opt)
	}
	return s, true
}

func (a *API) GetSettings(c *gin.Context) {
	if s, ok := a.loadSettings(c); ok {
		c.JSON(http.StatusOK, s)
	}
}

func (a *API) UpdateSettings(c *gin.Context) {
	var in struct {
		Provider    string  `json:"provider"`
		Model       string  `json:"model"`
		BudgetUSD   float64 `json:"budgetUsd"`
		Concurrency int32   `json:"concurrency"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		fail(c, http.StatusBadRequest, "invalid_input", "Dữ liệu không hợp lệ")
		return
	}
	if !providers.Valid(in.Provider, in.Model) {
		fail(c, http.StatusBadRequest, "invalid_model", "Provider chưa có API key trên server hoặc model không có trong danh sách")
		return
	}
	if in.BudgetUSD < 0 || in.BudgetUSD > 100000 || in.Concurrency < 1 || in.Concurrency > 10 {
		fail(c, http.StatusBadRequest, "invalid_input", "Ngân sách từ 0 đến 100000 USD, chạy song song từ 1 đến 10")
		return
	}
	acc := current(c)
	if _, err := a.Q.UpsertSettings(c.Request.Context(), repository.UpsertSettingsParams{
		WorkspaceID: acc.WorkspaceID, Provider: in.Provider, Model: in.Model, BudgetUsd: in.BudgetUSD, Concurrency: in.Concurrency, UpdatedBy: &acc.ID,
	}); err != nil {
		internal(c, err)
		return
	}
	a.GetSettings(c)
}

// Usage feeds the shell's board: spend against budget, images in progress, open workspace.
func (a *API) Usage(c *gin.Context) {
	s, ok := a.loadSettings(c)
	if !ok {
		return
	}
	ctx, ws := c.Request.Context(), current(c).WorkspaceID
	spent, err := a.Q.MonthSpend(ctx, ws)
	if err != nil {
		internal(c, err)
		return
	}
	active, err := a.Q.CountActiveGenerations(ctx, ws)
	if err != nil {
		internal(c, err)
		return
	}
	w, err := a.Q.GetWorkspace(ctx, ws)
	if err != nil {
		internal(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"monthSpentUsd": spent, "budgetUsd": s.BudgetUSD, "model": s.Model, "activeGenerations": active, "workspaceName": w.Name})
}
