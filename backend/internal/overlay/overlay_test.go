package overlay

import (
	"context"
	"image"
	"image/color"
	"math"
	"os"
	"os/exec"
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
	if s := Scrim(prompt.Box{X: 4, W: 46}); !strings.HasPrefix(s, "linear-gradient(to right") {
		t.Fatalf("left text: %s", s)
	}
	if s := Scrim(prompt.Box{X: 60, W: 36}); !strings.HasPrefix(s, "linear-gradient(to left") {
		t.Fatalf("right text: %s", s)
	}
	if s := Scrim(prompt.Box{X: 30, W: 40}); strings.Contains(s, "gradient") {
		t.Fatalf("centred text: %s", s)
	}
}

func TestHTMLEscapesAndFillsEverything(t *testing.T) {
	h := HTML("bg.png", prompt.Box{X: 5, Y: 10, W: 40, H: 80}, Text{Headline: `Giảm <b>20%</b> "hôm nay"`, CTA: "Mua ngay"})
	if strings.Contains(h, "{{") || strings.Contains(h, "<b>20%") || !strings.Contains(h, "Giảm &lt;b&gt;20%&lt;/b&gt;") {
		t.Fatal("placeholders left or text not escaped")
	}
	if strings.Count(h, "@font-face") != 8 || !strings.Contains(h, "<svg") {
		t.Fatal("fonts or logo missing")
	}
}

func chrome(t *testing.T) {
	if os.Getenv("CHROME_PATH") != "" {
		return
	}
	for _, name := range []string{"chromium", "chromium-browser", "google-chrome"} {
		if _, err := exec.LookPath(name); err == nil {
			return
		}
	}
	t.Skip("no Chromium: set CHROME_PATH")
}

func TestRenderDrawsTextInZoneOnly(t *testing.T) {
	chrome(t)
	bg := image.NewRGBA(image.Rect(0, 0, 800, 500))
	for i := range bg.Pix {
		bg.Pix[i] = 255 // white
	}
	out, err := Render(context.Background(), bg, 800, 500, prompt.Box{X: 5, Y: 12, W: 52, H: 76}, Text{Headline: "Giao hàng nhanh", Subline: "Trong 2 giờ"})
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
}
