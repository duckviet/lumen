// Package imagegen calls image providers and runs the generation queue.
package imagegen

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"math"
)

type Quality string

const (
	Draft Quality = "draft"
	Final Quality = "final"
)

type Input struct {
	Name, MIME string
	Bytes      []byte
}

type Request struct {
	Model   string
	Prompt  string
	Quality Quality
	W, H    int
	Images  []Input // Images[0] is edited, the rest are references; empty = generate from text
}

type Result struct {
	PNG       []byte
	CostUSD   float64
	Estimated bool // true when the provider returned no usage and CostUSD is our estimate
}

type Provider interface {
	Generate(ctx context.Context, r Request) (Result, error)
	Estimate(model string, q Quality, w, h, images int) float64
}

// Size rules of gpt-image-2.x: edges divisible by 16, aspect 1:3..3:1,
// at least 655,360 px, above 2560x1440 is experimental.
const (
	minArea = 655_360
	maxArea = 2560 * 1440
	maxEdge = 2560
)

// GenSize is the size requested from the model for an output of width×height; rendering crops
// to the exact ratio. Drafts only tune prompts, so they stay small. Ported from legacy geometry.ts.
func GenSize(width, height int, q Quality) (int, int) {
	long := 1024
	if q == Final {
		long = max(width, height)
	}
	r := math.Min(3, math.Max(1.0/3, float64(width)/float64(height)))
	edge := math.Min(maxEdge, float64(long))
	w, h := edge, edge/r
	if r < 1 {
		w, h = edge*r, edge
	}
	if w*h < minArea {
		s := math.Sqrt(minArea / (w * h))
		w, h = w*s, h*s
	}
	if w*h > maxArea {
		s := math.Sqrt(maxArea / (w * h))
		return int(math.Floor(w*s/16) * 16), int(math.Floor(h*s/16) * 16)
	}
	return int(math.Ceil(w/16) * 16), int(math.Ceil(h/16) * 16)
}

// CacheKey identifies one image: same inputs and variant number means the same paid call.
func CacheKey(provider, model, prompt string, inputHashes []string, q Quality, w, h, variant int) string {
	b, _ := json.Marshal([]any{provider, model, prompt, inputHashes, q, w, h, variant})
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}
