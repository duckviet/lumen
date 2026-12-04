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
