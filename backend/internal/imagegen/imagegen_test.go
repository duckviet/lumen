package imagegen

import "testing"

func TestGenSize(t *testing.T) {
	cases := []struct {
		w, h   int
		q      Quality
		gw, gh int
	}{
		{1200, 1200, Final, 1200, 1200},
		{1200, 1200, Draft, 1024, 1024},
		{2400, 700, Final, 2400, 800}, // 24:7 clamped to 3:1; render crops
		{1600, 1000, Final, 1600, 1008},
	}
	for _, c := range cases {
		if w, h := GenSize(c.w, c.h, c.q); w != c.gw || h != c.gh {
			t.Errorf("GenSize(%d,%d,%s) = %dx%d, want %dx%d", c.w, c.h, c.q, w, h, c.gw, c.gh)
		}
	}
	for _, c := range [][2]int{{2400, 700}, {800, 500}, {5000, 5000}, {300, 3000}} {
		for _, q := range []Quality{Draft, Final} {
			w, h := GenSize(c[0], c[1], q)
			if w%16 != 0 || h%16 != 0 || w*h < minArea || w*h > maxArea || max(w, h) > maxEdge || float64(w)/float64(h) > 3.05 || float64(h)/float64(w) > 3.05 {
				t.Errorf("GenSize(%v,%s) = %dx%d breaks the model limits", c, q, w, h)
			}
		}
	}
}

func TestCacheKey(t *testing.T) {
	base := CacheKey("openai", "m", "p", []string{"a"}, Draft, 1024, 1024, 1)
	if base != CacheKey("openai", "m", "p", []string{"a"}, Draft, 1024, 1024, 1) {
		t.Fatal("not stable")
	}
	for name, k := range map[string]string{
		"variant": CacheKey("openai", "m", "p", []string{"a"}, Draft, 1024, 1024, 2),
		"quality": CacheKey("openai", "m", "p", []string{"a"}, Final, 1024, 1024, 1),
		"input":   CacheKey("openai", "m", "p", []string{"b"}, Draft, 1024, 1024, 1),
		"prompt":  CacheKey("openai", "m", "q", []string{"a"}, Draft, 1024, 1024, 1),
		"model":   CacheKey("openai", "n", "p", []string{"a"}, Draft, 1024, 1024, 1),
	} {
		if k == base {
			t.Errorf("changing %s must change the key", name)
		}
	}
}
