// Package prompt holds the brand template (brand, scene and layout blocks) and assembles
// the final prompt sent to the image model. Ported from legacy/src/data.ts.
package prompt

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

//go:embed default_template.json
var defaultJSON []byte

type Box struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
	W float64 `json:"w"`
	H float64 `json:"h"`
}

type Scene struct {
	Name   string `json:"name"`
	Prompt string `json:"prompt"`
}

type Layout struct {
	Name        string   `json:"name"`
	Width       int      `json:"width"`
	Height      int      `json:"height"`
	Overlay     bool     `json:"overlay"`
	Prompt      string   `json:"prompt"`
	TextZone    *Box     `json:"textZone,omitempty"`
	AlsoShownAt [][2]int `json:"alsoShownAt,omitempty"`
}

type Template struct {
	// Brand opens every prompt. With Style set it is written from the brand kit and the style
	// (see Resolve) unless BrandCustom: then it is hand-written, like templates made before styles.
	Brand       string `json:"brand"`
	Style       *Style `json:"style,omitempty"`
	BrandCustom bool   `json:"brandCustom,omitempty"`
	NoText      string `json:"noText"`
	People      string `json:"people"`
	Negative    string `json:"negative"`
	Finish      struct {
		Grain    float64 `json:"grain"`
		Vignette float64 `json:"vignette"`
	} `json:"finish"`
	Scenes     []Scene  `json:"scenes"`
	Layouts    []Layout `json:"layouts"`
	Checklists struct {
		Product []string `json:"product"`
		Banner  []string `json:"banner"`
		Cover   []string `json:"cover"`
	} `json:"checklists"`
}

// Default is the template a workspace starts from before its first saved version.
func Default() Template {
	var t Template
	if err := json.Unmarshal(defaultJSON, &t); err != nil {
		panic(err) // embedded file is covered by tests
	}
	return t
}

var namePattern = regexp.MustCompile(`^[a-z0-9_-]{1,40}$`)

// Validate returns a user-facing message for the first problem found.
func (t Template) Validate() error {
	if (t.Style == nil || t.BrandCustom) && strings.TrimSpace(t.Brand) == "" {
		return errors.New("Brand không được để trống")
	}
	if t.Style != nil {
		if err := t.Style.Validate(); err != nil {
			return err
		}
	}
	if t.Finish.Grain < 0 || t.Finish.Grain > 40 || t.Finish.Vignette < 0 || t.Finish.Vignette > 1 {
		return errors.New("Grain từ 0 đến 40, vignette từ 0 đến 1")
	}
	seen := map[string]bool{}
	for _, s := range t.Scenes {
		if !namePattern.MatchString(s.Name) || s.Name == "source" || seen["s:"+s.Name] {
			return fmt.Errorf("Tên scene %q không hợp lệ hoặc bị trùng (chữ thường, số, '-', '_'; không dùng 'source')", s.Name)
		}
		seen["s:"+s.Name] = true
		if strings.TrimSpace(s.Prompt) == "" {
			return fmt.Errorf("Scene %q chưa có prompt", s.Name)
		}
	}
	for _, l := range t.Layouts {
		if !namePattern.MatchString(l.Name) || seen["l:"+l.Name] {
			return fmt.Errorf("Tên layout %q không hợp lệ hoặc bị trùng", l.Name)
		}
		seen["l:"+l.Name] = true
		if l.Width < 64 || l.Width > 4096 || l.Height < 64 || l.Height > 4096 {
			return fmt.Errorf("Layout %q: kích thước phải từ 64 đến 4096px", l.Name)
		}
		if strings.TrimSpace(l.Prompt) == "" {
			return fmt.Errorf("Layout %q chưa có prompt", l.Name)
		}
		if z := l.TextZone; z != nil && (z.X < 0 || z.Y < 0 || z.W <= 0 || z.H <= 0 || z.X+z.W > 100 || z.Y+z.H > 100) {
			return fmt.Errorf("Layout %q: vùng chữ phải nằm trong khung (0-100%%)", l.Name)
		}
		if l.Overlay && l.TextZone == nil {
			return fmt.Errorf("Layout %q có chữ nhưng chưa có vùng chữ", l.Name)
		}
		for _, r := range l.AlsoShownAt {
			if r[0] <= 0 || r[1] <= 0 {
				return fmt.Errorf("Layout %q: tỉ lệ crop phải dương", l.Name)
			}
		}
	}
	for _, list := range [][]string{t.Checklists.Product, t.Checklists.Banner, t.Checklists.Cover} {
		if len(list) > 20 {
			return errors.New("Mỗi checklist tối đa 20 mục")
		}
		for _, c := range list {
			if strings.TrimSpace(c) == "" {
				return errors.New("Mục checklist không được để trống")
			}
		}
	}
	return nil
}

func (t Template) Scene(name string) (Scene, bool) {
	for _, s := range t.Scenes {
		if s.Name == name {
			return s, true
		}
	}
	return Scene{}, false
}

func (t Template) Layout(name string) (Layout, bool) {
	for _, l := range t.Layouts {
		if l.Name == name {
			return l, true
		}
	}
	return Layout{}, false
}

// BannerPrompt: brand, layout, what the image shows, reference product locks, people, no-text, negative.
// Text is never in the prompt: the overlay draws it, so editing copy costs nothing.
func (t Template) BannerPrompt(layout, scene string, refs []Product) (string, error) {
	l, ok := t.Layout(layout)
	if !ok {
		return "", fmt.Errorf("Template không có layout %q", layout)
	}
	parts := []string{t.Brand, l.Prompt, scene}
	if len(refs) > 0 {
		locks := make([]string, len(refs))
		for i, p := range refs {
			locks[i] = lockLine(p)
		}
		parts = append(parts, "Use the subject from the reference photos. "+strings.Join(locks, " "))
	}
	parts = append(parts, t.People, t.NoText, "Avoid: "+t.Negative+".")
	return joinNonEmpty(parts), nil
}

// Product is the part of a product that reaches the prompt.
type Product struct {
	Name, Subject, Accessories string
	Locks                      []string
}

func lockLine(p Product) string {
	subject := p.Name
	if p.Subject != "" {
		subject = p.Subject + " (" + p.Name + ")"
	}
	if len(p.Locks) == 0 {
		return "Keep the " + subject + " EXACTLY as in the input photo."
	}
	return "Keep the " + subject + " EXACTLY as in the input photo: " + strings.Join(p.Locks, "; ") + "."
}

// ProductPrompt joins the blocks in a fixed order: brand, scene, locks, props, no-text, negative.
func (t Template) ProductPrompt(p Product, scene string) (string, error) {
	s, ok := t.Scene(scene)
	if !ok {
		return "", fmt.Errorf("Template không có scene %q", scene)
	}
	parts := []string{t.Brand, s.Prompt, lockLine(p)}
	if p.Accessories != "" {
		parts = append(parts, "Props: "+p.Accessories+".")
	}
	parts = append(parts, t.NoText, "Avoid: "+t.Negative+".")
	return joinNonEmpty(parts), nil
}

func joinNonEmpty(parts []string) string {
	out := parts[:0:0]
	for _, p := range parts {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return strings.Join(out, "\n\n")
}
