package media

import (
	"bytes"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"testing"
)

// halves is 40x20: left half red, right half blue.
func halves() image.Image {
	img := image.NewRGBA(image.Rect(0, 0, 40, 20))
	for y := 0; y < 20; y++ {
		for x := 0; x < 40; x++ {
			c := color.RGBA{220, 20, 20, 255}
			if x >= 20 {
				c = color.RGBA{20, 20, 220, 255}
			}
			img.Set(x, y, c)
		}
	}
	return img
}

func jpegWithOrientation(t *testing.T, o uint16) []byte {
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, halves(), &jpeg.Options{Quality: 95}); err != nil {
		t.Fatal(err)
	}
	// APP1: "Exif\0\0" + big-endian TIFF with one IFD entry: 0x0112 SHORT 1 = o.
	tiff := []byte{'M', 'M', 0, 42, 0, 0, 0, 8, 0, 1, 0x01, 0x12, 0, 3, 0, 0, 0, 1, byte(o >> 8), byte(o), 0, 0, 0, 0, 0, 0}
	payload := append([]byte("Exif\x00\x00"), tiff...)
	seg := append([]byte{0xFF, 0xE1, byte((len(payload) + 2) >> 8), byte(len(payload) + 2)}, payload...)
	raw := buf.Bytes()
	return append(append(append([]byte{}, raw[:2]...), seg...), raw[2:]...)
}

func isRed(c color.Color) bool  { r, _, b, _ := c.RGBA(); return r > 2*b }
func isBlue(c color.Color) bool { r, _, b, _ := c.RGBA(); return b > 2*r }

func TestPrepareSourceKeepsUprightJPEGBytes(t *testing.T) {
	raw := jpegWithOrientation(t, 1)
	s, err := PrepareSource(raw, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(s.Bytes, raw) || s.MIME != "image/jpeg" || s.Ext != "jpg" || s.Width != 40 || s.Height != 20 || len(s.Thumb) == 0 || len(s.SHA256) != 64 {
		t.Fatalf("unexpected %+v", s.MIME)
	}
}

func TestPrepareSourceAppliesEXIFRotation(t *testing.T) {
	s, err := PrepareSource(jpegWithOrientation(t, 6), 1<<20) // 6 = rotate 90° clockwise
	if err != nil {
		t.Fatal(err)
	}
	if s.MIME != "image/png" || s.Width != 20 || s.Height != 40 {
		t.Fatalf("got %s %dx%d, want png 20x40", s.MIME, s.Width, s.Height)
	}
	img, _, err := image.Decode(bytes.NewReader(s.Bytes))
	if err != nil {
		t.Fatal(err)
	}
	// Rotating clockwise moves the left (red) half to the top.
	if !isRed(img.At(10, 5)) || !isBlue(img.At(10, 35)) {
		t.Fatal("pixels not rotated clockwise")
	}
}

func TestPrepareSourceConvertsGIFAndRejectsOthers(t *testing.T) {
	var g bytes.Buffer
	pal := image.NewPaletted(image.Rect(0, 0, 8, 8), color.Palette{color.White, color.Black})
	if err := gif.Encode(&g, pal, nil); err != nil {
		t.Fatal(err)
	}
	if s, err := PrepareSource(g.Bytes(), 1<<20); err != nil || s.MIME != "image/png" {
		t.Fatalf("gif: %v %s", err, s.MIME)
	}
	avif := append([]byte{0, 0, 0, 0x1c}, []byte("ftypavif\x00\x00\x00\x00avifmif1")...)
	if _, err := PrepareSource(avif, 1<<20); err != ErrUnsupported {
		t.Fatalf("avif err = %v", err)
	}
	if _, err := PrepareSource(jpegWithOrientation(t, 1), 10); err != ErrTooLarge {
		t.Fatalf("size err = %v", err)
	}
	if _, err := PrepareSource([]byte("\xFF\xD8\xFFgarbage-not-a-jpeg"), 1<<20); err != ErrInvalid {
		t.Fatalf("garbage err = %v", err)
	}
}

func TestOrientAllEight(t *testing.T) {
	src := halves()
	for o := 1; o <= 8; o++ {
		b := orient(src, o).Bounds()
		if (o >= 5) != (b.Dx() == 20 && b.Dy() == 40) {
			t.Errorf("orientation %d: size %v", o, b)
		}
	}
}
