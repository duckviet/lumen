// Package overlay draws banner text and the real logo over a finished background with headless
// Chromium (chromedp), so Vietnamese typography is exact: the image model never draws text.
// Ported from legacy/src/render.ts + legacy/layouts/overlay.html.
package overlay

import (
	"bytes"
	"context"
	"embed"
	"encoding/base64"
	"fmt"
	"html"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/chromedp/chromedp"

	"lumen/backend/internal/prompt"
)

//go:embed assets
var assets embed.FS

type Text struct {
	Tagline  string `json:"tagline"`
	Headline string `json:"headline"`
	Subline  string `json:"subline"`
	CTA      string `json:"cta"`
	Note     string `json:"note"`
}

// SafeZone is the part of a w×h frame still visible when the site crops it (object-fit: cover)
// to each ratio in alsoShownAt. Percent of the frame.
func SafeZone(w, h int, alsoShownAt [][2]int) prompt.Box {
	r := float64(w) / float64(h)
	fw, fh := 1.0, 1.0
	for _, a := range alsoShownAt {
		ar := float64(a[0]) / float64(a[1])
		if ar < r {
			fw = min(fw, ar/r)
		} else {
			fh = min(fh, r/ar)
		}
	}
	return prompt.Box{X: (1 - fw) / 2 * 100, Y: (1 - fh) / 2 * 100, W: fw * 100, H: fh * 100}
}

func Intersect(a, b prompt.Box) prompt.Box {
	x, y := max(a.X, b.X), max(a.Y, b.Y)
	return prompt.Box{X: x, Y: y, W: max(0, min(a.X+a.W, b.X+b.W)-x), H: max(0, min(a.Y+a.H, b.Y+b.H)-y)}
}

// Scrim darkens the side holding the text with brand navy, so copy stays legible on any image.
func Scrim(z prompt.Box) string {
	c := z.X + z.W/2
	if c > 40 && c < 60 {
		return "rgb(14 36 61 / 0.45)"
	}
	dir, edge := "to right", z.X+z.W
	if c >= 60 {
		dir, edge = "to left", 100-z.X
	}
	return fmt.Sprintf("linear-gradient(%s, rgb(14 36 61 / 0.88) 0%%, rgb(14 36 61 / 0.6) %.1f%%, rgb(14 36 61 / 0) %.1f%%)", dir, edge*0.7, min(100, edge+18))
}

var fontFaces = sync.OnceValue(func() string {
	const vi = "U+0102-0103,U+0110-0111,U+0128-0129,U+0168-0169,U+01A0-01A1,U+01AF-01B0,U+0300-0301,U+0303-0304,U+0308-0309,U+0323,U+0329,U+1EA0-1EF9,U+20AB"
	const latin = "U+0000-00FF,U+0131,U+0152-0153,U+02BB-02BC,U+02C6,U+02DA,U+02DC,U+0304,U+0308,U+0329,U+2000-206F,U+20AC,U+2122,U+2191,U+2193,U+2212,U+2215,U+FEFF,U+FFFD"
	var b strings.Builder
	for _, f := range []struct {
		family, file string
		weight       int
	}{{"Be Vietnam Pro", "be-vietnam-pro", 400}, {"Be Vietnam Pro", "be-vietnam-pro", 600}, {"Playfair Display", "playfair-display", 700}, {"Dancing Script", "dancing-script", 600}} {
		for _, sub := range []struct{ name, rng string }{{"vietnamese", vi}, {"latin", latin}} {
			raw, _ := assets.ReadFile(fmt.Sprintf("assets/fonts/%s-%s-%d-normal.woff2", f.file, sub.name, f.weight))
			fmt.Fprintf(&b, "@font-face{font-family:%q;font-weight:%d;font-style:normal;font-display:block;src:url(data:font/woff2;base64,%s) format('woff2');unicode-range:%s}\n",
				f.family, f.weight, base64.StdEncoding.EncodeToString(raw), sub.rng)
		}
	}
	return b.String()
})

// HTML fills the overlay template. bgURL is the finished background; zone is the text box (percent).
func HTML(bgURL string, zone prompt.Box, t Text) string {
	tpl, _ := assets.ReadFile("assets/overlay.html")
	logo, _ := assets.ReadFile("assets/brand-name.svg")
	r := strings.NewReplacer(
		"{{fonts}}", fontFaces(), "{{bg}}", bgURL, "{{scrim}}", Scrim(zone), "{{logo}}", string(logo),
		"{{zx}}", fmt.Sprintf("%.2f", zone.X), "{{zy}}", fmt.Sprintf("%.2f", zone.Y),
		"{{zw}}", fmt.Sprintf("%.2f", zone.W), "{{zh}}", fmt.Sprintf("%.2f", zone.H),
		"{{tagline}}", html.EscapeString(t.Tagline), "{{headline}}", html.EscapeString(t.Headline),
		"{{subline}}", html.EscapeString(t.Subline), "{{note}}", html.EscapeString(t.Note), "{{cta}}", html.EscapeString(t.CTA),
	)
	return r.Replace(string(tpl))
}

var chromeMu sync.Mutex // one Chromium at a time keeps memory flat on a small instance

// Render screenshots the overlay at exactly w×h over bg. Chromium comes from CHROME_PATH or PATH.
func Render(ctx context.Context, bg image.Image, w, h int, zone prompt.Box, t Text) (image.Image, error) {
	chromeMu.Lock()
	defer chromeMu.Unlock()
	dir, err := os.MkdirTemp("", "lumen-overlay-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	var bgBuf bytes.Buffer
	if err := png.Encode(&bgBuf, bg); err != nil {
		return nil, err
	}
	if err := os.WriteFile(filepath.Join(dir, "bg.png"), bgBuf.Bytes(), 0o600); err != nil {
		return nil, err
	}
	page := filepath.Join(dir, "overlay.html")
	if err := os.WriteFile(page, []byte(HTML("bg.png", zone, t)), 0o600); err != nil {
		return nil, err
	}

	opts := append(chromedp.DefaultExecAllocatorOptions[:], chromedp.NoSandbox, chromedp.Flag("disable-dev-shm-usage", true), chromedp.Flag("hide-scrollbars", true))
	if p := os.Getenv("CHROME_PATH"); p != "" {
		opts = append(opts, chromedp.ExecPath(p))
	}
	// The timeout sits on the allocator: chromedp must not get a deadline on its first Run.
	timeoutCtx, cancelTimeout := context.WithTimeout(ctx, 60*time.Second)
	defer cancelTimeout()
	allocCtx, cancelAlloc := chromedp.NewExecAllocator(timeoutCtx, opts...)
	defer cancelAlloc()
	browserCtx, cancelBrowser := chromedp.NewContext(allocCtx)
	defer cancelBrowser()
	if err := chromedp.Do(browserCtx, chromedp.EmulateViewport(int64(w), int64(h)), chromedp.Navigate("file://"+page)); err != nil {
		return nil, fmt.Errorf("chromium overlay: %w", err)
	}
	if _, err := chromedp.Run(browserCtx, chromedp.Evaluate[int](`document.fonts.ready.then(() => document.fonts.size)`, chromedp.EvalAwaitPromise)); err != nil {
		return nil, fmt.Errorf("chromium fonts: %w", err)
	}
	shot, err := chromedp.Run(browserCtx, chromedp.CaptureScreenshot())
	if err != nil {
		return nil, fmt.Errorf("chromium screenshot: %w", err)
	}
	img, err := png.Decode(bytes.NewReader(shot))
	if err != nil {
		return nil, err
	}
	if b := img.Bounds(); b.Dx() != w || b.Dy() != h {
		return nil, fmt.Errorf("chromium screenshot is %dx%d, want %dx%d", b.Dx(), b.Dy(), w, h)
	}
	return img, nil
}
