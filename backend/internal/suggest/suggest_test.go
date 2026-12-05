package suggest

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"lumen/backend/internal/prompt"
)

func TestOpenAIRequestAndParse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body struct {
			Model string `json:"model"`
			Input []struct {
				Content []map[string]any `json:"content"`
			} `json:"input"`
			Text struct {
				Format map[string]any `json:"format"`
			} `json:"text"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		parts := body.Input[0].Content
		if r.URL.Path != "/responses" || body.Model != "gpt-6-luna" || body.Text.Format["type"] != "json_schema" || body.Text.Format["strict"] != true {
			t.Errorf("request: %s %+v", r.URL.Path, body.Text.Format)
		}
		if len(parts) != 3 || parts[2]["type"] != "input_image" || !strings.HasPrefix(parts[2]["image_url"].(string), "data:image/jpeg;base64,") || !strings.Contains(parts[0]["text"].(string), "topdown: Top-down") {
			t.Errorf("content parts: %v", parts)
		}
		_, _ = w.Write([]byte(`{"output":[{"type":"message","content":[{"type":"output_text","text":"{\"subject\":\"live mud crabs\",\"locks\":[\"three crabs\"],\"scenes\":[\"topdown\"],\"warnings\":[]}"}]}]}`))
	}))
	defer srv.Close()
	o := NewOpenAI("k", "")
	o.BaseURL = srv.URL
	s, err := o.Suggest(context.Background(), Request{ProductName: "Cua", Photos: []Photo{{Scene: "source", JPEG: []byte{1, 2}}}, Scenes: []Scene{{"topdown", "Top-down flat lay"}}})
	if err != nil || s.Subject != "live mud crabs" || s.Locks[0] != "three crabs" {
		t.Fatalf("%v %+v", err, s)
	}
}

func TestOpenAIRefusalAndError(t *testing.T) {
	for body, want := range map[string]string{
		`{"output":[{"content":[{"type":"refusal","refusal":"no"}]}]}`: "từ chối",
		`{"error":{"message":"model does not support json_schema"}}`:   "json_schema",
	} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			if strings.Contains(body, "error") {
				w.WriteHeader(http.StatusBadRequest)
			}
			_, _ = w.Write([]byte(body))
		}))
		o := NewOpenAI("k", "m")
		o.BaseURL = srv.URL
		if _, err := o.Suggest(context.Background(), Request{}); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("want error containing %q, got %v", want, err)
		}
		srv.Close()
	}
}

func TestCleanDropsUnknownScenesAndBlanks(t *testing.T) {
	s := Suggestion{Subject: " crabs ", Locks: []string{"a", " "}, Scenes: []string{"topdown", "underwater"}}.Clean([]Scene{{Name: "topdown"}})
	if s.Subject != "crabs" || len(s.Locks) != 1 || len(s.Scenes) != 1 || s.Warnings == nil {
		t.Fatalf("%+v", s)
	}
}

func TestStyleDraftClean(t *testing.T) {
	d, err := (&Fake{}).Style(context.Background(), StyleRequest{Description: "Tết"})
	if err != nil {
		t.Fatal(err)
	}
	keep := []prompt.Option{{Group: "mood", ID: "mine", Label: "Của tôi", Prompt: "Mine."}}
	s, name, _ := d.Clean(keep)
	if name != "Tết sum vầy" || s.Warmth != 2 || s.Background != "wood" || len(s.Colors) != 1 || s.Colors[0] != "lucky_red" {
		t.Fatalf("clean: %+v", s)
	}
	if len(s.Custom) != 2 || !s.Custom[1].AI || s.Accessories[len(s.Accessories)-1] != s.Custom[1].ID {
		t.Fatalf("new option must be added and selected: %+v / %v", s.Custom, s.Accessories)
	}
	if err := s.Validate(); err != nil {
		t.Fatal(err)
	}
}
