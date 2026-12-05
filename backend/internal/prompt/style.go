package prompt

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// Option is one choice in a style group: a Vietnamese label for people and an English sentence
// (or noun phrase, for accessories) for the image model. AI marks a choice the analyzer proposed.
type Option struct {
	Group  string `json:"group"`
	ID     string `json:"id"`
	Label  string `json:"label"`
	Prompt string `json:"prompt"`
	AI     bool   `json:"ai,omitempty"`
}

// Style is a template's look as choices instead of prose; it writes the brand block of the prompt.
// Single-choice groups hold one id ("" = not set), accessories and colors hold several.
type Style struct {
	Background  string   `json:"background"`
	Light       string   `json:"light"`
	Warmth      int      `json:"warmth"`    // -2 cool .. 2 warm
	Intensity   int      `json:"intensity"` // -2 soft .. 2 hard
	Mood        string   `json:"mood"`
	Composition string   `json:"composition"`
	Colors      []string `json:"colors"`
	Accessories []string `json:"accessories"`
	Custom      []Option `json:"custom,omitempty"` // the shop's own choices
}

type StyleGroup struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	Multi bool   `json:"multi"`
}

// StyleGroups in prompt order; Multi groups take several ids.
var StyleGroups = []StyleGroup{
	{"background", "Nền", false},
	{"light", "Ánh sáng", false},
	{"colors", "Màu bổ sung", true},
	{"accessories", "Phụ kiện", true},
	{"mood", "Cảm giác", false},
	{"composition", "Bố cục", false},
}

// StyleOptions is the built-in catalogue. IDs are stored in templates: rename labels freely, never ids.
var StyleOptions = []Option{
	{Group: "background", ID: "dark_slate", Label: "Đá tối", Prompt: "Dark slate stone surfaces."},
	{Group: "background", ID: "crushed_ice", Label: "Đá bào", Prompt: "A generous bed of crushed ice on a dark surface."},
	{Group: "background", ID: "wood", Label: "Gỗ mộc", Prompt: "Weathered dark wooden table."},
	{Group: "background", ID: "marble", Label: "Đá cẩm thạch", Prompt: "Light grey marble surface."},
	{Group: "background", ID: "white", Label: "Nền trắng", Prompt: "Seamless pure white background with a soft contact shadow."},
	{Group: "background", ID: "banana_leaf", Label: "Lá chuối", Prompt: "Fresh banana leaves laid on a dark wooden table."},

	{Group: "light", ID: "upper_right", Label: "Chéo trên phải", Prompt: "A single soft key light from the upper right with a gentle rim light."},
	{Group: "light", ID: "top", Label: "Từ trên xuống", Prompt: "Even overhead light."},
	{Group: "light", ID: "side", Label: "Bên hông", Prompt: "Low side light raking across the textures, deep shadows on the far side."},
	{Group: "light", ID: "window", Label: "Ánh sáng cửa sổ", Prompt: "Natural daylight from a large window."},

	{Group: "colors", ID: "lucky_red", Label: "Đỏ Tết", Prompt: "Touches of lucky red."},
	{Group: "colors", ID: "gold", Label: "Ánh vàng", Prompt: "Warm gold highlights."},
	{Group: "colors", ID: "jade", Label: "Xanh ngọc", Prompt: "Fresh jade-green accents."},
	{Group: "colors", ID: "frost", Label: "Trắng sương", Prompt: "Frosty white and pale blue tones."},

	{Group: "accessories", ID: "lemon", Label: "Chanh", Prompt: "lemon wedges"},
	{Group: "accessories", ID: "kumquat", Label: "Tắc", Prompt: "a few kumquat halves"},
	{Group: "accessories", ID: "herbs", Label: "Rau thơm", Prompt: "fresh herbs"},
	{Group: "accessories", ID: "chili", Label: "Ớt", Prompt: "red chilies"},
	{Group: "accessories", ID: "plate", Label: "Đĩa sứ", Prompt: "a white ceramic plate"},
	{Group: "accessories", ID: "net", Label: "Lưới đánh cá", Prompt: "a rustic fishing net"},
	{Group: "accessories", ID: "mai", Label: "Hoa mai", Prompt: "sprigs of yellow apricot blossom"},

	{Group: "mood", ID: "editorial", Label: "Sang, điện ảnh", Prompt: "Editorial, cinematic, high-end restaurant mood."},
	{Group: "mood", ID: "fresh", Label: "Tươi, chợ sớm", Prompt: "Fresh, bright early-morning market mood."},
	{Group: "mood", ID: "homey", Label: "Gần gũi", Prompt: "Warm, homely family-meal mood."},
	{Group: "mood", ID: "festive", Label: "Lễ hội", Prompt: "Festive celebration mood."},
	{Group: "mood", ID: "catalog", Label: "Catalogue sạch", Prompt: "Clean, neutral e-commerce catalogue look."},

	{Group: "composition", ID: "centered", Label: "Giữa khung", Prompt: "Subject centred with breathing room around it."},
	{Group: "composition", ID: "right", Label: "Lệch phải, chừa trái", Prompt: "Subject on the right third, open negative space on the left."},
	{Group: "composition", ID: "left", Label: "Lệch trái, chừa phải", Prompt: "Subject on the left third, open negative space on the right."},
	{Group: "composition", ID: "tight", Label: "Cận, kín khung", Prompt: "Tight framing: the subject fills the frame."},
}

var (
	warmth    = map[int]string{-2: "Cool, bluish colour temperature.", -1: "Slightly cool light.", 1: "Slightly warm light.", 2: "Warm golden light."}
	intensity = map[int]string{-2: "Very soft, diffused, low-contrast light.", -1: "Soft light.", 1: "Crisp, contrasty light.", 2: "Hard, dramatic high-contrast light."}
)

// DefaultStyle reads like the built-in brand text, so a new template starts close to the shop's look.
func DefaultStyle() Style {
	return Style{Background: "dark_slate", Light: "upper_right", Mood: "editorial", Accessories: []string{"kumquat"}, Colors: []string{}}
}

func (s Style) option(group, id string) (Option, bool) {
	for _, list := range [][]Option{s.Custom, StyleOptions} {
		if i := slices.IndexFunc(list, func(o Option) bool { return o.Group == group && o.ID == id }); i >= 0 {
			return list[i], true
		}
	}
	return Option{}, false
}

// Has reports whether group offers id, built in or custom.
func (s Style) Has(group, id string) bool {
	_, ok := s.option(group, id)
	return ok
}

func (s Style) pick(group string) []string {
	switch group {
	case "background":
		return []string{s.Background}
	case "light":
		return []string{s.Light}
	case "mood":
		return []string{s.Mood}
	case "composition":
		return []string{s.Composition}
	case "colors":
		return s.Colors
	default:
		return s.Accessories
	}
}

// Prompt writes the choices as sentences in a fixed order: the same style always gives the same
// text, so cached images stay valid.
func (s Style) Prompt() string {
	var parts []string
	for _, g := range StyleGroups {
		var picked []string
		for _, id := range s.pick(g.ID) {
			if o, ok := s.option(g.ID, id); ok && id != "" {
				picked = append(picked, o.Prompt)
			}
		}
		if g.ID == "accessories" {
			if len(picked) > 0 {
				parts = append(parts, "Styling props: "+strings.Join(picked, ", ")+".")
			}
			continue
		}
		parts = append(parts, picked...)
		if g.ID == "light" {
			parts = append(parts, warmth[s.Warmth], intensity[s.Intensity])
		}
	}
	return joinSentences(parts...)
}

func (s Style) Validate() error {
	if s.Warmth < -2 || s.Warmth > 2 || s.Intensity < -2 || s.Intensity > 2 {
		return errors.New("Độ ấm và độ gắt từ -2 đến 2")
	}
	if len(s.Custom) > 40 {
		return errors.New("Tối đa 40 lựa chọn tự thêm")
	}
	for i, o := range s.Custom {
		if !slices.ContainsFunc(StyleGroups, func(g StyleGroup) bool { return g.ID == o.Group }) || !namePattern.MatchString(o.ID) {
			return fmt.Errorf("Lựa chọn tự thêm %q không hợp lệ", o.Label)
		}
		if strings.TrimSpace(o.Label) == "" || strings.TrimSpace(o.Prompt) == "" || len(o.Prompt) > 300 {
			return fmt.Errorf("Lựa chọn %q cần tên và câu prompt (tối đa 300 ký tự)", o.ID)
		}
		if _, dup := (Style{Custom: s.Custom[:i]}).option(o.Group, o.ID); dup {
			return fmt.Errorf("Lựa chọn %q bị trùng", o.ID)
		}
	}
	for _, g := range StyleGroups {
		ids := s.pick(g.ID)
		if len(ids) > 8 {
			return fmt.Errorf("%s: tối đa 8 lựa chọn", g.Label)
		}
		for _, id := range ids {
			if _, ok := s.option(g.ID, id); id != "" && !ok {
				return fmt.Errorf("%s: không có lựa chọn %q", g.Label, id)
			}
		}
	}
	return nil
}

// joinSentences joins non-empty parts into one paragraph.
func joinSentences(parts ...string) string {
	out := parts[:0:0]
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return strings.Join(out, " ")
}
