// Package server wires HTTP routes and runs the API with graceful shutdown.
package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"

	"lumen/backend/internal/handlers"
)

type Deps struct {
	Pool *pgxpool.Pool
	API  *handlers.API
	Log  *slog.Logger
}

func Router(d Deps) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery(), logErrors(d.Log))
	// Requests arrive through the Next.js rewrite on the private network; trust its X-Forwarded-For.
	_ = r.SetTrustedProxies([]string{"127.0.0.0/8", "10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "::1/128", "fc00::/7"})
	r.GET("/health/live", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })
	r.GET("/health/ready", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()
		if err := d.Pool.Ping(ctx); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "database unavailable"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	a := d.API
	v1 := r.Group("/api/v1", handlers.RequireCSRFHeader)
	v1.POST("/auth/login", a.Login)
	v1.POST("/auth/logout", a.Logout)

	signedIn := v1.Group("", a.RequireAccount)
	signedIn.GET("/auth/me", a.Me)
	signedIn.POST("/auth/password", a.ChangePassword)
	signedIn.GET("/products", a.ListProducts)
	signedIn.POST("/products", a.CreateProduct)
	signedIn.GET("/products/:id", a.GetProduct)
	signedIn.PUT("/products/:id", a.UpdateProduct)
	signedIn.DELETE("/products/:id", a.DeleteProduct)
	signedIn.PUT("/products/:id/sources/:scene", a.UploadSource)
	signedIn.DELETE("/products/:id/sources/:scene", a.DeleteSource)
	signedIn.POST("/products/:id/suggest", a.SuggestLocks)
	signedIn.POST("/products/:id/generate/estimate", a.EstimateGeneration)
	signedIn.POST("/products/:id/generate", a.Generate)
	signedIn.GET("/products/:id/generations", a.ListGenerations)
	signedIn.POST("/products/:id/render", a.RenderProduct)
	signedIn.GET("/banners", a.ListBanners)
	signedIn.POST("/banners", a.CreateBanner)
	signedIn.GET("/banners/:id", a.GetBanner)
	signedIn.PUT("/banners/:id", a.UpdateBanner)
	signedIn.DELETE("/banners/:id", a.DeleteBanner)
	signedIn.POST("/banners/:id/generate/estimate", a.EstimateBannerGeneration)
	signedIn.POST("/banners/:id/generate", a.GenerateBanner)
	signedIn.GET("/banners/:id/generations", a.ListBannerGenerations)
	signedIn.POST("/banners/:id/render", a.RenderBanner)

	signedIn.GET("/template", a.GetTemplate)
	signedIn.GET("/template/versions", a.ListTemplateVersions)
	signedIn.GET("/template/versions/:version", a.GetTemplateVersion)
	signedIn.POST("/template/preview", a.PreviewPrompt)
	signedIn.GET("/templates", a.ListTemplates)
	signedIn.GET("/templates/style-options", a.StyleOptions)
	signedIn.POST("/templates/overlay-sample", a.OverlaySample)
	signedIn.GET("/templates/:id", a.GetTemplate)
	signedIn.GET("/templates/:id/versions", a.ListTemplateVersions)
	signedIn.GET("/templates/:id/versions/:version", a.GetTemplateVersion)
	signedIn.POST("/templates/:id/preview", a.PreviewPrompt)
	signedIn.GET("/templates/:id/previews", a.ListTemplatePreviews)
	signedIn.POST("/templates/:id/previews/estimate", a.EstimateTemplatePreview)
	signedIn.GET("/brand-kits", a.ListBrandKits)
	signedIn.GET("/brand-kits/default", a.DefaultBrandKit)
	signedIn.GET("/brand-kits/:id", a.GetBrandKit)
	signedIn.GET("/brand-kits/:id/versions", a.ListBrandKitVersions)
	signedIn.GET("/brand-kits/:id/versions/:version", a.GetBrandKitVersion)
	signedIn.GET("/settings", a.GetSettings)
	signedIn.GET("/usage", a.Usage)
	signedIn.GET("/reviews", a.ListReviewItems)

	admin := signedIn.Group("", handlers.RequireAdmin)
	admin.PUT("/template", a.SaveTemplate)
	admin.POST("/templates", a.CreateTemplate)
	admin.POST("/templates/analyze", a.AnalyzeStyle)
	admin.PUT("/templates/:id", a.SaveTemplate)
	admin.PATCH("/templates/:id", a.UpdateTemplateMeta)
	admin.POST("/templates/:id/default", a.SetDefaultTemplate)
	admin.POST("/templates/:id/cover", a.SetTemplateCover)
	admin.POST("/templates/:id/previews", a.GenerateTemplatePreview)
	admin.POST("/brand-kits", a.CreateBrandKit)
	admin.POST("/brand-kits/assets", a.UploadBrandAsset)
	admin.PUT("/brand-kits/:id", a.SaveBrandKit)
	admin.PATCH("/brand-kits/:id", a.RenameBrandKit)
	admin.PUT("/settings", a.UpdateSettings)
	admin.PUT("/generations/:id/review", a.ReviewGeneration)
	admin.DELETE("/generations/:id/review", a.DeleteReview)
	admin.GET("/accounts", a.ListAccounts)
	admin.POST("/accounts", a.CreateAccount)
	admin.PATCH("/accounts/:id", a.UpdateAccount)
	return r
}

// logErrors records server-side failures (handlers attach them with c.Error) without request bodies.
func logErrors(log *slog.Logger) gin.HandlerFunc {
	if log == nil {
		log = slog.Default()
	}
	return func(c *gin.Context) {
		c.Next()
		for _, e := range c.Errors {
			log.Error("request failed", "method", c.Request.Method, "path", c.FullPath(), "status", c.Writer.Status(), "err", e.Err)
		}
	}
}

func Run(ctx context.Context, addr string, handler http.Handler) error {
	ln, err := (&net.ListenConfig{}).Listen(ctx, "tcp", addr)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}
	srv := &http.Server{
		BaseContext:       func(net.Listener) context.Context { return ctx },
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       60 * time.Second, // uploads up to 20MB
		WriteTimeout:      65 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	errs := make(chan error, 1)
	go func() { errs <- srv.Serve(ln) }()
	select {
	case err := <-errs:
		return fmt.Errorf("serve: %w", err)
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdown); err != nil {
			return errors.Join(err, srv.Close())
		}
		return nil
	}
}
