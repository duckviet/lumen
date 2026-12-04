//go:build live

package suggest

import (
	"bytes"
	"context"
	"image"
	_ "image/png"
	"os"
	"testing"

	"lumen/backend/internal/media"
	"lumen/backend/internal/prompt"
)

// Real call, costs a fraction of a cent: go test -tags live -run Live -v ./internal/suggest
func TestLiveSuggestCrab(t *testing.T) {
	key := os.Getenv("OPENAI_API_KEY")
	raw, err := os.ReadFile("../../../legacy/products/cua-thit-ca-mau/source.png")
	if key == "" || err != nil {
		t.Skip("needs OPENAI_API_KEY and the legacy crab photo")
	}
	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	jpeg, _ := media.Thumbnail(img, 1024)
	var scenes []Scene
	for _, s := range prompt.Default().Scenes {
		scenes = append(scenes, Scene{s.Name, s.Prompt})
	}
	s, err := NewOpenAI(key, os.Getenv("SUGGEST_MODEL")).Suggest(context.Background(), Request{ProductName: "Cua thịt Cà Mau", Photos: []Photo{{"source", jpeg}}, Scenes: scenes})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("subject: %s\nlocks: %q\nscenes: %v\nwarnings: %q", s.Subject, s.Locks, s.Scenes, s.Warnings)
}
