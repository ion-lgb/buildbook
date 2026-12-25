package main

import (
	"fmt"

	"buildbook/internal/model"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/style"
	"github.com/vivaui/viva/ui"
)

var (
	iconChevronDown = gfx.Icon{
		ViewBox: 24,
		Stroke:  2,
		Cap:     gfx.CapRound,
		Join:    gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(6, 9),
			gfx.LineTo(12, 15),
			gfx.LineTo(18, 9),
		},
	}
	iconChevronUp = gfx.Icon{
		ViewBox: 24,
		Stroke:  2,
		Cap:     gfx.CapRound,
		Join:    gfx.JoinRound,
		Commands: []gfx.PathCommand{
			gfx.MoveTo(6, 15),
			gfx.LineTo(12, 9),
			gfx.LineTo(18, 15),
		},
	}
)

// SmartComboboxState holds the open/last-text state for one free-text pinyin
// autocomplete field. Unlike ui.Combobox (strict enum) or ui/autocomplete
// (plain substring), this combines free-text editing with BuildBook's pinyin
// scoring and right-aligned usage count badges inside a Viva Popover.
type SmartComboboxState struct {
	open      bool
	lastText  string
	highlight int // 1-based index into filtered options; 0 = none
}

// SmartCombobox renders a free-text input with a vector chevron dropdown toggle
// and a live pinyin-filtered suggestion popover.
func SmartCombobox(
	c ui.C,
	state *SmartComboboxState,
	value *string,
	label, placeholder string,
	options []model.DictItemDTO,
	width float32,
) bool {
	changed := false
	theme := c.Theme()

	row := ui.Row(c).Gap(4).Items(ui.Center)
	if width > 0 {
		row.Width(width)
	} else {
		row.FillWidth()
	}

	filtered := filterDictOptions(options, *value, 10)
	if !state.open {
		state.highlight = 0
	} else if state.highlight > len(filtered) {
		state.highlight = len(filtered)
	}

	row.Children(func() {
		ui.TextField(c, value, label, placeholder).Grow(1).MinWidth(0).OnKey(func(ev gfx.KeyEvent) gfx.EventResult {
			if !state.open || ev.Release {
				return gfx.EventResult{}
			}
			switch ev.Key {
			case gfx.KeyDown:
				if len(filtered) == 0 {
					return gfx.EventResult{}
				}
				if state.highlight <= 0 || state.highlight >= len(filtered) {
					state.highlight = 1
				} else {
					state.highlight++
				}
				return gfx.EventResult{Handled: true, Repaint: true}
			case gfx.KeyUp:
				if len(filtered) == 0 {
					return gfx.EventResult{}
				}
				if state.highlight <= 1 {
					state.highlight = len(filtered)
				} else {
					state.highlight--
				}
				return gfx.EventResult{Handled: true, Repaint: true}
			case gfx.KeyEnter:
				if ev.Modifiers == 0 && state.highlight > 0 && state.highlight <= len(filtered) {
					chosen := filtered[state.highlight-1].Value
					*value = chosen
					state.lastText = chosen
					state.open = false
					state.highlight = 0
					return gfx.EventResult{Handled: true, Repaint: true}
				}
			case gfx.KeyEscape:
				state.open = false
				state.highlight = 0
				return gfx.EventResult{Handled: true, Repaint: true}
			}
			return gfx.EventResult{}
		})
		if *value != state.lastText {
			state.lastText = *value
			state.highlight = 0
			changed = true
			if len(options) > 0 {
				state.open = true
			}
			filtered = filterDictOptions(options, *value, 10)
		}

		chev := iconChevronDown
		if state.open {
			chev = iconChevronUp
		}
		if ui.Button(c, "展开"+label+"联想").Outline().Icon(chev).IconOnly().Width(30).Clicked() {
			state.open = !state.open
			state.highlight = 0
		}
	})

	if state.open && len(filtered) == 0 {
		state.open = false
		state.highlight = 0
	} else if !state.open {
		state.highlight = 0
	} else if state.highlight > len(filtered) {
		state.highlight = len(filtered)
	}

	popoverWidth := width
	if popoverWidth <= 0 {
		popoverWidth = 260
	}

	ui.Popover(c, row, &state.open, ui.PopoverSpec{
		Side:             style.PopoverBottom,
		Align:            ui.Start,
		Width:            popoverWidth,
		Padding:          4,
		Instant:          true,
		KeepOpenOnAnchor: true,
	}, func() {
		ui.Scroll(c).MaxHeight(220).Gap(2).Children(func() {
			for i, item := range filtered {
				opt := item
				itemC := c.Key(opt.Value)
				optRow := ui.Row(itemC).
					FillWidth().
					PadX(8).
					PadY(6).
					Gap(8).
					Radius(6).
					Items(ui.Center)
				if i+1 == state.highlight {
					optRow = optRow.Background(theme.Hover)
				}
				optRow = optRow.
					HitWith(ui.ID(itemC), opt.Value, gfx.HitOptions{Role: gfx.RoleOption, SkipFocus: true}).
					Hover(ui.Look{}.Background(theme.Hover))

				optRow.Children(func() {
					ui.Text(itemC, opt.Value).FontSize(12).Ellipsis().Grow(1)
					meta := "预设"
					if opt.UseCount > 0 {
						meta = fmt.Sprintf("%d次", opt.UseCount)
					} else if opt.LastUsedAt == "默认" {
						meta = "默认"
					}
					ui.Text(itemC, meta).
						FontSize(11).
						Muted().
						Mono()
				})

				if optRow.Clicked() {
					*value = opt.Value
					state.lastText = opt.Value
					state.open = false
					state.highlight = 0
					changed = true
				}
			}
		})
	})

	return changed
}
