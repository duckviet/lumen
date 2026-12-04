package imagegen

import (
	"context"
	"encoding/base64"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestOpenAIEditMultipartRetryAndCost(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls == 1 {
			w.Header().Set("Retry-After", "1")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"error":{"message":"slow down"}}`))
			return
		}
		if r.URL.Path != "/images/edits" || r.Header.Get("Authorization") != "Bearer k" {
			t.Errorf("unexpected request %s %s", r.URL.Path, r.Header.Get("Authorization"))
		}
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Fatal(err)
		}
		files := r.MultipartForm.File["image[]"]
		if len(files) != 1 || files[0].Header.Get("Content-Type") != "image/jpeg" {
			t.Errorf("image part = %v", files)
		}
		if r.FormValue("size") != "1200x1200" || r.FormValue("quality") != "high" || r.FormValue("model") != "gpt-image-2.5-sunburst" {
			t.Errorf("form = size %s quality %s model %s", r.FormValue("size"), r.FormValue("quality"), r.FormValue("model"))
		}
		_, _ = w.Write([]byte(`{"data":[{"b64_json":"` + base64.StdEncoding.EncodeToString([]byte("PNG")) + `"}],
			"usage":{"output_tokens":1000,"input_tokens_details":{"image_tokens":500,"text_tokens":200}}}`))
	}))
	defer srv.Close()
	o := NewOpenAI("k")
	o.BaseURL = srv.URL
	res, err := o.Generate(context.Background(), Request{Model: "gpt-image-2.5-sunburst", Prompt: "p", Quality: Final, W: 1200, H: 1200,
		Images: []Input{{Name: "a.jpg", MIME: "image/jpeg", Bytes: []byte("jpg")}}})
	if err != nil {
		t.Fatal(err)
	}
	want := 1000*30e-6 + 500*8e-6 + 200*5e-6
	if string(res.PNG) != "PNG" || math.Abs(res.CostUSD-want) > 1e-9 || res.Estimated || calls != 2 {
		t.Fatalf("res=%q cost=%v estimated=%v calls=%d", res.PNG, res.CostUSD, res.Estimated, calls)
	}
}

func TestOpenAIClientErrorIsNotRetried(t *testing.T) {
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls++
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":{"message":"Invalid file 'image[0]'"}}`))
	}))
	defer srv.Close()
	o := NewOpenAI("k")
	o.BaseURL = srv.URL
	_, err := o.Generate(context.Background(), Request{Model: "gpt-image-2", Quality: Draft, W: 1024, H: 1024, Images: []Input{{Name: "a.png", MIME: "image/png"}}})
	if err == nil || !strings.Contains(err.Error(), "Invalid file") || calls != 1 {
		t.Fatalf("err=%v calls=%d", err, calls)
	}
}
