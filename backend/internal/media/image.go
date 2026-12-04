package media

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"image"
	"image/color"
	"image/draw"
	_ "image/gif"
	"image/jpeg"
	"image/png"

	xdraw "golang.org/x/image/draw"
	_ "golang.org/x/image/tiff"
	_ "golang.org/x/image/webp"
)

const (
	maxEdge   = 8000
	maxPixels = 40_000_000
	thumbEdge = 512
)

var (
	ErrTooLarge    = errors.New("Ảnh vượt quá dung lượng cho phép")
	ErrUnsupported = errors.New("Định dạng không hỗ trợ: dùng JPG, PNG, WebP, GIF hoặc TIFF (AVIF/HEIC hãy chuyển sang JPG/PNG)")
	ErrInvalid     = errors.New("Không đọc được ảnh hoặc ảnh quá lớn (tối đa 8000px mỗi cạnh, 40MP)")
)

// Source is an uploaded photo ready to store: Bytes is what the model will see.
type Source struct {
	Bytes, Thumb  []byte
	MIME, Ext     string
	Width, Height int
	SHA256        string
}

// PrepareSource validates an upload and keeps the original bytes whenever the image API
// accepts them as-is (JPEG/PNG/WebP, upright). GIF/TIFF and EXIF-rotated JPEGs are
// re-encoded losslessly to PNG, because Go and the API would otherwise disagree on pixels.
func PrepareSource(raw []byte, maxBytes int64) (Source, error) {
	if int64(len(raw)) > maxBytes {
		return Source{}, ErrTooLarge
	}
	kind := sniff(raw)
	if kind == "" {
		return Source{}, ErrUnsupported
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil || cfg.Width < 1 || cfg.Height < 1 || cfg.Width > maxEdge || cfg.Height > maxEdge || cfg.Width*cfg.Height > maxPixels {
		return Source{}, ErrInvalid
	}
	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return Source{}, ErrInvalid
	}
	orientation := 1
	if kind == "jpeg" {
		orientation = exifOrientation(raw)
	}
	img = orient(img, orientation)

	src := Source{Bytes: raw, MIME: "image/" + kind, Ext: map[string]string{"jpeg": "jpg"}[kind]}
	if src.Ext == "" {
		src.Ext = kind
	}
	if kind == "gif" || kind == "tiff" || orientation != 1 {
		var buf bytes.Buffer
		if err := png.Encode(&buf, img); err != nil {
			return Source{}, err
		}
		src.Bytes, src.MIME, src.Ext = buf.Bytes(), "image/png", "png"
	}
	b := img.Bounds()
	src.Width, src.Height = b.Dx(), b.Dy()
	sum := sha256.Sum256(src.Bytes)
	src.SHA256 = hex.EncodeToString(sum[:])
	if src.Thumb, err = Thumbnail(img, thumbEdge); err != nil {
		return Source{}, err
	}
	return src, nil
}

func sniff(b []byte) string {
	switch {
	case len(b) < 12:
		return ""
	case b[0] == 0xFF && b[1] == 0xD8 && b[2] == 0xFF:
		return "jpeg"
	case bytes.HasPrefix(b, []byte("\x89PNG\r\n\x1a\n")):
		return "png"
	case string(b[0:4]) == "RIFF" && string(b[8:12]) == "WEBP":
		return "webp"
	case bytes.HasPrefix(b, []byte("GIF8")):
		return "gif"
	case bytes.HasPrefix(b, []byte("II*\x00")) || bytes.HasPrefix(b, []byte("MM\x00*")):
		return "tiff"
	}
	return "" // includes AVIF/HEIC (ISO-BMFF "ftyp"), which Go cannot decode without cgo
}

// Thumbnail is a JPEG preview with transparency flattened onto white.
func Thumbnail(img image.Image, edge int) ([]byte, error) {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w > edge || h > edge {
		if w >= h {
			w, h = edge, max(1, h*edge/w)
		} else {
			w, h = max(1, w*edge/h), edge
		}
	}
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.Draw(dst, dst.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), img, b, draw.Over, nil)
	var buf bytes.Buffer
	err := jpeg.Encode(&buf, dst, &jpeg.Options{Quality: 82})
	return buf.Bytes(), err
}

// exifOrientation reads tag 0x0112 from a JPEG APP1 Exif segment; 1 (upright) when absent.
func exifOrientation(b []byte) int {
	for i := 2; i+4 <= len(b) && b[i] == 0xFF; {
		marker, size := b[i+1], int(binary.BigEndian.Uint16(b[i+2:]))
		seg := i + 4
		if marker == 0xDA || seg+size-2 > len(b) { // start of scan: no more metadata
			return 1
		}
		if marker == 0xE1 && size > 14 && string(b[seg:seg+6]) == "Exif\x00\x00" {
			return tiffOrientation(b[seg+6 : seg+size-2])
		}
		i = seg + size - 2
	}
	return 1
}

func tiffOrientation(t []byte) int {
	if len(t) < 8 {
		return 1
	}
	var bo binary.ByteOrder
	switch string(t[:2]) {
	case "II":
		bo = binary.LittleEndian
	case "MM":
		bo = binary.BigEndian
	default:
		return 1
	}
	ifd := int(bo.Uint32(t[4:]))
	if ifd+2 > len(t) {
		return 1
	}
	n := int(bo.Uint16(t[ifd:]))
	for e := 0; e < n; e++ {
		p := ifd + 2 + e*12
		if p+12 > len(t) {
			return 1
		}
		if bo.Uint16(t[p:]) == 0x0112 {
			if v := int(bo.Uint16(t[p+8:])); v >= 1 && v <= 8 {
				return v
			}
			return 1
		}
	}
	return 1
}

// orient applies an EXIF orientation (1-8) so pixels are upright.
func orient(src image.Image, o int) image.Image {
	if o <= 1 || o > 8 {
		return src
	}
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	dw, dh := w, h
	if o >= 5 { // 5-8 swap axes
		dw, dh = h, w
	}
	dst := image.NewNRGBA(image.Rect(0, 0, dw, dh))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			var dx, dy int
			switch o {
			case 2:
				dx, dy = w-1-x, y
			case 3:
				dx, dy = w-1-x, h-1-y
			case 4:
				dx, dy = x, h-1-y
			case 5:
				dx, dy = y, x
			case 6:
				dx, dy = h-1-y, x
			case 7:
				dx, dy = h-1-y, w-1-x
			case 8:
				dx, dy = y, w-1-x
			}
			dst.Set(dx, dy, src.At(b.Min.X+x, b.Min.Y+y))
		}
	}
	return dst
}
