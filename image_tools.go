package main

import (
	"context"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"formigo/internal/convert"
	"github.com/egoist/mygo/ui"
)

type imagePreset struct {
	Target, Scale, Suffix, KB string
	Limit                     bool
	Quality                   float64
}

func (a *formigo) saveImagePreset(name string) {
	if a.prefs.Presets == nil {
		a.prefs.Presets = map[string]imagePreset{}
	}
	if a.editingPreset != "" && a.editingPreset != name {
		delete(a.prefs.Presets, a.editingPreset)
	}
	a.prefs.Presets[name] = imagePreset{a.targets[convert.Image], a.scale, a.prefs.Suffix, a.limitKB, a.limitSize, a.quality}
	a.presetName, a.editingPreset, a.selectedPreset = "", "", name
}
func (a *formigo) useImagePreset(name string) {
	v, ok := a.prefs.Presets[name]
	if !ok || a.running {
		return
	}
	a.targets[convert.Image], a.scale, a.prefs.Suffix, a.limitKB, a.limitSize, a.quality = v.Target, v.Scale, v.Suffix, v.KB, v.Limit, v.Quality
	for _, it := range a.items {
		if it.kind == convert.Image {
			it.target = ""
		}
	}
	a.retarget(func(it *item) bool { return it.kind == convert.Image })
}
func (a *formigo) presetManager(c *ui.Context, p palette) {
	group(c, p, "图片预设", func() {
		for _, key := range slices.Sorted(maps.Keys(a.prefs.Presets)) {
			row(c, p, key, func() {
				ui.Row(c.Key("preset-" + key)).Gap(6).Children(func() {
					if ui.Button(c, "套用").Disabled(a.running).Clicked() {
						a.useImagePreset(key)
					}
					if ui.Button(c, "编辑").Disabled(a.running).Clicked() {
						a.useImagePreset(key)
						a.presetName, a.editingPreset = key, key
					}
					if ui.Button(c, "删除").Clicked() {
						delete(a.prefs.Presets, key)
						if a.editingPreset == key {
							a.presetName, a.editingPreset = "", ""
						}
						a.selectedPreset = ""
					}
				})
			})
		}
		row(c, p, "名称", func() {
			ui.TextInput(c.Key("preset-name"), &a.presetName).Width(160).Placeholder("例如：报名照").Label("预设名称")
		})
		row(c, p, "画质", func() { ui.Slider(c, &a.quality, 10, 100).Width(150).Label("预设画质") })
		row(c, p, "尺寸", func() { ui.Select(c, &a.scale, scales).Width(150).Label("预设尺寸") })
		row(c, p, "文件名后缀", func() { ui.TextInput(c.Key("preset-suffix"), &a.prefs.Suffix).Width(150).Label("预设后缀") })
		row(c, p, "JPG / WebP 每张上限", func() {
			ui.Row(c).Gap(6).Children(func() {
				ui.Switch(c, &a.limitSize).Label("预设大小限制")
				if a.limitSize {
					ui.TextInput(c.Key("preset-kb"), &a.limitKB).Width(80).Label("预设上限")
					ui.Text(c, "KB").TextColor(p.muted)
				}
			})
		})
		row(c, p, "含上方默认图片格式", func() {
			name := strings.TrimSpace(a.presetName)
			_, exists := a.prefs.Presets[name]
			label := "保存预设"
			if a.editingPreset != "" {
				label = "更新预设"
			}
			if ui.Button(c, label).Disabled(name == "" || exists && name != a.editingPreset || a.limitSize && parseKB(a.limitKB) < 0).Clicked() {
				a.saveImagePreset(name)
			}
		})
	})
}

type pageIndex int

func (a *formigo) imageTools(c *ui.Context, p palette) {
	if len(a.prefs.Presets) > 0 {
		if a.selectedPreset == "" {
			a.selectedPreset = slices.Sorted(maps.Keys(a.prefs.Presets))[0]
		}
		ui.Row(c.Key("apply-preset")).Gap(6).Children(func() {
			ui.Select(c, &a.selectedPreset, slices.Sorted(maps.Keys(a.prefs.Presets))).Label("图片预设").Grow(1)
			if ui.Button(c, "套用预设").Disabled(a.running || a.selectedPreset == "").Clicked() {
				a.useImagePreset(a.selectedPreset)
			}
		})
	}
	if a.count(convert.Image) < 2 {
		a.pages = nil
		return
	}
	if len(a.pages) == 0 {
		if ui.Button(c.Key("merge"), "多图合成 PDF").Disabled(a.running).Clicked() {
			for _, it := range a.items {
				if it.kind == convert.Image {
					a.pages = append(a.pages, convert.PDFPage{Path: it.path})
				}
			}
		}
		return
	}
	ui.Column(c.Key("pages")).Gap(8).Children(func() {
		ui.Text(c, "拖动文件名调整页序").TextColor(p.muted).FontSize(12)
		var change func()
		for n, page := range a.pages {
			ui.Column(c.Key(page.Path)).Gap(4).Children(func() {
				drag := ui.Row(c).Drag(pageIndex(n)).Padding(5).Background(p.surface).Radius(6)
				drag.Children(func() {
					ui.Textf(c, "%d. %s · %d°", n+1, filepath.Base(page.Path), page.Turns*90).TextColor(p.ink).MaxLines(1)
				})
				if from, ok := ui.Drop[pageIndex](drag); ok && int(from) < len(a.pages) {
					change = func() { a.movePage(int(from), n) }
				}
				ui.Row(c).Gap(5).Children(func() {
					if ui.Button(c, "↑").Label("上移").Disabled(n == 0 || a.running).Clicked() {
						change = func() { a.movePage(n, n-1) }
					}
					if ui.Button(c, "↓").Label("下移").Disabled(n == len(a.pages)-1 || a.running).Clicked() {
						change = func() { a.movePage(n, n+1) }
					}
					if ui.Button(c, "旋转").Disabled(a.running).Clicked() {
						a.pages[n].Turns = (page.Turns + 1) % 4
					}
					if ui.Button(c, "移除").Disabled(a.running).Clicked() {
						change = func() { a.pages = slices.Delete(a.pages, n, n+1) }
					}
				})
			})
		}
		if change != nil && !a.running {
			change()
		}
		ui.Row(c).Gap(8).Children(func() {
			if ui.Button(c, "取消").Disabled(a.running).Clicked() {
				a.pages = nil
			}
			if ui.PrimaryButton(c, fmt.Sprintf("合并 %d 页", len(a.pages))).Disabled(a.running || len(a.pages) == 0).Clicked() {
				a.mergeImages()
			}
		})
	})
}

func (a *formigo) movePage(from, to int) {
	page := a.pages[from]
	a.pages = slices.Insert(slices.Delete(a.pages, from, from+1), to, page)
}
func (a *formigo) mergeImages() {
	pages := slices.Clone(a.pages)
	if a.running || len(pages) == 0 {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.running, a.cancel, a.merged, a.summary = true, cancel, "", "正在合并图片…"
	dir := a.outputDir(&item{path: pages[0].Path})
	name := "合并图片" + cleanSuffix(a.prefs.Suffix)
	go func() {
		path, err := convert.MergePictures(ctx, pages, dir, name)
		cancel()
		a.update(func() {
			a.running, a.cancel = false, nil
			if err != nil {
				a.summary = err.Error()
				if err == context.Canceled {
					a.summary = "已停止合并"
				}
				return
			}
			a.summary = fmt.Sprintf("已合并 %d 页", len(pages))
			a.merged = path
			a.pages = nil
		})
	}()
}
