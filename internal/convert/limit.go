package convert

import (
	"bytes"
	"context"
	"errors"
	"image"
	"io"
	"math"
)

// ImageLimit applies to the final still image only. AskResize runs once,
// on the worker, and may decline without producing an oversized file.
type ImageLimit struct {
	Bytes     int64
	AskResize func(context.Context, int64) bool
}

var ErrSizeLimit = errors.New("已跳过：保留原尺寸无法达到大小上限")

func encodeLimited(ctx context.Context, out io.Writer, original image.Image, to string, limit *ImageLimit) error {
	const floor = 45
	img := original
	var buf bytes.Buffer
	var best []byte
	for pass := 0; ; pass++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		if to == "jpg" {
			img = flatten(img)
		}
		try := func(q int) (bool, error) {
			if err := ctx.Err(); err != nil {
				return false, err
			}
			buf.Reset()
			if err := encodeImage(ctx, &buf, img, to, Options{Quality: q}); err != nil {
				return false, err
			}
			return int64(buf.Len()) <= limit.Bytes, nil
		}
		fits, err := try(floor)
		if err != nil {
			return err
		}
		if fits {
			best = append(best[:0], buf.Bytes()...)
			// Retain only verified candidates. WebP's 100 is a separate lossless mode.
			lo, hi := floor+1, 100
			if to == "webp" {
				ok, err := try(100)
				if err != nil {
					return err
				}
				if ok {
					_, err = out.Write(buf.Bytes())
					return err
				}
				hi = 99
			}
			for lo <= hi {
				mid := (lo + hi) / 2
				ok, err := try(mid)
				if err != nil {
					return err
				}
				if ok {
					best = append(best[:0], buf.Bytes()...)
					lo = mid + 1
				} else {
					hi = mid - 1
				}
			}
			_, err = out.Write(best)
			return err
		}
		b := img.Bounds()
		if b.Dx() == 1 && b.Dy() == 1 {
			return errors.New("上限太小，请增加每张图片的大小上限")
		}
		if pass == 0 && (limit.AskResize == nil || !limit.AskResize(ctx, int64(buf.Len()))) {
			if err := ctx.Err(); err != nil {
				return err
			}
			return ErrSizeLimit
		}
		// Always sample from the original to avoid cumulative loss.
		factor := min(0.9, math.Sqrt(float64(limit.Bytes)/float64(buf.Len()))*0.95)
		w, h := original.Bounds().Dx(), original.Bounds().Dy()
		scale := factor * min(float64(b.Dx())/float64(w), float64(b.Dy())/float64(h))
		img = resize(original, max(1, int(float64(w)*scale)), max(1, int(float64(h)*scale)))
	}
}
