package convert

import (
	"bytes"
	"context"
	"fmt"
	"image/jpeg"
	"os"

	"github.com/go-pdf/fpdf"
)

type PDFPage struct {
	Path  string
	Turns int
}

// MergePictures writes one page per image, with each page sized at 144 dpi.
func MergePictures(ctx context.Context, pages []PDFPage, dir, name string) (string, error) {
	if len(pages) == 0 {
		return "", fmt.Errorf("请选择图片")
	}
	doc := fpdf.New("P", "pt", "A4", "")
	doc.SetMargins(0, 0, 0)
	doc.SetAutoPageBreak(false, 0)
	for n, page := range pages {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		img, _, err := readImage(page.Path)
		if err != nil {
			return "", fmt.Errorf("第 %d 页：%w", n+1, err)
		}
		img = orient(img, []int{1, 6, 3, 8}[page.Turns&3])
		w, h := float64(img.Bounds().Dx())/2, float64(img.Bounds().Dy())/2
		var data bytes.Buffer
		if err := jpeg.Encode(&data, flatten(img), &jpeg.Options{Quality: 95}); err != nil {
			return "", err
		}
		doc.AddPageFormat("P", fpdf.SizeType{Wd: w, Ht: h})
		key := fmt.Sprintf("page%d", n)
		opts := fpdf.ImageOptions{ImageType: "JPG"}
		doc.RegisterImageOptionsReader(key, opts, &data)
		doc.ImageOptions(key, 0, 0, w, h, false, opts, 0, "")
		if err := doc.Error(); err != nil {
			return "", err
		}
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	path := UniquePath(dir, name, "pdf")
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if err != nil {
		return "", err
	}
	err = doc.Output(file)
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = ctx.Err()
	}
	if err != nil {
		os.Remove(path)
		return "", err
	}
	return path, nil
}
