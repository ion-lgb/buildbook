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
	open     bool
	lastText string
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

	var anchor ui.Box
	row.Children(func() {
		tf := ui.TextField(c, value, label, placeholder).Grow(1)
		anchor = tf
		if *value != state.lastText {
			state.lastText = *value
			changed = true
			if len(options) > 0 {
				state.open = true
			}
		}

		chev := iconChevronDown
		if state.open {
			chev = iconChevronUp
		}
		if ui.Button(c, "展开"+label+"联想").Outline().Icon(chev).IconOnly().Width(30).Clicked() {
			state.open = !state.open
		}
	})

	filtered := filterDictOptions(options, *value, 10)
	if state.open && len(filtered) == 0 {
		state.open = false
	}

	popoverWidth := width
	if popoverWidth <= 0 {
		popoverWidth = 280
	}

	ui.Popover(c, anchor, &state.open, ui.PopoverSpec{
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
				c.KeyInt(i)
				optBtn := ui.ButtonBase(c, opt.Value).
					FillWidth().
					PadX(8).
					PadY(6).
					Gap(8).
					Radius(6).
					Items(ui.Center).
					Hover(ui.Look{}.Background(theme.Hover))

				optBtn.Children(func() {
					ui.Text(c, opt.Value).FontSize(12).Ellipsis().Grow(1)
					ui.Text(c, fmt.Sprintf("%d次", opt.UseCount)).
						FontSize(11).
						Muted().
						Mono()
				})

				if optBtn.Clicked() {
					*value = opt.Value
					state.lastText = opt.Value
					state.open = false
					changed = true
				}
			}
		})
	})

	return changed
}
