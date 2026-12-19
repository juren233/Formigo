package main

import (
	"formigo/internal/convert"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestImagePresetRoundTrip(t *testing.T) {
	a := newApp()
	a.prefsPath = filepath.Join(t.TempDir(), "settings.json")
	a.targets[convert.Image] = "webp"
	a.scale = "75%"
	a.limitKB = "215"
	a.limitSize = true
	a.prefs.Suffix = "-small"
	a.saveImagePreset("网站")
	a.editingPreset = "网站"
	a.saveImagePreset("封面")
	a.persist()
	b := newApp()
	b.prefsPath = a.prefsPath
	b.load()
	b.limitKB = "999"
	b.targets[convert.Image] = "jpg"
	b.useImagePreset("封面")
	if len(b.prefs.Presets) != 1 || !b.limitSize || b.limitKB != "215" || b.targets[convert.Image] != "webp" || b.scale != "75%" || b.prefs.Suffix != "-small" {
		t.Fatal(b.prefs)
	}
}

func TestImageMergeFlow(t *testing.T) {
	dir, files := samples(t)
	other := filepath.Join(dir, "second.png")
	src, _ := os.ReadFile(files[0])
	if err := os.WriteFile(other, src, 0600); err != nil {
		t.Fatal(err)
	}
	p := newPumped(t, 1040, 760)
	p.tt.Frame()
	p.a.add([]string{files[0], other})
	p.settle(t)
	p.clickScrolled(t, "多图合成 PDF")
	p.tt.Advance(time.Second)
	if len(p.a.pages) != 2 {
		t.Fatal(p.tt.Texts())
	}
	p.a.movePage(1, 0)
	p.a.pages[0].Turns = 1
	p.a.mergeImages()
	p.settle(t)
	if p.a.merged == "" {
		t.Fatal(p.a.summary)
	}
	png, _ := convert.Lookup("png")
	out, err := convert.Convert(t.Context(), p.a.merged, dir, png, convert.Options{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	pages, err := os.ReadDir(out)
	if err != nil || len(pages) != 2 {
		t.Fatal(err, pages)
	}
	for i, f := range pages {
		w, h, err := convert.ImageInfo(filepath.Join(out, f.Name()))
		if err != nil || (i == 0 && w >= h) || (i == 1 && w <= h) {
			t.Fatal(i, w, h, err)
		}
	}
}

func TestStopOne(t *testing.T) {
	_, files := samples(t)
	a := newApp()
	updates := make(chan func(), 100)
	a.update = func(f func()) { updates <- f }
	a.prefs.Workers = 1
	a.add(files[:2])
	a.targets[convert.Image] = "webp"
	a.targets[convert.Data] = "yaml"
	a.start()
	a.items[1].cancel()
	for a.running {
		select {
		case f := <-updates:
			f()
		case <-time.After(15 * time.Second):
			t.Fatal("timed out")
		}
	}
	if a.items[0].status != done || a.items[1].status != waiting || !strings.Contains(a.summary, "完成 1 · 失败 0 · 跳过 0 · 停止 1") {
		t.Fatal(a.summary)
	}
	a.start()
	for a.running {
		(<-updates)()
	}
	if a.items[1].status != done || !strings.Contains(a.summary, "停止 0") {
		t.Fatal(a.summary)
	}
}
