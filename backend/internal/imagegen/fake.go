package imagegen

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"sync/atomic"
)

// Fake answers with a solid PNG; used by tests and local runs without spending money.
type Fake struct {
	Calls atomic.Int32
	Fail  error
}

func (f *Fake) Estimate(_ string, q Quality, w, h, images int) float64 {
	return (&OpenAI{}).Estimate("", q, w, h, images)
}

func (f *Fake) Generate(_ context.Context, r Request) (Result, error) {
	f.Calls.Add(1)
	if f.Fail != nil {
		return Result{}, f.Fail
	}
	img := image.NewRGBA(image.Rect(0, 0, r.W, r.H))
	for i := range img.Pix {
		img.Pix[i] = []uint8{14, 36, 61, 255}[i%4]
	}
	img.Set(0, 0, color.White)
	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return Result{PNG: buf.Bytes(), CostUSD: 0.01}, nil
}
