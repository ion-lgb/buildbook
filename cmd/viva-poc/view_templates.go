package main

import (
	"fmt"
	"strconv"
	"strings"

	"buildbook/internal/model"
	"github.com/vivaui/viva/ui"
)

func (a *buildBookApp) openTemplateDrawer(tpl *model.TemplateDTO) {
	a.tplFormError = ""
	a.resetTplHardwareRows()
	if tpl == nil {
		a.editingTemplateID = 0
		a.tplFormName = ""
		a.tplFormDefaultUnit = "0"
		a.templateDrawerOpen = true
		return
	}
	a.editingTemplateID = tpl.ID
	a.tplFormName = tpl.Name
	a.tplFormDefaultUnit = plainMoney(tpl.DefaultUnitAmount)
	grouped := make(map[string][]*hardwareRow)
	for _, item := range tpl.Items {
		qty := max(item.Quantity, 1)
		row := &hardwareRow{
			modelName: item.ModelName,
			qtyText:   strconv.Itoa(qty),
		}
		row.combo.lastText = item.ModelName
		grouped[item.Category] = append(grouped[item.Category], row)
	}
	for _, cat := range model.HardwareCategories {
		if rows := grouped[cat]; len(rows) > 0 {
			a.tplHardwareRows[cat] = rows
		}
	}
	a.templateDrawerOpen = true
}

func (a *buildBookApp) saveTemplateForm() {
	name := strings.TrimSpace(a.tplFormName)
	if name == "" {
		a.tplFormError = "请填写模板名称"
		return
	}
	var items []model.HardwareItemInput
	for _, cat := range model.HardwareCategories {
		for _, r := range a.tplHardwareRows[cat] {
			modelName := strings.TrimSpace(r.modelName)
			if modelName == "" {
				continue
			}
			qty, err := strconv.Atoi(strings.TrimSpace(r.qtyText))
			if err != nil || qty < 1 {
				qty = 1
			}
			items = append(items, model.HardwareItemInput{
				Category:  cat,
				ModelName: modelName,
				Quantity:  qty,
			})
		}
	}
	if len(items) == 0 {
		a.tplFormError = "请至少填写一项硬件配置"
		return
	}
	unit, err := strconv.ParseFloat(strings.TrimSpace(a.tplFormDefaultUnit), 64)
	if err != nil || unit < 0 {
		unit = 0
	}

	if _, err := a.templateSvc.SaveTemplate(model.SaveTemplateReq{
		ID:                a.editingTemplateID,
		Name:              name,
		Items:             items,
		DefaultUnitAmount: unit,
	}); err != nil {
		a.tplFormError = err.Error()
		return
	}
	msg := "配置模板已创建"
	if a.editingTemplateID > 0 {
		msg = "配置模板已更新"
	}
	a.templateDrawerOpen = false
	a.tplFormError = ""
	_ = a.refreshTemplates()
	a.scheduleWebDAVAutoUpload()
	a.toaster.Show(msg, name, ui.ToastSuccess)
}

func summarizeTemplateCategories(tpl model.TemplateDTO) []struct {
	category string
	text     string
} {
	grouped := make(map[string][]model.HardwareItemDTO)
	for _, it := range tpl.Items {
		grouped[it.Category] = append(grouped[it.Category], model.HardwareItemDTO{
			Category:  it.Category,
			ModelName: it.ModelName,
			Quantity:  it.Quantity,
		})
	}
	var out []struct {
		category string
		text     string
	}
	for _, cat := range model.HardwareCategories {
		if items := grouped[cat]; len(items) > 0 {
			out = append(out, struct {
				category string
				text     string
			}{
				category: cat,
				text:     model.FormatHardwareList(items),
			})
		}
	}
	return out
}

func (a *buildBookApp) viewTemplates(c ui.C) {
	theme := c.Theme()
	ui.Column(c).Fill().Pad(16).Gap(14).Children(func() {
		ui.Row(c).FillWidth().Items(ui.Center).Children(func() {
			ui.Column(c).Gap(2).Children(func() {
				ui.Text(c, "常用配置模板").FontSize(18).Bold()
				ui.Text(c, "将高频标准机型保存为模板，在新建装机单时可一键带入全套硬件配置与默认单台金额").FontSize(12).Muted()
			})
			ui.Spacer(c)
			if ui.Button(c, "+ 新建模板").Clicked() {
				a.openTemplateDrawer(nil)
			}
		})

		ui.Scroll(c).Grow(1).FillWidth().Children(func() {
			if len(a.templates) == 0 {
				ui.Column(c).
					FillWidth().
					Height(240).
					Radius(10).
					Background(theme.Card).
					Border(1, theme.Border).
					Justify(ui.Center).
					Items(ui.Center).
					Gap(6).
					Children(func() {
						ui.Text(c, "暂无配置模板").FontSize(14).Bold()
						ui.Text(c, "点击右上角「+ 新建模板」或直接在装机单抽屉底部点击「存为模板」").FontSize(12).Muted()
					})
				return
			}

			ui.Grid(c, 320).FillWidth().Gap(12).Children(func() {
				for _, tpl := range a.templates {
					item := tpl
					c.KeyInt(int(item.ID))
					ui.Column(c).
						Pad(14).
						Gap(10).
						Radius(10).
						Background(theme.Card).
						Border(1, theme.Border).
						Children(func() {
							ui.Row(c).FillWidth().Gap(8).Items(ui.Start).Children(func() {
								ui.Wrap(c, item.Name).FontSize(14).Bold().Grow(1)
								ui.Badge(c, fmt.Sprintf("¥%s/台", plainMoney(item.DefaultUnitAmount)))
							})
							ui.Column(c).FillWidth().Gap(4).Children(func() {
								for _, row := range summarizeTemplateCategories(item) {
									ui.Row(c).FillWidth().Gap(8).Items(ui.Start).Children(func() {
										ui.Text(c, row.category).FontSize(11).Muted().Width(44).Shrink(0)
										ui.Wrap(c, row.text).FontSize(11).Grow(1)
									})
								}
							})
							ui.Divider(c).FillWidth()
							ui.Row(c).FillWidth().Gap(8).Justify(ui.End).Children(func() {
								if ui.Button(c, "编辑").Outline().Clicked() {
									a.openTemplateDrawer(&item)
								}
								if ui.Button(c, "删除").DestructiveOutline().Clicked() {
									a.pendingDeleteTemplate = item
									a.templateDeleteModalOpen = true
								}
							})
						})
				}
			})
		})
	})
}

func (a *buildBookApp) viewTemplateDrawer(c ui.C) {
	theme := c.Theme()
	title := "新建配置模板"
	if a.editingTemplateID > 0 {
		title = "编辑配置模板"
	}

	ui.Drawer(c, &a.templateDrawerOpen, title, ui.DrawerSpec{
		Side: ui.DrawerRight,
		Size: 620,
		// Viva v0.6.12's modal TrapFocus blocks hits and scroll inside non-modal ui.Popover children.
		NonModal:    true,
		Description: "配置常用标准机型硬件清单与默认单台提成金额",
	}, func() {
		ui.Scroll(c).Grow(1).FillWidth().Gap(12).Children(func() {
			if a.tplFormError != "" {
				ui.Row(c).FillWidth().Pad(10).Radius(8).Background(theme.CardElevated).Border(1, theme.Danger).Children(func() {
					ui.Text(c, a.tplFormError).FontSize(12).Color(theme.Danger)
				})
			}

			ui.Row(c).FillWidth().Gap(10).Children(func() {
				ui.Column(c).Grow(1).Gap(4).Children(func() {
					ui.Text(c, "模板名称 *").FontSize(11).Muted()
					ui.TextField(c, &a.tplFormName, "模板名称", "例如：双路 8480+ AI 推理 4U 机型").FillWidth()
				})
				ui.Column(c).Width(150).Gap(4).Children(func() {
					ui.Text(c, "默认单台金额 (¥)").FontSize(11).Muted()
					ui.TextField(c, &a.tplFormDefaultUnit, "默认单台金额", "0").FillWidth()
				})
			})

			ui.Column(c).
				FillWidth().
				Pad(12).
				Gap(10).
				Radius(10).
				Background(theme.Card).
				Border(1, theme.Border).
				Children(func() {
					ui.Text(c, "硬件配置明细").FontSize(12).Bold()
					a.renderHardwareGroupList(c, a.tplHardwareRows)
				})
		})
	}, func() {
		ui.Spacer(c)
		if ui.Button(c, "取消").Outline().Clicked() {
			a.templateDrawerOpen = false
		}
		if ui.Button(c, "保存模板").Clicked() {
			a.saveTemplateForm()
		}
	})
}

func (a *buildBookApp) viewTemplateDeleteModal(c ui.C) {
	msg := fmt.Sprintf("将删除配置模板「%s」，不影响已保存的历史装机单。", a.pendingDeleteTemplate.Name)
	ui.Modal(c, &a.templateDeleteModalOpen, "确认删除模板？", ui.ModalSpec{
		Description: msg,
		Width:       420,
	}, nil, func() {
		if ui.Button(c, "取消").Outline().Clicked() {
			a.templateDeleteModalOpen = false
		}
		if ui.Button(c, "确认删除").Destructive().Clicked() {
			name := a.pendingDeleteTemplate.Name
			err := a.templateSvc.DeleteTemplate(a.pendingDeleteTemplate.ID)
			a.templateDeleteModalOpen = false
			if err != nil {
				a.toaster.Show("删除模板失败", err.Error(), ui.ToastError)
				return
			}
			_ = a.refreshTemplates()
			a.scheduleWebDAVAutoUpload()
			a.toaster.Show("已删除配置模板", name, ui.ToastSuccess)
		}
	})
}
