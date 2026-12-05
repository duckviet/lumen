package overlay

import (
	"context"
	"image"
	"image/color"
	"math"
	"strings"
	"testing"

	"lumen/backend/internal/prompt"
)

func near(a, b float64) bool { return math.Abs(a-b) < 0.1 }

func TestSafeZone(t *testing.T) {
	z := SafeZone(2400, 700, [][2]int{{21, 9}}) // slider 24:7 shown at 21:9 on mobile
	if !near(z.W, 68.06) || !near(z.X, 15.97) || z.H != 100 {
		t.Fatalf("slider zone %+v", z)
	}
	z = SafeZone(1600, 900, [][2]int{{1, 1}, {3, 1}}) // article cover
	if !near(z.W, 56.25) || !near(z.H, 59.26) {
		t.Fatalf("cover zone %+v", z)
	}
	if z := SafeZone(1600, 900, nil); z != (prompt.Box{W: 100, H: 100}) {
		t.Fatalf("no crops %+v", z)
	}
}

func TestIntersectAndScrim(t *testing.T) {
	if got := Intersect(prompt.Box{X: 6, Y: 12, W: 42, H: 76}, prompt.Box{X: 16, W: 68, H: 100}); got != (prompt.Box{X: 16, Y: 12, W: 32, H: 76}) {
		t.Fatalf("intersect %+v", got)
	}
	left := prompt.Box{X: 4, W: 46} // edge 50: 0.88 at 0%, 0.6 at 35%, 0 from 68%
	if !near(scrimAlpha(left, 0), 0.88) || !near(scrimAlpha(left, 35), 0.6) || scrimAlpha(left, 68) != 0 || scrimAlpha(left, 99) != 0 {
		t.Fatalf("left text scrim: %v %v %v", scrimAlpha(left, 0), scrimAlpha(left, 35), scrimAlpha(left, 68))
	}
	right := prompt.Box{X: 60, W: 36} // mirrored: dark on the right
	if !near(scrimAlpha(right, 100), 0.88) || scrimAlpha(right, 5) != 0 {
		t.Fatalf("right text scrim: %v %v", scrimAlpha(right, 100), scrimAlpha(right, 5))
	}
	if c := (prompt.Box{X: 30, W: 40}); scrimAlpha(c, 0) != 0.45 || scrimAlpha(c, 100) != 0.45 {
		t.Fatal("centred text should get a flat scrim")
	}
}

func TestWrapAndBalance(t *testing.T) {
	width := func(s string) float64 { return float64(len(s)) } // 1px per byte
	if got := wrap([]string{"aaa", "bb", "cccc"}, 6, width); strings.Join(got, "|") != "aaa bb|cccc" {
		t.Fatalf("greedy %q", got)
	}
	if got := wrap([]string{"toolongword", "x"}, 4, width); strings.Join(got, "|") != "toolongword|x" {
		t.Fatalf("overflowing word %q", got)
	}
}

func TestRenderDrawsTextInZoneOnly(t *testing.T) {
	bg := image.NewRGBA(image.Rect(0, 0, 800, 500))
	for i := range bg.Pix {
		bg.Pix[i] = 255 // white
	}
	out, err := Render(context.Background(), bg, 800, 500, prompt.Box{X: 5, Y: 12, W: 52, H: 76}, Text{Headline: "Giao hàng nhanh", Subline: "Trong 2 giờ"}, mustBrand(t))
	if err != nil {
		t.Fatal(err)
	}
	if b := out.Bounds(); b.Dx() != 800 || b.Dy() != 500 {
		t.Fatalf("size %v", b)
	}
	lum := func(c color.Color) uint32 { r, g, b, _ := c.RGBA(); return (r + g + b) / 3 >> 8 }
	if lum(out.At(790, 250)) < 240 {
		t.Fatalf("right edge should stay white (scrim fades out): %d", lum(out.At(790, 250)))
	}
	if lum(out.At(10, 250)) > 120 {
		t.Fatalf("left edge should be darkened by the navy scrim: %d", lum(out.At(10, 250)))
	}
	gold := 0 // headline is gold-light (#ebd0a0) on navy
	for y := 0; y < 500; y++ {
		for x := 40; x < 460; x++ {
			if r, g, b, _ := out.At(x, y).RGBA(); r>>8 > 200 && g>>8 > 170 && b>>8 < 180 {
				gold++
			}
		}
	}
	if gold < 500 {
		t.Fatalf("headline not drawn: %d gold pixels", gold)
	}
}

func mustBrand(t *testing.T) Brand {
	t.Helper()
	b, err := DefaultBrand()
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestBuiltinFontsSetVietnamese(t *testing.T) {
	for _, name := range prompt.BuiltinFonts {
		raw, err := assets.ReadFile("assets/fonts/" + name + ".ttf")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := ParseFont(raw); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	if Hex("#0e243d") != (color.NRGBA{0x0e, 0x24, 0x3d, 0xff}) || !Dark(Hex("#0e243d")) || Dark(Hex("#f4efe6")) {
		t.Fatal("hex / dark")
	}
}
