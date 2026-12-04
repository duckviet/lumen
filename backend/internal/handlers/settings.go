package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"lumen/backend/internal/providers"
	repository "lumen/backend/internal/repository/generated"
)

type ProviderOption struct {
	providers.Provider
	Configured bool `json:"configured"`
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
		s.Providers = append(s.Providers, ProviderOption{Provider: p, Configured: p.Configured()})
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
