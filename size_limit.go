package main

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"formigo/internal/convert"
	"github.com/egoist/mygo/ui"
)

func canLimit(k convert.Kind, to string) bool {
	return k == convert.Image && (to == "jpg" || to == "webp")
}

func parseKB(text string) int64 {
	n, err := strconv.ParseUint(strings.TrimSpace(text), 10, 32)
	if err != nil || n == 0 || n > 1000000 {
		return -1
	}
	// Decimal KB also meets upload limits expressed in KiB.
	return int64(n) * 1000
}

func (a *formigo) sizeLimit() int64 {
	if a.limitSize {
		if n := parseKB(a.limitKB); n > 0 {
			return n
		}
		for _, it := range a.items {
			if it.kind == convert.Image && canLimit(it.kind, a.targetOf(it)) {
				return -1
			}
		}
	}
	return 0
}

type resizeRequest struct {
	message string
	answer  chan bool
	open    bool
}

func (a *formigo) askResize(name string, limit int64) func(context.Context, int64) bool {
	return func(ctx context.Context, size int64) bool {
		answer := make(chan bool, 1)
		message := fmt.Sprintf("「%s」在当前尺寸下，画质降至 45 仍有 %d KB，超过 %d KB。允许按比例缩小这张图片吗？原图会保留。", name, (size+999)/1000, limit/1000)
		a.update(func() {
			if ctx.Err() == nil {
				a.resizeRequests = append(a.resizeRequests, resizeRequest{message, answer, true})
			}
		})
		select {
		case ok := <-answer:
			return ok
		case <-ctx.Done():
			return false
		}
	}
}

func (a *formigo) resizeDialog(c *ui.Context) {
	if len(a.resizeRequests) == 0 {
		return
	}
	r := &a.resizeRequests[0]
	choice := ui.AlertDialog(c, &r.open, "缩小图片以符合上限？", r.message, "跳过", "缩小再试")
	if choice != -1 {
		r.answer <- choice == 1
		a.resizeRequests = a.resizeRequests[1:]
	}
}
