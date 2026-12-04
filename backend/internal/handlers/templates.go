package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"

	"lumen/backend/internal/prompt"
	repository "lumen/backend/internal/repository/generated"
)

type TemplateVersion struct {
	Version   int32           `json:"version"` // 0 = built-in default, never saved
	Body      prompt.Template `json:"body"`
	Note      string          `json:"note"`
	CreatedAt string          `json:"createdAt,omitempty"`
}

type TemplateVersionSummary struct {
	Version   int32  `json:"version"`
	Note      string `json:"note"`
	Author    string `json:"author"`
	CreatedAt string `json:"createdAt"`
}

// currentTemplate returns the latest saved version, or the built-in default as version 0.
func (a *API) currentTemplate(ctx context.Context, ws uuid.UUID) (prompt.Template, int32, error) {
	row, err := a.Q.CurrentTemplate(ctx, ws)
	if notFound(err) {
		return prompt.Default(), 0, nil
	}
	if err != nil {
		return prompt.Template{}, 0, err
	}
	var t prompt.Template
	return t, row.Version, json.Unmarshal(row.Body, &t)
}

func (a *API) GetTemplate(c *gin.Context) {
	ctx, ws := c.Request.Context(), current(c).WorkspaceID
	row, err := a.Q.CurrentTemplate(ctx, ws)
	if notFound(err) {
		c.JSON(http.StatusOK, TemplateVersion{Body: prompt.Default(), Note: "Template mặc định"})
		return
	}
	if err != nil {
		internal(c, err)
		return
	}
	a.respondVersion(c, row)
}

func (a *API) respondVersion(c *gin.Context, row repository.TemplateVersion) {
	var t prompt.Template
	if err := json.Unmarshal(row.Body, &t); err != nil {
		internal(c, err)
		return
	}
	c.JSON(http.StatusOK, TemplateVersion{Version: row.Version, Body: t, Note: row.Note, CreatedAt: iso(row.CreatedAt)})
}

func (a *API) GetTemplateVersion(c *gin.Context) {
	v, err := strconv.Atoi(c.Param("version"))
	if err != nil || v < 1 {
		fail(c, http.StatusNotFound, "not_found", "Không có version này")
		return
	}
	row, err := a.Q.GetTemplateVersion(c.Request.Context(), repository.GetTemplateVersionParams{WorkspaceID: current(c).WorkspaceID, Version: int32(v)}) //nolint:gosec // small positive
	if notFound(err) {
		fail(c, http.StatusNotFound, "not_found", "Không có version này")
		return
	}
	if err != nil {
		internal(c, err)
		return
	}
	a.respondVersion(c, row)
}

func (a *API) ListTemplateVersions(c *gin.Context) {
	rows, err := a.Q.ListTemplateVersions(c.Request.Context(), current(c).WorkspaceID)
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
		WorkspaceID: acc.WorkspaceID, Body: body, Note: strings.TrimSpace(in.Note), AuthorID: &acc.ID,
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
	a.respondVersion(c, row)
}

// PreviewPrompt assembles the final prompt for a product and scene, from an unsaved body when given.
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
	tpl := prompt.Template{}
	if in.Body != nil {
		tpl = *in.Body
	} else {
		var err error
		if tpl, _, err = a.currentTemplate(ctx, ws); err != nil {
			internal(c, err)
			return
		}
	}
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
	text, err := tpl.ProductPrompt(prompt.Product{Name: p.Name, Subject: p.Subject, Locks: p.Locks, Accessories: p.Accessories}, in.Scene)
	if err != nil {
		fail(c, http.StatusBadRequest, "unknown_scene", err.Error())
		return
	}
	c.JSON(http.StatusOK, gin.H{"prompt": text})
}
