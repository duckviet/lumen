package legacy

import (
	"encoding/json"
	"os"
	"testing"

	"lumen/backend/internal/prompt"
)

func TestConvertTemplateKeepsOrder(t *testing.T) {
	raw := []byte(`{"brand":"B","noText":"N","people":"P","negative":"X","finish":{"grain":10,"vignette":0.3},
		"scenes":{"zeta":"Z","alpha":"A"},
		"layouts":{"wide":{"width":2400,"height":700,"overlay":true,"prompt":"W","textZone":{"x":5,"y":10,"w":40,"h":80},"alsoShownAt":[[21,9]]}},
		"checklists":{"product":["one"],"banner":[],"cover":[]}}`)
	tpl, err := ConvertTemplate(raw)
	if err != nil {
		t.Fatal(err)
	}
	if tpl.Scenes[0].Name != "zeta" || tpl.Scenes[1].Name != "alpha" || tpl.Layouts[0].Name != "wide" || tpl.Layouts[0].AlsoShownAt[0] != [2]int{21, 9} {
		t.Fatalf("converted = %+v", tpl)
	}
}

// The built-in default was derived from the real legacy file; converting it must give the same template.
func TestConvertRealLegacyTemplate(t *testing.T) {
	raw, err := os.ReadFile("../../../legacy/template.json")
	if err != nil {
		t.Skip("legacy folder not available")
	}
	tpl, err := ConvertTemplate(raw)
	if err != nil {
		t.Fatal(err)
	}
	got, _ := json.Marshal(tpl)
	want, _ := json.Marshal(prompt.Default())
	if string(got) != string(want) {
		t.Fatalf("legacy template differs from default:\n%s\n%s", got, want)
	}
}
