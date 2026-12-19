package main

import (
	"context"
	"image"
	"image/png"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"formigo/internal/convert"
)

func TestLimitPanel(t *testing.T) {
	_, files := samples(t)
	p := newPumped(t, 1040, 740)
	p.tt.Frame()
	p.a.add(files[:1])
	p.a.targets[convert.Image] = "jpg"
	p.settle(t)
	p.clickScrolled(t, "启用图片大小上限")
	p.tt.Advance(time.Second)
	if !p.a.limitSize || p.a.sizeLimit() != 500000 || !p.tt.HasText("每张上限") {
		t.Fatal(p.tt.Texts())
	}
	p.a.limitKB = "0"
	p.a.start()
	if p.a.running || p.a.items[0].status != waiting {
		t.Fatal("invalid limit accepted")
	}
	p.a.limitKB = "500"
	p.a.start()
	p.settle(t)
	it := p.a.items[0]
	if it.status != done || it.outSize <= 0 || it.outSize > 500000 {
		t.Fatalf("%+v", it)
	}
	jpg := it.out
	p.a.clear()
	p.a.add([]string{jpg})
	p.a.targets[convert.Image] = "jpg"
	p.a.start()
	if !p.a.items[0].withinLimit || p.a.items[0].out != jpg || p.a.running {
		t.Fatal("already compliant image converted")
	}
	if _, err := os.Stat(jpg); err != nil {
		t.Fatal(err)
	}
}

func TestLimitPrompt(t *testing.T) {
	p := newPumped(t, 1040, 740)
	p.tt.Frame()
	for _, button := range []string{"跳过", "缩小再试"} {
		ch := make(chan bool, 1)
		go func() { ch <- p.a.askResize("sample.jpg", 500000)(context.Background(), 650000) }()
		(<-p.ch)()
		p.tt.Frame()
		p.tt.Advance(time.Second)
		if err := p.tt.Click(button); err != nil {
			t.Fatal(err)
		}
		select {
		case ok := <-ch:
			if ok != (button == "缩小再试") {
				t.Fatal("wrong choice")
			}
		case <-time.After(time.Second):
			t.Fatal("no reply")
		}
		p.tt.Advance(time.Second)
	}
}

func TestLimitBatch(t *testing.T) {
	dir, files := samples(t)
	a := newApp()
	a.limitSize, a.limitKB = true, "5"
	a.targets[convert.Image] = "jpg"
	a.prefs.Workers = 2
	updates := make(chan func(), 100)
	a.update = func(f func()) { updates <- f }
	for _, name := range []string{"one", "two"} {
		img := image.NewNRGBA(image.Rect(0, 0, 256, 256))
		rand.New(rand.NewSource(73)).Read(img.Pix)
		path := filepath.Join(dir, name+".png")
		f, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(f, img); err != nil {
			t.Fatal(err)
		}
		if err := f.Close(); err != nil {
			t.Fatal(err)
		}
		a.add([]string{path})
	}
	a.add(files[:1])
	a.start()
	deadline := time.After(15 * time.Second)
	answers := 0
	for a.running {
		select {
		case f := <-updates:
			f()
			if len(a.resizeRequests) > 0 {
				r := a.resizeRequests[0]
				r.answer <- strings.Contains(r.message, "one.png")
				a.resizeRequests = a.resizeRequests[1:]
				answers++
			}
		case <-deadline:
			t.Fatal("batch hung")
		}
	}
	if answers != 2 || a.items[1].out != "" || !strings.Contains(a.items[1].err, "已跳过") {
		t.Fatal("wrong skip outcome", answers, a.items[1])
	}
	for _, i := range []int{0, 2} {
		it := a.items[i]
		if it.status != done || it.outSize <= 0 || it.outSize > 5000 {
			t.Fatalf("%+v", it)
		}
	}
}
