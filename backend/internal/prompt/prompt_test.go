package prompt

import (
	"strings"
	"testing"
)

func TestDefaultTemplateIsValid(t *testing.T) {
	d := Default()
	if err := d.Validate(); err != nil {
		t.Fatal(err)
	}
	if len(d.Scenes) != 3 || d.Scenes[0].Name != "hero" || len(d.Layouts) != 4 {
		t.Fatalf("default template shape changed: %d scenes, %d layouts", len(d.Scenes), len(d.Layouts))
	}
}

func TestProductPromptOrder(t *testing.T) {
	tpl := Template{Brand: "BRAND", NoText: "NOTEXT", Negative: "NEG", Scenes: []Scene{{"hero", "HERO"}}}
	got, err := tpl.ProductPrompt(Product{Name: "Tôm sú", Subject: "prawns", Locks: []string{"striped", "3 prawns"}, Accessories: "ice"}, "hero")
	if err != nil {
		t.Fatal(err)
	}
	want := "BRAND\n\nHERO\n\nKeep the prawns (Tôm sú) EXACTLY as in the input photo: striped; 3 prawns.\n\nProps: ice.\n\nNOTEXT\n\nAvoid: NEG."
	if got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}
	if _, err := tpl.ProductPrompt(Product{Name: "x"}, "macro"); err == nil {
		t.Fatal("unknown scene must fail")
	}
	plain, _ := tpl.ProductPrompt(Product{Name: "Cua"}, "hero")
	if !strings.Contains(plain, "Keep the Cua EXACTLY as in the input photo.") || strings.Contains(plain, "Props") {
		t.Fatalf("minimal product prompt: %s", plain)
	}
}

func TestValidateRejects(t *testing.T) {
	cases := map[string]func(*Template){
		"empty brand":      func(t *Template) { t.Brand = " " },
		"duplicate scene":  func(t *Template) { t.Scenes = append(t.Scenes, t.Scenes[0]) },
		"reserved scene":   func(t *Template) { t.Scenes[0].Name = "source" },
		"bad scene name":   func(t *Template) { t.Scenes[0].Name = "Hero Shot" },
		"zone outside":     func(t *Template) { t.Layouts[0].TextZone = &Box{X: 80, Y: 0, W: 30, H: 10} },
		"overlay no zone":  func(t *Template) { t.Layouts[0].TextZone = nil },
		"tiny layout":      func(t *Template) { t.Layouts[0].Width = 10 },
		"grain too strong": func(t *Template) { t.Finish.Grain = 99 },
		"empty checklist":  func(t *Template) { t.Checklists.Product = []string{""} },
	}
	for name, mutate := range cases {
		tpl := Default()
		mutate(&tpl)
		if tpl.Validate() == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
}

func TestStylePromptAndResolve(t *testing.T) {
	s := DefaultStyle()
	s.Warmth, s.Colors = 2, []string{"lucky_red"}
	s.Custom = []Option{{Group: "accessories", ID: "envelope", Label: "Lì xì", Prompt: "red envelopes"}}
	s.Accessories = append(s.Accessories, "envelope")
	got := s.Prompt()
	want := "Dark slate stone surfaces. A single soft key light from the upper right with a gentle rim light. Warm golden light. Touches of lucky red. Styling props: a few kumquat halves, red envelopes. Editorial, cinematic, high-end restaurant mood."
	if got != want {
		t.Fatalf("style prompt\n got %q\nwant %q", got, want)
	}
	tpl := Default()
	tpl.Style = &s
	tpl.Brand = ""
	if err := tpl.Validate(); err != nil {
		t.Fatal(err)
	}
	k := DefaultKit()
	k.Negative = "neon"
	r := tpl.Resolve(k)
	if !strings.HasPrefix(r.Brand, k.Prompt+" Dark slate") || !strings.HasSuffix(r.Negative, ", neon") {
		t.Fatalf("resolve: %q / %q", r.Brand, r.Negative)
	}
	tpl.BrandCustom, tpl.Brand = true, "Hand written."
	if tpl.Resolve(k).Brand != "Hand written." {
		t.Fatal("custom brand must survive")
	}
	s.Background = "lava"
	if (Template{Brand: "x", Style: &s}).Validate() == nil {
		t.Fatal("unknown option must be rejected")
	}
	if err := DefaultKit().Validate(); err != nil {
		t.Fatal(err)
	}
	bad := DefaultKit()
	bad.Fonts.Body = "comic-sans"
	if bad.Validate() == nil {
		t.Fatal("unknown font must be rejected")
	}
}

// A poster template draws its own lettering: an empty noText must leave no ban on text.
func TestBannerPromptPosterAllowsText(t *testing.T) {
	tpl := Template{Brand: "POSTER", Negative: "NEG", Layouts: []Layout{{Name: "poster", Width: 1200, Height: 1600, Prompt: "LAYOUT"}}}
	got, err := tpl.BannerPrompt("poster", "", []Product{{Name: "Ảnh"}})
	if err != nil {
		t.Fatal(err)
	}
	want := "POSTER\n\nLAYOUT\n\nUse the subject from the reference photos. Keep the Ảnh EXACTLY as in the input photo.\n\nAvoid: NEG."
	if got != want {
		t.Fatalf("got %q", got)
	}
}
