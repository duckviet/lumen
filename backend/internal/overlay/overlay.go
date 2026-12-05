// Package overlay draws banner text and the real logo over a finished background in pure Go, so
// Vietnamese typography is exact: the image model never draws text. It reproduces the layout of
// the old Chromium overlay (legacy/layouts/overlay.html) without a browser.
package overlay

import (
	"bytes"
	"context"
	"embed"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"
	"strings"
	"sync"
	"unicode/utf8"

	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
	"golang.org/x/text/unicode/norm"

	"lumen/backend/internal/prompt"
)

// Fonts are Google Fonts TTFs (OFL), static instances subset to Latin + Vietnamese, kern kept.
// brand-name.png is brand-name.svg rasterized at 400px tall; only its alpha is used.
//
//go:embed assets/fonts/*.ttf assets/brand-name.png
var assets embed.FS

type Text struct {
	Tagline  string `json:"tagline"`
	Headline string `json:"headline"`
	Subline  string `json:"subline"`
	CTA      string `json:"cta"`
	Note     string `json:"note"`
}

var (
	navy      = color.NRGBA{0x0e, 0x24, 0x3d, 0xff}
	gold      = color.NRGBA{0xcf, 0x9c, 0x51, 0xff}
	goldLight = color.NRGBA{0xeb, 0xd0, 0xa0, 0xff}
	ink       = color.NRGBA{0xf4, 0xef, 0xe6, 0xff}
	shadowCol = color.NRGBA{6, 16, 28, 140} // 0.55 alpha
)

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

// scrimAlpha is the brand-navy scrim opacity at horizontal position p (percent of the width): flat
// behind centred text, otherwise darkest on the text's side and gone a little past the zone.
func scrimAlpha(z prompt.Box, p float64) float64 {
	c := z.X + z.W/2
	if c > 40 && c < 60 {
		return 0.45
	}
	edge := z.X + z.W
	if c >= 60 {
		edge, p = 100-z.X, 100-p
	}
	mid, end := edge*0.7, min(100, edge+18)
	switch {
	case p <= mid:
		return 0.88 - 0.28*p/max(mid, 1e-9)
	case p >= end:
		return 0
	default:
		return 0.6 * (end - p) / (end - mid)
	}
}

type assetSet struct {
	body400, body600, display, script *opentype.Font
	logo                              image.Image
}

var load = sync.OnceValues(func() (*assetSet, error) {
	var a assetSet
	for _, f := range []struct {
		dst  **opentype.Font
		file string
	}{{&a.body400, "be-vietnam-pro-400"}, {&a.body600, "be-vietnam-pro-600"}, {&a.display, "playfair-display-700"}, {&a.script, "dancing-script-600"}} {
		raw, err := assets.ReadFile("assets/fonts/" + f.file + ".ttf")
		if err != nil {
			return nil, err
		}
		if *f.dst, err = opentype.Parse(raw); err != nil {
			return nil, fmt.Errorf("font %s: %w", f.file, err)
		}
	}
	raw, err := assets.ReadFile("assets/brand-name.png")
	if err != nil {
		return nil, err
	}
	if a.logo, err = png.Decode(bytes.NewReader(raw)); err != nil {
		return nil, fmt.Errorf("logo: %w", err)
	}
	return &a, nil
})

type style struct {
	font    *opentype.Font
	size    float64 // px
	lh      float64 // line-height as a multiple of size; 0 = the font's normal
	ls      float64 // letter-spacing, px
	col     color.NRGBA
	maxW    float64
	balance bool // text-wrap: balance
}

// block is a laid-out paragraph: lines, each lineH tall with its baseline base below the line top.
type block struct {
	face        font.Face
	st          style
	lines       []string
	lineH, base float64
	w           float64
}

func f64(v fixed.Int26_6) float64 { return float64(v) / 64 }
func fx(v float64) fixed.Int26_6  { return fixed.Int26_6(math.Round(v * 64)) }

func layout(text string, st style) (*block, error) {
	face, err := opentype.NewFace(st.font, &opentype.FaceOptions{Size: st.size, DPI: 72, Hinting: font.HintingNone})
	if err != nil {
		return nil, err
	}
	m := face.Metrics()
	b := &block{face: face, st: st, lineH: f64(m.Height)}
	if st.lh > 0 {
		b.lineH = st.lh * st.size
	}
	b.base = (b.lineH-f64(m.Ascent+m.Descent))/2 + f64(m.Ascent) // CSS half-leading
	words := strings.Fields(norm.NFC.String(text))               // NFC: the fonts have precomposed Vietnamese glyphs, no mark positioning
	b.lines = wrap(words, st.maxW, b.measure)
	if n := len(b.lines); st.balance && n > 1 {
		lo, hi := 0.0, st.maxW // narrowest width that still fits in n lines
		for range 24 {
			if mid := (lo + hi) / 2; len(wrap(words, mid, b.measure)) <= n {
				hi = mid
			} else {
				lo = mid
			}
		}
		b.lines = wrap(words, hi, b.measure)
	}
	for _, l := range b.lines {
		b.w = max(b.w, b.measure(l))
	}
	return b, nil
}

func (b *block) height() float64 { return float64(len(b.lines)) * b.lineH }

func (b *block) measure(s string) float64 {
	var w fixed.Int26_6
	prev := rune(-1)
	for _, r := range s {
		if prev >= 0 {
			w += b.face.Kern(prev, r)
		}
		a, _ := b.face.GlyphAdvance(r)
		w += a
		prev = r
	}
	return f64(w) + b.st.ls*float64(utf8.RuneCountInString(s))
}

// wrap breaks words greedily into lines no wider than maxW; a single word wider than maxW overflows, as in CSS.
func wrap(words []string, maxW float64, measure func(string) float64) []string {
	var lines []string
	cur := ""
	for _, w := range words {
		next := w
		if cur != "" {
			next = cur + " " + w
			if measure(next) > maxW {
				lines, next = append(lines, cur), w
			}
		}
		cur = next
	}
	if cur != "" {
		lines = append(lines, cur)
	}
	return lines
}

func (b *block) draw(dst draw.Image, x, y float64, src image.Image) {
	d := font.Drawer{Dst: dst, Src: src, Face: b.face}
	for i, line := range b.lines {
		d.Dot = fixed.Point26_6{X: fx(x), Y: fx(y + float64(i)*b.lineH + b.base)}
		prev := rune(-1)
		for _, r := range line {
			if prev >= 0 {
				d.Dot.X += b.face.Kern(prev, r)
			}
			d.DrawString(string(r))
			d.Dot.X += fx(b.st.ls)
			prev = r
		}
	}
}

// Render draws the scrim, logo and copy over bg at exactly w×h. zone is the text box, percent of the frame.
func Render(ctx context.Context, bg image.Image, w, h int, zone prompt.Box, t Text) (image.Image, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	a, err := load()
	if err != nil {
		return nil, err
	}
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(dst, dst.Bounds(), image.NewUniform(navy), image.Point{}, draw.Src)
	if bg.Bounds().Size() == dst.Bounds().Size() {
		draw.Draw(dst, dst.Bounds(), bg, bg.Bounds().Min, draw.Over)
	} else {
		xdraw.CatmullRom.Scale(dst, dst.Bounds(), bg, bg.Bounds(), draw.Over, nil)
	}
	for x := range w {
		if s := scrimAlpha(zone, (float64(x)+0.5)*100/float64(w)); s > 0 {
			for y := range h {
				blend(dst, x, y, navy, s)
			}
		}
	}

	// One unit that scales with both width and height, so 16:10 and 24:7 frames get sane type.
	u := min(float64(w)/100, float64(h)*1.75/100)
	zx, zy := zone.X*float64(w)/100, zone.Y*float64(h)/100
	zw, zh := zone.W*float64(w)/100, zone.H*float64(h)/100

	// The copy is a flex column centred vertically in the zone, items left-aligned, empty items hidden.
	type item struct {
		h, mt, mb float64
		draw      func(x, y float64)
	}
	logoH := u * 5.2
	items := []item{{h: logoH, mb: u * 0.8, draw: func(x, y float64) { drawLogo(dst, a.logo, x, y, logoH) }}}
	add := func(text string, st style, pad float64, extra func(b *block, x, y float64)) error {
		if strings.TrimSpace(text) == "" {
			return nil
		}
		b, err := layout(text, st)
		if err != nil {
			return err
		}
		items = append(items, item{h: b.height() + pad, draw: func(x, y float64) {
			if extra != nil {
				extra(b, x, y)
			}
			b.draw(dst, x, y, image.NewUniform(st.col))
		}})
		return nil
	}
	body := func(f *opentype.Font, size, lh float64, c color.NRGBA, maxW float64) style {
		return style{font: f, size: size, lh: lh, col: c, maxW: maxW}
	}
	tagline := body(a.script, u*3.4, 1.15, goldLight, zw)
	headline := style{font: a.display, size: u * 6.4, lh: 1.08, ls: u * 6.4 * 0.01, col: goldLight, maxW: zw, balance: true}
	subline := body(a.body600, u*2.4, 1.35, ink, zw)
	if ch, ok := zeroWidth(a.body600, subline.size); ok {
		subline.maxW = min(zw, 30*ch) // max-width: 30ch
	}
	note := body(a.body400, u*1.6, 0, color.NRGBA{ink.R, ink.G, ink.B, 217}, zw) // opacity 0.85
	if err := add(t.Tagline, tagline, tagline.size*0.1, nil); err != nil {
		return nil, err
	}
	if err := add(strings.ToUpper(t.Headline), headline, 0, func(b *block, x, y float64) {
		textShadow(dst, b, x, y+u*0.3, u*1.6/2)
	}); err != nil {
		return nil, err
	}
	if err := add(t.Subline, subline, 0, nil); err != nil {
		return nil, err
	}
	if err := add(t.Note, note, 0, nil); err != nil {
		return nil, err
	}
	if strings.TrimSpace(t.CTA) != "" {
		b, err := layout(t.CTA, body(a.body600, u*1.9, 0, navy, math.Inf(1))) // white-space: nowrap
		if err != nil {
			return nil, err
		}
		padY, padX := u*1.1, u*2.8
		items = append(items, item{h: b.height() + 2*padY, mt: u * 0.8, draw: func(x, y float64) {
			pill(dst, x, y, b.w+2*padX, b.height()+2*padY, gold)
			b.draw(dst, x+padX, y+padY, image.NewUniform(navy))
		}})
	}

	gap := u * 1.6
	total := gap * float64(len(items)-1)
	for _, it := range items {
		total += it.mt + it.h + it.mb
	}
	y := zy + (zh-total)/2
	for _, it := range items {
		y += it.mt
		it.draw(zx, y)
		y += it.h + it.mb + gap
	}
	return dst, nil
}

func zeroWidth(f *opentype.Font, size float64) (float64, bool) {
	face, err := opentype.NewFace(f, &opentype.FaceOptions{Size: size, DPI: 72, Hinting: font.HintingNone})
	if err != nil {
		return 0, false
	}
	a, ok := face.GlyphAdvance('0')
	return f64(a), ok
}

// blend paints c over dst's pixel at coverage cov (0..1), times c's own alpha.
func blend(dst *image.RGBA, x, y int, c color.NRGBA, cov float64) {
	if !image.Pt(x, y).In(dst.Rect) {
		return
	}
	a := cov * float64(c.A) / 255
	i := dst.PixOffset(x, y)
	for k, v := range [3]uint8{c.R, c.G, c.B} {
		dst.Pix[i+k] = uint8(float64(dst.Pix[i+k])*(1-a) + float64(v)*a + 0.5)
	}
	dst.Pix[i+3] = uint8(float64(dst.Pix[i+3])*(1-a) + 255*a + 0.5)
}

// drawLogo paints the logo's alpha in brand gold, h px tall at (x, y).
func drawLogo(dst *image.RGBA, logo image.Image, x, y, h float64) {
	lb := logo.Bounds()
	r := image.Rect(int(math.Round(x)), int(math.Round(y)), int(math.Round(x+h*float64(lb.Dx())/float64(lb.Dy()))), int(math.Round(y+h)))
	m := image.NewAlpha(r)
	xdraw.CatmullRom.Scale(m, r, logo, lb, draw.Src, nil)
	draw.DrawMask(dst, r, image.NewUniform(gold), image.Point{}, m, r.Min, draw.Over)
}

// pill is a rounded-rect with fully round ends (border-radius: 999px), antialiased.
func pill(dst *image.RGBA, x, y, w, h float64, c color.NRGBA) {
	r := h / 2
	for py := int(math.Floor(y)); py < int(math.Ceil(y+h)); py++ {
		for px := int(math.Floor(x)); px < int(math.Ceil(x+w)); px++ {
			cx, cy := float64(px)+0.5, float64(py)+0.5
			qx := max(x+r, min(cx, x+w-r)) // nearest point on the pill's centre line
			if cov := min(1, r-math.Hypot(cx-qx, cy-(y+r))+0.5); cov > 0 {
				blend(dst, px, py, c, cov)
			}
		}
	}
}

// textShadow draws b's glyphs at (x, y) blurred with Gaussian std dev sigma (CSS blur radius / 2).
func textShadow(dst *image.RGBA, b *block, x, y, sigma float64) {
	pad := int(math.Ceil(3 * sigma))
	r := image.Rect(int(x)-pad, int(y)-pad, int(math.Ceil(x+b.w))+pad, int(math.Ceil(y+b.height()))+pad)
	m := image.NewAlpha(r)
	b.draw(m, x, y, image.Opaque)
	// Three box blurs of radius k approximate a Gaussian with variance k(k+1).
	k := max(1, int(math.Round((math.Sqrt(1+4*sigma*sigma)-1)/2)))
	tmp := make([]uint8, len(m.Pix))
	for range 3 {
		boxBlur(m.Pix, tmp, r.Dx(), r.Dy(), 1, m.Stride, k)
		boxBlur(tmp, m.Pix, r.Dy(), r.Dx(), m.Stride, 1, k)
	}
	draw.DrawMask(dst, r, image.NewUniform(shadowCol), image.Point{}, m, r.Min, draw.Over)
}

// boxBlur averages each of `lines` runs of n samples (step apart, lines lineStep apart) over a
// window of 2k+1, treating samples past the ends as 0.
func boxBlur(src, dst []uint8, n, lines, step, lineStep, k int) {
	win := 2*k + 1
	for l := range lines {
		base, sum := l*lineStep, 0
		for i := 0; i <= k && i < n; i++ {
			sum += int(src[base+i*step])
		}
		for i := range n {
			dst[base+i*step] = uint8((sum + win/2) / win)
			if j := i + k + 1; j < n {
				sum += int(src[base+j*step])
			}
			if j := i - k; j >= 0 {
				sum -= int(src[base+j*step])
			}
		}
	}
}
