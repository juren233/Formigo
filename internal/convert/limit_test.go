package convert

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/png"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
)

func TestImageLimit(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "noise.png")
	img := image.NewNRGBA(image.Rect(0, 0, 320, 240))
	rand.New(rand.NewSource(7)).Read(img.Pix)
	for i := 3; i < len(img.Pix); i += 4 {
		img.Pix[i] = 255
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(src, buf.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	for _, to := range []string{"jpg", "webp"} {
		t.Run(to, func(t *testing.T) {
			for _, tc := range []struct {
				limit      int64
				allow, ask bool
			}{{70000, false, false}, {5000, false, true}, {5000, true, true}} {
				dest := t.TempDir()
				calls := 0
				opts := Options{ImageLimit: &ImageLimit{Bytes: tc.limit, AskResize: func(_ context.Context, n int64) bool {
					calls++
					if n <= tc.limit {
						t.Fatal("unnecessary resize")
					}
					return tc.allow
				}}}
				path, err := Convert(context.Background(), src, dest, byID[to], opts, nil)
				if (calls == 1) != tc.ask || calls > 1 {
					t.Fatalf("limit %d: asked %d times, err=%v", tc.limit, calls, err)
				}
				if tc.ask && !tc.allow {
					entries, _ := os.ReadDir(dest)
					if !errors.Is(err, ErrSizeLimit) || len(entries) != 0 {
						t.Fatalf("declined: %v, %v", entries, err)
					}
					continue
				}
				if err != nil {
					t.Fatal(err)
				}
				out, err := os.ReadFile(path)
				if err != nil || int64(len(out)) > tc.limit {
					t.Fatalf("%d bytes: %v", len(out), err)
				}
				w, h, err := ImageInfo(path)
				if err != nil || w <= 0 || h <= 0 || (tc.ask && (w >= 320 || h >= 240)) || (!tc.ask && (w != 320 || h != 240)) {
					t.Fatalf("%dx%d %v", w, h, err)
				}
				t.Logf("%d bytes -> %d bytes, %dx%d", tc.limit, len(out), w, h)
			}
		})
	}
	if got, err := os.ReadFile(src); err != nil || !bytes.Equal(got, buf.Bytes()) {
		t.Fatal("original changed")
	}
}
