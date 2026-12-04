package imagegen

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"path"
	"time"

	"github.com/jackc/pgx/v5"

	"lumen/backend/internal/media"
	repository "lumen/backend/internal/repository/generated"
)

// Worker drains the generations queue inside the API process. Per-workspace concurrency is
// enforced by the claim query; Slots is the process-wide upper bound.
type Worker struct {
	Q         *repository.Queries
	Storage   *media.Storage
	Providers map[string]Provider
	Log       *slog.Logger
	Slots     int
	Poll      time.Duration
	wake      chan struct{}
}

func (w *Worker) init() {
	if w.wake == nil {
		w.wake = make(chan struct{}, 1)
	}
}

// Wake nudges an idle slot after new work was queued.
func (w *Worker) Wake() {
	w.init()
	select {
	case w.wake <- struct{}{}:
	default:
	}
}

func (w *Worker) Run(ctx context.Context) {
	w.init()
	if n, err := w.Q.RequeueRunning(ctx); err != nil {
		w.Log.Error("requeue interrupted generations", "err", err)
	} else if n > 0 {
		w.Log.Warn("requeued generations interrupted by a restart", "count", n)
	}
	done := make(chan struct{})
	for i := 0; i < w.Slots; i++ {
		go func() {
			defer func() { done <- struct{}{} }()
			w.loop(ctx)
		}()
	}
	for i := 0; i < w.Slots; i++ {
		<-done
	}
}

func (w *Worker) loop(ctx context.Context) {
	for ctx.Err() == nil {
		g, err := w.Q.ClaimGeneration(ctx)
		if errors.Is(err, pgx.ErrNoRows) {
			select {
			case <-ctx.Done():
			case <-w.wake:
			case <-time.After(w.Poll):
			}
			continue
		}
		if err != nil {
			if ctx.Err() == nil {
				w.Log.Error("claim generation", "err", err)
				time.Sleep(w.Poll)
			}
			continue
		}
		w.Wake() // more work may be waiting: let another idle slot look
		w.process(ctx, g)
	}
}

func (w *Worker) process(ctx context.Context, g repository.Generation) {
	log := w.Log.With("generation", g.ID, "scene", g.Scene, "variant", g.Variant, "quality", g.Quality)
	key, res, err := w.generate(ctx, g)
	if ctx.Err() != nil {
		return // shutting down: the row stays 'running' and is requeued on the next start
	}
	if err != nil {
		log.Warn("generation failed", "err", err)
		if err := w.Q.FailGeneration(context.WithoutCancel(ctx), repository.FailGenerationParams{ID: g.ID, Error: err.Error()}); err != nil {
			log.Error("record failure", "err", err)
		}
		return
	}
	// Render before flipping to 'done', so a done image already has its deliverable (or a render error).
	g.OutputKey = key
	if err := w.Render(ctx, g, res.PNG); err != nil {
		log.Warn("render failed", "err", err) // the paid image is kept; rendering can be retried for free
	}
	if err := w.Q.FinishGeneration(context.WithoutCancel(ctx), repository.FinishGenerationParams{ID: g.ID, OutputKey: key, CostUsd: res.CostUSD, CostEstimated: res.Estimated}); err != nil {
		log.Error("record result", "err", err)
		return
	}
	log.Info("generation done", "cost_usd", res.CostUSD)
}

func (w *Worker) generate(ctx context.Context, g repository.Generation) (string, Result, error) {
	provider := w.Providers[g.Provider]
	if provider == nil {
		return "", Result{}, fmt.Errorf("provider %q chưa được cấu hình trên server", g.Provider)
	}
	if w.Storage == nil {
		return "", Result{}, errors.New("chưa cấu hình R2")
	}
	inputs := make([]Input, len(g.InputKeys))
	for i, k := range g.InputKeys {
		b, err := w.Storage.Get(ctx, k)
		if err != nil {
			return "", Result{}, fmt.Errorf("đọc ảnh gốc: %w", err)
		}
		inputs[i] = Input{Name: path.Base(k), MIME: http.DetectContentType(b), Bytes: b}
	}
	res, err := provider.Generate(ctx, Request{Model: g.Model, Prompt: g.Prompt, Quality: Quality(g.Quality), W: int(g.Width), H: int(g.Height), Images: inputs})
	if err != nil {
		return "", Result{}, err
	}
	ws, err := w.Q.GetWorkspace(ctx, g.WorkspaceID)
	if err != nil {
		return "", Result{}, err
	}
	slug, err := OwnerSlug(ctx, w.Q, g)
	if err != nil {
		return "", Result{}, err
	}
	// drafts/ has an R2 lifecycle rule (deleted after 30 days); finals are kept.
	prefix := "gen"
	if g.Quality == string(Draft) {
		prefix = "drafts"
	}
	key := fmt.Sprintf("%s/%s/%s/%s/v%d-%s.png", prefix, ws.Slug, slug, g.Scene, g.Variant, g.CacheKey[:8])
	if err := w.Storage.Put(ctx, key, res.PNG, "image/png"); err != nil {
		return "", Result{}, err
	}
	return key, res, nil
}
