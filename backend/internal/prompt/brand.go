package prompt

import (
	"errors"
	"regexp"
	"slices"
	"strings"
)

// BrandKit is what stays the same across a shop's templates. Colours, logo, fonts and button are
// drawn exactly by the overlay; Prompt and Negative steer the image model and are only approximate.
type BrandKit struct {
	Colors struct {
		Primary     string `json:"primary"`     // scrim behind the copy
		Accent      string `json:"accent"`      // logo tint
		AccentLight string `json:"accentLight"` // tagline and headline
		Text        string `json:"text"`        // subline and note
	} `json:"colors"`
	Logo struct {
		Light string `json:"light"` // for dark scrims; "" = built-in logo. Storage key of a PNG.
		Dark  string `json:"dark"`  // for light scrims; "" = use Light
		Tint  bool   `json:"tint"`  // paint the logo's shape in the accent colour instead of its own colours
	} `json:"logo"`
	Fonts struct {
		Heading  string `json:"heading"`
		Body     string `json:"body"`
		BodyBold string `json:"bodyBold"`
		Script   string `json:"script"`
	} `json:"fonts"` // a BuiltinFonts name or the storage key of an uploaded TTF
	Button struct {
		Fill   string  `json:"fill"`
		Text   string  `json:"text"`
		Radius float64 `json:"radius"` // 0 square .. 1 pill
	} `json:"button"`
	Prompt   string `json:"prompt"`   // materials, palette, feel: opens every image prompt of a style-based template
	Negative string `json:"negative"` // added to every template's negative
}

// BuiltinFonts ship with the overlay (OFL, Latin + Vietnamese).
var BuiltinFonts = []string{"be-vietnam-pro-400", "be-vietnam-pro-600", "playfair-display-700", "dancing-script-600"}

// AssetPrefix starts the storage key of every uploaded logo or font.
const AssetPrefix = "brand/"

var hexColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

// DefaultKit is Tran Vang's look as the overlay drew it before brand kits existed.
func DefaultKit() BrandKit {
	var k BrandKit
	k.Colors.Primary, k.Colors.Accent, k.Colors.AccentLight, k.Colors.Text = "#0e243d", "#cf9c51", "#ebd0a0", "#f4efe6"
	k.Logo.Tint = true
	k.Fonts.Heading, k.Fonts.Body, k.Fonts.BodyBold, k.Fonts.Script = "playfair-display-700", "be-vietnam-pro-400", "be-vietnam-pro-600", "dancing-script-600"
	k.Button.Fill, k.Button.Text, k.Button.Radius = "#cf9c51", "#0e243d", 1
	k.Prompt = "Premium Vietnamese seafood brand photography for the Tran Vang store. Deep navy (#0E243D) and warm gold (#CF9C51) palette. Photorealistic."
	return k
}

func (k BrandKit) Validate() error {
	for _, c := range []string{k.Colors.Primary, k.Colors.Accent, k.Colors.AccentLight, k.Colors.Text, k.Button.Fill, k.Button.Text} {
		if !hexColor.MatchString(c) {
			return errors.New("Màu phải ở dạng #RRGGBB")
		}
	}
	for _, f := range []string{k.Fonts.Heading, k.Fonts.Body, k.Fonts.BodyBold, k.Fonts.Script} {
		if !slices.Contains(BuiltinFonts, f) && !strings.HasPrefix(f, AssetPrefix) {
			return errors.New("Font không hợp lệ: chọn font có sẵn hoặc upload file TTF")
		}
	}
	for _, l := range []string{k.Logo.Light, k.Logo.Dark} {
		if l != "" && !strings.HasPrefix(l, AssetPrefix) {
			return errors.New("Logo không hợp lệ: upload file PNG")
		}
	}
	if k.Button.Radius < 0 || k.Button.Radius > 1 {
		return errors.New("Bo góc nút từ 0 đến 1")
	}
	if strings.TrimSpace(k.Prompt) == "" || len(k.Prompt) > 1500 || len(k.Negative) > 1000 {
		return errors.New("Cần mô tả thương hiệu (tối đa 1500 ký tự); điều cấm tối đa 1000 ký tự")
	}
	return nil
}

// Resolve applies the kit: a style-based template gets its brand block written from the kit and
// its choices; every template gets the kit's negatives. Templates with a hand-written brand keep it.
func (t Template) Resolve(k BrandKit) Template {
	if t.Style != nil && !t.BrandCustom {
		t.Brand = joinSentences(k.Prompt, t.Style.Prompt())
	}
	if n := strings.TrimSpace(k.Negative); n != "" {
		t.Negative = strings.Trim(strings.TrimSpace(t.Negative)+", "+n, ", ")
	}
	return t
}
