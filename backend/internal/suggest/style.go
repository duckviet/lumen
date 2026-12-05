package suggest

import (
	"context"
	"encoding/base64"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"lumen/backend/internal/prompt"
)

// StyleRequest is a reference image, a description in Vietnamese, or both.
type StyleRequest struct {
	JPEG        []byte
	Description string
}

// StyleDraft is the model's reading of a look, before Clean maps it onto the catalogue.
type StyleDraft struct {
	Name        string   `json:"name"`
	Summary     string   `json:"summary"`
	Background  string   `json:"background"`
	Light       string   `json:"light"`
	Warmth      int      `json:"warmth"`
	Intensity   int      `json:"intensity"`
	Mood        string   `json:"mood"`
	Composition string   `json:"composition"`
	Colors      []string `json:"colors"`
	Accessories []string `json:"accessories"`
	NewOptions  []struct {
		Group  string `json:"group"`
		Label  string `json:"label"`
		Prompt string `json:"prompt"`
	} `json:"newOptions"`
}

// Stylist drafts template style settings; people adjust them before saving.
type Stylist interface {
	Style(ctx context.Context, r StyleRequest) (StyleDraft, error)
}

const styleInstruction = `You help a Vietnamese seafood shop define the LOOK of its AI product photos.
Read the reference image and/or the description and pick settings from the catalogue below.
Rules:
- Only the style: background/surface, light, colour accents, styling props, mood, composition.
- Never describe the product itself (species, count, colour of shells): that comes from the shop's own photos.
- Do not copy logos, text, watermarks or an exact layout from the reference.
- Prefer catalogue ids. If something important is missing, add it to newOptions with a short Vietnamese label and a
  short English prompt sentence (accessories: an English noun phrase), and leave that single-choice field "".
- warmth: -2 cool .. 2 warm; intensity: -2 very soft .. 2 hard. 0 = neutral.
- name: a short Vietnamese template name. summary: one Vietnamese sentence describing the look.
Catalogue (group: id = meaning):
%s
Description from the shop (may be empty): %q`

func styleSchema() map[string]any {
	ids := func(group string) []any {
		out := []any{""}
		for _, o := range prompt.StyleOptions {
			if o.Group == group {
				out = append(out, o.ID)
			}
		}
		return out
	}
	str := map[string]any{"type": "string"}
	enum := func(g string) map[string]any { return map[string]any{"type": "string", "enum": ids(g)} }
	list := func(g string) map[string]any { return map[string]any{"type": "array", "items": enum(g)} }
	groups := []any{}
	for _, g := range prompt.StyleGroups {
		groups = append(groups, g.ID)
	}
	return map[string]any{
		"type": "object", "additionalProperties": false,
		"required": []string{"name", "summary", "background", "light", "warmth", "intensity", "mood", "composition", "colors", "accessories", "newOptions"},
		"properties": map[string]any{
			"name": str, "summary": str,
			"background": enum("background"), "light": enum("light"), "mood": enum("mood"), "composition": enum("composition"),
			"warmth": map[string]any{"type": "integer"}, "intensity": map[string]any{"type": "integer"},
			"colors": list("colors"), "accessories": list("accessories"),
			"newOptions": map[string]any{"type": "array", "items": map[string]any{
				"type": "object", "additionalProperties": false, "required": []string{"group", "label", "prompt"},
				"properties": map[string]any{"group": map[string]any{"type": "string", "enum": groups}, "label": str, "prompt": str},
			}},
		},
	}
}

func (o *OpenAI) Style(ctx context.Context, r StyleRequest) (StyleDraft, error) {
	var cat strings.Builder
	for _, op := range prompt.StyleOptions {
		fmt.Fprintf(&cat, "  %s: %s = %s\n", op.Group, op.ID, op.Prompt)
	}
	content := []map[string]any{{"type": "input_text", "text": fmt.Sprintf(styleInstruction, cat.String(), r.Description)}}
	if len(r.JPEG) > 0 {
		content = append(content, map[string]any{"type": "input_image", "image_url": "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(r.JPEG), "detail": "low"})
	}
	var d StyleDraft
	return d, o.respond(ctx, content, "template_style", styleSchema(), &d)
}

var nonSlug = regexp.MustCompile(`[^a-z0-9]+`)

// Clean turns a draft into a valid style: unknown ids dropped, numbers clamped, new options added
// as AI-marked custom choices and selected. keep is the custom choices the template already has.
func (d StyleDraft) Clean(keep []prompt.Option) (prompt.Style, string, string) {
	s := prompt.Style{Custom: slices.Clone(keep), Colors: []string{}, Accessories: []string{}}
	s.Warmth, s.Intensity = max(-2, min(2, d.Warmth)), max(-2, min(2, d.Intensity))
	for i, n := range d.NewOptions {
		label, text := strings.TrimSpace(n.Label), strings.TrimSpace(n.Prompt)
		if label == "" || text == "" || len(text) > 300 || len(s.Custom) >= 40 {
			continue
		}
		id := strings.Trim(nonSlug.ReplaceAllString(strings.ToLower(text), "_"), "_")
		id = fmt.Sprintf("ai_%s_%d", id[:min(24, len(id))], i)
		s.Custom = append(s.Custom, prompt.Option{Group: n.Group, ID: id, Label: label, Prompt: text, AI: true})
		switch n.Group {
		case "colors":
			d.Colors = append(d.Colors, id)
		case "accessories":
			d.Accessories = append(d.Accessories, id)
		case "background":
			d.Background = cmpOr(d.Background, id)
		case "light":
			d.Light = cmpOr(d.Light, id)
		case "mood":
			d.Mood = cmpOr(d.Mood, id)
		case "composition":
			d.Composition = cmpOr(d.Composition, id)
		}
	}
	known := func(group, id string) string {
		if s.Has(group, id) {
			return id
		}
		return ""
	}
	s.Background, s.Light, s.Mood, s.Composition = known("background", d.Background), known("light", d.Light), known("mood", d.Mood), known("composition", d.Composition)
	for _, l := range []struct {
		group string
		in    []string
		out   *[]string
	}{{"colors", d.Colors, &s.Colors}, {"accessories", d.Accessories, &s.Accessories}} {
		for _, id := range l.in {
			if s.Has(l.group, id) && !slices.Contains(*l.out, id) && len(*l.out) < 8 {
				*l.out = append(*l.out, id)
			}
		}
	}
	return s, strings.TrimSpace(d.Name), strings.TrimSpace(d.Summary)
}

func cmpOr(a, b string) string {
	if a != "" {
		return a
	}
	return b
}

func (f *Fake) Style(_ context.Context, r StyleRequest) (StyleDraft, error) {
	d := StyleDraft{Name: "Tết sum vầy", Summary: "Nền gỗ, ánh ấm, điểm đỏ Tết.", Background: "wood", Light: "upper_right", Warmth: 3,
		Mood: "festive", Colors: []string{"lucky_red", "nope"}, Accessories: []string{"mai"}}
	d.NewOptions = append(d.NewOptions, struct {
		Group  string `json:"group"`
		Label  string `json:"label"`
		Prompt string `json:"prompt"`
	}{"accessories", "Bao lì xì", "red lucky-money envelopes"})
	if len(r.JPEG) == 0 && r.Description == "" {
		return d, fmt.Errorf("empty request")
	}
	return d, nil
}
