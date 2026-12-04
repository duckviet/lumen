package render

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"os/exec"
	"testing"
)

func grey(w, h int) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := range img.Pix {
		img.Pix[i] = 128
		if i%4 == 3 {
			img.Pix[i] = 255
		}
	}
	return img
}

func TestApplyCropsAndIsDeterministic(t *testing.T) {
	src := grey(1536, 1024)
	a := Apply(src, 1200, 1200, Finish{Grain: 10, Vignette: 0.32}, 42)
	if a.Bounds().Dx() != 1200 || a.Bounds().Dy() != 1200 {
		t.Fatalf("size %v", a.Bounds())
	}
	b := Apply(src, 1200, 1200, Finish{Grain: 10, Vignette: 0.32}, 42)
	if !bytes.Equal(a.Pix, b.Pix) {
		t.Fatal("same seed must give identical pixels")
	}
	c := Apply(src, 1200, 1200, Finish{Grain: 10, Vignette: 0.32}, 43)
	if bytes.Equal(a.Pix, c.Pix) {
		t.Fatal("different seed must change the grain")
	}
}

func TestVignetteDarkensCornersOnly(t *testing.T) {
	out := Apply(grey(400, 400), 400, 400, Finish{Vignette: 0.5}, 1)
	center, corner := Luma(out.At(200, 200)), Luma(out.At(2, 2))
	if center < 126 || center > 130 {
		t.Fatalf("centre changed: %.1f", center)
	}
	if corner > center-40 {
		t.Fatalf("corner not darkened: centre %.1f corner %.1f", center, corner)
	}
	plain := Apply(grey(64, 64), 64, 64, Finish{}, 1)
	if l := Luma(plain.At(0, 0)); l < 127 || l > 129 {
		t.Fatalf("no finish must keep pixels: %.1f", l)
	}
}

func TestCoverRect(t *testing.T) {
	if r := coverRect(image.Rect(0, 0, 1536, 1024), 1, 1); r != image.Rect(256, 0, 1280, 1024) {
		t.Fatalf("wide -> square: %v", r)
	}
	if r := coverRect(image.Rect(0, 0, 2400, 800), 24, 7); r != image.Rect(0, 50, 2400, 750) {
		t.Fatalf("3:1 -> 24:7: %v", r)
	}
}

func TestSoftLightNeutral(t *testing.T) {
	for _, b := range []float64{0, 0.1, 0.5, 0.9, 1} {
		if v := softLight(b, 0.5); v != b {
			t.Fatalf("soft-light with 0.5 must be neutral: %v -> %v", b, v)
		}
	}
}

func TestEncodeWebP(t *testing.T) {
	if _, err := exec.LookPath("cwebp"); err != nil {
		t.Skip("cwebp not installed (run make test-render)")
	}
	img := image.NewNRGBA(image.Rect(0, 0, 64, 64))
	img.Set(1, 1, color.White)
	b, err := EncodeWebP(context.Background(), img, 88)
	if err != nil || len(b) < 12 || string(b[:4]) != "RIFF" || string(b[8:12]) != "WEBP" {
		t.Fatalf("webp: %v %q", err, b[:min(12, len(b))])
	}
}
