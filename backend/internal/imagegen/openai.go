package imagegen

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"strconv"
	"strings"
	"time"
)

// shortcut: historical gpt-image-2 per-image output prices at 1024², scaled by area (final calibrated
// 2026-11-26 from one real run). Real cost comes from `usage`; recalibrate after ~10 finals.
var per1024 = map[Quality]float64{Draft: 0.006, Final: 0.05}

const (
	perInputImage = 0.015
	rateImageIn   = 8e-6 // USD per token, gpt-image-2.x
	rateTextIn    = 5e-6
	rateOut       = 30e-6
)

type OpenAI struct {
	APIKey  string
	BaseURL string // default https://api.openai.com/v1
	HTTP    *http.Client
	Retries int
}

func NewOpenAI(key string) *OpenAI {
	return &OpenAI{APIKey: key, BaseURL: "https://api.openai.com/v1", HTTP: &http.Client{Timeout: 4 * time.Minute}, Retries: 3}
}

func (o *OpenAI) Estimate(_ string, q Quality, w, h, images int) float64 {
	return per1024[q]*float64(w*h)/(1024*1024) + perInputImage*float64(images)
}

func (o *OpenAI) size(model string, w, h int) string {
	if strings.HasPrefix(model, "gpt-image-2") { // only 2.x accepts arbitrary WxH
		return fmt.Sprintf("%dx%d", w, h)
	}
	switch {
	case float64(w) > float64(h)*1.2:
		return "1536x1024"
	case float64(h) > float64(w)*1.2:
		return "1024x1536"
	}
	return "1024x1024"
}

type openAIResponse struct {
	Data []struct {
		B64 string `json:"b64_json"`
	} `json:"data"`
	Usage *struct {
		OutputTokens       int `json:"output_tokens"`
		InputTokensDetails struct {
			ImageTokens int `json:"image_tokens"`
			TextTokens  int `json:"text_tokens"`
		} `json:"input_tokens_details"`
	} `json:"usage"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func (o *OpenAI) Generate(ctx context.Context, r Request) (Result, error) {
	quality := map[Quality]string{Draft: "low", Final: "high"}[r.Quality]
	build := func() (*http.Request, error) {
		if len(r.Images) == 0 {
			body, _ := json.Marshal(map[string]any{"model": r.Model, "prompt": r.Prompt, "quality": quality, "size": o.size(r.Model, r.W, r.H), "n": 1, "output_format": "png"})
			req, err := http.NewRequestWithContext(ctx, http.MethodPost, o.BaseURL+"/images/generations", bytes.NewReader(body))
			if err == nil {
				req.Header.Set("Content-Type", "application/json")
			}
			return req, err
		}
		var buf bytes.Buffer
		w := multipart.NewWriter(&buf)
		for k, v := range map[string]string{"model": r.Model, "prompt": r.Prompt, "quality": quality, "size": o.size(r.Model, r.W, r.H), "n": "1", "output_format": "png"} {
			_ = w.WriteField(k, v)
		}
		for _, img := range r.Images {
			// The API rejects application/octet-stream, so every part declares its real type.
			h := textproto.MIMEHeader{}
			h.Set("Content-Disposition", fmt.Sprintf(`form-data; name="image[]"; filename=%q`, img.Name))
			h.Set("Content-Type", img.MIME)
			part, err := w.CreatePart(h)
			if err != nil {
				return nil, err
			}
			_, _ = part.Write(img.Bytes)
		}
		_ = w.Close()
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, o.BaseURL+"/images/edits", &buf)
		if err == nil {
			req.Header.Set("Content-Type", w.FormDataContentType())
		}
		return req, err
	}

	var lastErr error
	for attempt := 0; attempt <= o.Retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return Result{}, ctx.Err()
			case <-time.After(backoff(attempt, lastErr)):
			}
		}
		req, err := build()
		if err != nil {
			return Result{}, err
		}
		req.Header.Set("Authorization", "Bearer "+o.APIKey)
		res, err := o.HTTP.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		body, _ := io.ReadAll(res.Body)
		res.Body.Close()
		var out openAIResponse
		_ = json.Unmarshal(body, &out)
		if res.StatusCode == http.StatusTooManyRequests || res.StatusCode >= 500 {
			lastErr = &retryable{status: res.StatusCode, after: res.Header.Get("Retry-After"), msg: apiMessage(out, body)}
			continue
		}
		if res.StatusCode != http.StatusOK {
			return Result{}, fmt.Errorf("OpenAI %d: %s", res.StatusCode, apiMessage(out, body))
		}
		if len(out.Data) == 0 || out.Data[0].B64 == "" {
			return Result{}, errors.New("OpenAI không trả về ảnh")
		}
		png, err := base64.StdEncoding.DecodeString(out.Data[0].B64)
		if err != nil {
			return Result{}, fmt.Errorf("OpenAI trả ảnh lỗi: %w", err)
		}
		if out.Usage == nil {
			return Result{PNG: png, CostUSD: o.Estimate(r.Model, r.Quality, r.W, r.H, len(r.Images)), Estimated: true}, nil
		}
		u := out.Usage
		cost := float64(u.InputTokensDetails.ImageTokens)*rateImageIn + float64(u.InputTokensDetails.TextTokens)*rateTextIn + float64(u.OutputTokens)*rateOut
		return Result{PNG: png, CostUSD: cost}, nil
	}
	return Result{}, fmt.Errorf("OpenAI lỗi sau %d lần thử: %w", o.Retries+1, lastErr)
}

type retryable struct {
	status int
	after  string
	msg    string
}

func (e *retryable) Error() string { return fmt.Sprintf("HTTP %d: %s", e.status, e.msg) }

func backoff(attempt int, err error) time.Duration {
	var r *retryable
	if errors.As(err, &r) {
		if s, e := strconv.Atoi(r.after); e == nil && s > 0 && s <= 60 {
			return time.Duration(s) * time.Second
		}
	}
	return time.Duration(1<<attempt) * time.Second // 2s, 4s, 8s
}

func apiMessage(out openAIResponse, body []byte) string {
	if out.Error != nil && out.Error.Message != "" {
		return out.Error.Message
	}
	if len(body) > 300 {
		body = body[:300]
	}
	return string(body)
}
