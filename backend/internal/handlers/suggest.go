package handlers

import (
	"bytes"
	"image"
	"net/http"

	"github.com/gin-gonic/gin"

	"lumen/backend/internal/imagegen"
	"lumen/backend/internal/media"
	"lumen/backend/internal/suggest"
)

// SuggestLocks asks a vision model to draft subject, locks and fitting scenes from the product's
// source photos. Nothing is saved: the editor reviews the draft and saves it through the form.
func (a *API) SuggestLocks(c *gin.Context) {
	if a.Suggester == nil || a.Storage == nil {
		fail(c, http.StatusServiceUnavailable, "suggest_unavailable", "Chưa cấu hình OPENAI_API_KEY hoặc R2 trên server")
		return
	}
	p, ok := a.loadProduct(c)
	if !ok {
		return
	}
	ctx := c.Request.Context()
	sources, err := a.Q.ListSourcesOfProduct(ctx, p.ID)
	if err != nil {
		internal(c, err)
		return
	}
	if len(sources) == 0 {
		fail(c, http.StatusBadRequest, "missing_source", "Upload ảnh gốc trước rồi mới gợi ý được")
		return
	}
	req := suggest.Request{ProductName: p.Name}
	for _, s := range sources[:min(4, len(sources))] {
		raw, err := a.Storage.Get(ctx, s.Key)
		if err != nil {
			internal(c, err)
			return
		}
		img, _, err := image.Decode(bytes.NewReader(raw))
		if err != nil {
			internal(c, err)
			return
		}
		small, err := media.Thumbnail(img, 1024) // enough detail for counting, far fewer tokens
		if err != nil {
			internal(c, err)
			return
		}
		req.Photos = append(req.Photos, suggest.Photo{Scene: s.Scene, JPEG: small})
	}
	tpl, ok := a.templateOf(c, imagegen.KindProduct, p.TemplateID)
	if !ok {
		return
	}
	for _, s := range tpl.Body.Scenes {
		req.Scenes = append(req.Scenes, suggest.Scene{Name: s.Name, Prompt: s.Prompt})
	}
	out, err := a.Suggester.Suggest(ctx, req)
	if err != nil {
		_ = c.Error(err)
		fail(c, http.StatusBadGateway, "suggest_failed", "Không lấy được gợi ý: "+err.Error())
		return
	}
	c.JSON(http.StatusOK, out.Clean(req.Scenes))
}
