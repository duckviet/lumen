// Package suggest drafts a product's subject, fidelity locks and scenes from its source photos with
// a vision model. The result is only a draft: people review it before saving.
package suggest

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type Photo struct {
	Scene string // "source" or a scene name
	JPEG  []byte
}

type Scene struct{ Name, Prompt string }

type Request struct {
	ProductName string
	Photos      []Photo
	Scenes      []Scene // template scenes the model may pick from
}

type Suggestion struct {
	Subject  string   `json:"subject"`
	Locks    []string `json:"locks"`
	Scenes   []string `json:"scenes"`
	Warnings []string `json:"warnings"`
}

type Suggester interface {
	Suggest(ctx context.Context, r Request) (Suggestion, error)
}

const instruction = `You help a Vietnamese seafood shop make AI product photos that stay faithful to the real goods.
The image model will EDIT the photo(s) below: it keeps the camera angle and the subject, and replaces background and light.
Product name (Vietnamese): %q.

Return JSON:
- subject: short English noun phrase for the main subject, e.g. "live mud crabs" or "raw black tiger prawns".
- locks: 3 to 6 short English sentences of things the image model must keep EXACTLY, read from the photo:
  exact count of the main subject (ignore items in the background), shell colour and that it is raw (not cooked orange-red),
  patterns (stripes, spots), ties/bands/packaging, pose, container (basket, tray) if part of the presentation.
- scenes: names from this list whose camera angle matches the photo(s); a top-down photo cannot make a 3/4 hero or a macro:
%s
- warnings: problems with the source photo, in Vietnamese, short (e.g. hands covering the body, cut-off subject, blur,
  cluttered background with more items, wrong angle for a scene). Empty list if the photo is fine.
Each image is labelled with the scene it is for ("source" = used for every scene).`

var schema = map[string]any{
	"type": "object", "additionalProperties": false,
	"required": []string{"subject", "locks", "scenes", "warnings"},
	"properties": map[string]any{
		"subject":  map[string]any{"type": "string"},
		"locks":    map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
		"scenes":   map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
		"warnings": map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
	},
}

// OpenAI uses the Responses API with Structured Outputs.
type OpenAI struct {
	APIKey, Model, BaseURL string
	HTTP                   *http.Client
}

func NewOpenAI(key, model string) *OpenAI {
	if model == "" {
		model = "gpt-6-luna" // cheapest vision model (Dec 2026); set SUGGEST_MODEL if it rejects json_schema
	}
	return &OpenAI{APIKey: key, Model: model, BaseURL: "https://api.openai.com/v1", HTTP: &http.Client{Timeout: 90 * time.Second}}
}

func (o *OpenAI) Suggest(ctx context.Context, r Request) (Suggestion, error) {
	var sceneList strings.Builder
	for _, s := range r.Scenes {
		fmt.Fprintf(&sceneList, "  - %s: %s\n", s.Name, s.Prompt)
	}
	content := []map[string]any{{"type": "input_text", "text": fmt.Sprintf(instruction, r.ProductName, sceneList.String())}}
	for _, p := range r.Photos {
		content = append(content,
			map[string]any{"type": "input_text", "text": "Photo for scene: " + p.Scene},
			map[string]any{"type": "input_image", "image_url": "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(p.JPEG), "detail": "high"})
	}
	var out Suggestion
	return out, o.respond(ctx, content, "product_locks", schema, &out)
}

// respond sends one user message to the Responses API with a strict JSON schema and decodes the answer into out.
func (o *OpenAI) respond(ctx context.Context, content []map[string]any, name string, schema map[string]any, out any) error {
	body, _ := json.Marshal(map[string]any{
		"model": o.Model,
		"input": []map[string]any{{"role": "user", "content": content}},
		"text":  map[string]any{"format": map[string]any{"type": "json_schema", "name": name, "schema": schema, "strict": true}},
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, o.BaseURL+"/responses", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+o.APIKey)
	res, err := o.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	var parsed struct {
		Output []struct {
			Content []struct {
				Type    string `json:"type"`
				Text    string `json:"text"`
				Refusal string `json:"refusal"`
			} `json:"content"`
		} `json:"output"`
		Error *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	_ = json.Unmarshal(raw, &parsed)
	if res.StatusCode != http.StatusOK {
		msg := string(raw)
		if parsed.Error != nil {
			msg = parsed.Error.Message
		}
		return fmt.Errorf("OpenAI %d: %s", res.StatusCode, msg)
	}
	for _, item := range parsed.Output {
		for _, c := range item.Content {
			if c.Refusal != "" {
				return errors.New("model từ chối: " + c.Refusal)
			}
			if c.Type == "output_text" {
				if err := json.Unmarshal([]byte(c.Text), out); err != nil {
					return fmt.Errorf("model trả JSON lỗi: %w", err)
				}
				return nil
			}
		}
	}
	return errors.New("model không trả kết quả")
}

// Clean keeps only known scenes and non-empty strings, so a sloppy answer cannot reach the form.
func (s Suggestion) Clean(known []Scene) Suggestion {
	trim := func(in []string) []string {
		out := []string{}
		for _, v := range in {
			if v = strings.TrimSpace(v); v != "" {
				out = append(out, v)
			}
		}
		return out
	}
	out := Suggestion{Subject: strings.TrimSpace(s.Subject), Locks: trim(s.Locks), Warnings: trim(s.Warnings), Scenes: []string{}}
	for _, name := range trim(s.Scenes) {
		for _, k := range known {
			if k.Name == name {
				out.Scenes = append(out.Scenes, name)
			}
		}
	}
	return out
}

// Fake returns a fixed draft; used by tests.
type Fake struct{ Got Request }

func (f *Fake) Suggest(_ context.Context, r Request) (Suggestion, error) {
	f.Got = r
	return Suggestion{Subject: "live mud crabs", Locks: []string{"exactly three crabs", " "}, Scenes: []string{"topdown", "underwater"}, Warnings: []string{"Tay che một phần rổ"}}, nil
}
