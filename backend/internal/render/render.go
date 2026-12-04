// Package render turns a raw generation into the deliverable: cover-crop to the output size,
// film grain and vignette (the brand finish), then WebP via cwebp. Ported from legacy/src/render.ts.
package render

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"math/rand/v2"
	"os"
	"os/exec"

	"golang.org/x/image/draw"
)

type Finish struct {
	Grain    float64 // 0-40: amplitude of the soft-light noise, in 8-bit levels
	Vignette float64 // 0-1: opacity at the corners
}

var vignetteColor = [3]float64{6.0 / 255, 16.0 / 255, 28.0 / 255} // brand navy-950

// Apply crops src to w×h (cover, centred), then adds grain and vignette. The grain is seeded,
// so the same input, finish and seed always give identical pixels.
func Apply(src image.Image, w, h int, f Finish, seed uint64) *image.NRGBA {
	dst := image.NewNRGBA(image.Rect(0, 0, w, h))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, coverRect(src.Bounds(), w, h), draw.Src, nil)
	rng := rand.New(rand.NewPCG(seed, 0x6c756d656e)) // "lumen"
	cx, cy := float64(w)/2, float64(h)/2
	rx, ry := 0.72*float64(w), 0.72*float64(h) // same ellipse as the legacy SVG radialGradient r=72%
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			i := dst.PixOffset(x, y)
			s := 0.5 + (rng.Float64()*2-1)*f.Grain/255 // noise around mid-grey: soft-light leaves 0.5 unchanged
			dx, dy := (float64(x)+0.5-cx)/rx, (float64(y)+0.5-cy)/ry
			a := f.Vignette * clamp((math.Sqrt(dx*dx+dy*dy)-0.55)/0.45)
			for c := 0; c < 3; c++ {
				v := softLight(float64(dst.Pix[i+c])/255, s)
				v = v*(1-a) + vignetteColor[c]*a
				dst.Pix[i+c] = uint8(math.Round(clamp(v) * 255))
			}
			dst.Pix[i+3] = 255
		}
	}
	return dst
}

// coverRect is the centred region of b with the w:h aspect ratio (CSS object-fit: cover).
func coverRect(b image.Rectangle, w, h int) image.Rectangle {
	bw, bh := b.Dx(), b.Dy()
	if bw*h > bh*w { // source is wider
		cw := bh * w / h
		x := b.Min.X + (bw-cw)/2
		return image.Rect(x, b.Min.Y, x+cw, b.Max.Y)
	}
	ch := bw * h / w
	y := b.Min.Y + (bh-ch)/2
	return image.Rect(b.Min.X, y, b.Max.X, y+ch)
}

// softLight is the W3C compositing soft-light blend.
func softLight(b, s float64) float64 {
	if s <= 0.5 {
		return b - (1-2*s)*b*(1-b)
	}
	d := math.Sqrt(b)
	if b <= 0.25 {
		d = ((16*b-12)*b + 4) * b
	}
	return b + (2*s-1)*(d-b)
}

func clamp(v float64) float64 { return math.Min(1, math.Max(0, v)) }

// EncodeWebP runs cwebp (CWEBP_PATH, default "cwebp"). Go has no WebP encoder without cgo.
func EncodeWebP(ctx context.Context, img image.Image, quality int) ([]byte, error) {
	in, err := os.CreateTemp("", "lumen-*.png")
	if err != nil {
		return nil, err
	}
	defer os.Remove(in.Name())
	out := in.Name() + ".webp"
	defer os.Remove(out)
	if err := png.Encode(in, img); err != nil {
		in.Close()
		return nil, err
	}
	if err := in.Close(); err != nil {
		return nil, err
	}
	bin := os.Getenv("CWEBP_PATH")
	if bin == "" {
		bin = "cwebp"
	}
	var stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, bin, "-quiet", "-q", fmt.Sprint(quality), "-m", "6", "-metadata", "none", in.Name(), "-o", out)
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		if errors.Is(err, exec.ErrNotFound) {
			return nil, errors.New("không tìm thấy cwebp: cài libwebp-tools (Alpine) hoặc webp (Ubuntu), hoặc đặt CWEBP_PATH")
		}
		return nil, fmt.Errorf("cwebp: %w: %s", err, stderr.String())
	}
	return os.ReadFile(out)
}

// Luma is a helper for tests and checks: perceived brightness 0-255.
func Luma(c color.Color) float64 {
	r, g, b, _ := c.RGBA()
	return (0.299*float64(r) + 0.587*float64(g) + 0.114*float64(b)) / 257
}
