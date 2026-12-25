package main

import (
	"fmt"
	"strings"

	"buildbook/internal/model"
	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/style"
	"github.com/vivaui/viva/ui"
)

// --- Finance Report Modal ---

func (a *buildBookApp) viewFinanceReportModal(c ui.C) {
	theme := c.Theme()
	title := a.reportTitle
	if strings.TrimSpace(title) == "" {
		title = "财务结算汇报文本"
	}

	ui.Modal(c, &a.reportModalOpen, title, ui.ModalSpec{
		Width: 520,
	}, func() {
		ui.Column(c).FillWidth().Gap(12).Children(func() {
			ui.Row(c).FillWidth().Pad(10).Radius(8).Background(theme.Muted).Border(1, theme.Border).Gap(10).Children(func() {
				ui.Column(c).Grow(1).Items(ui.Center).Gap(2).Children(func() {
					ui.Text(c, "总台数").FontSize(11).Muted()
					ui.Textf(c, "%d 台", a.reportTotalMachines).FontSize(15).Bold().Mono()
				})
				ui.Column(c).Grow(1).Items(ui.Center).Gap(2).Children(func() {
					ui.Text(c, "含 GPU 台数").FontSize(11).Muted()
					ui.Textf(c, "%d 台", a.reportGpuMachines).FontSize(15).Bold().Mono().Color(theme.Chart[1])
				})
				ui.Column(c).Grow(1).Items(ui.Center).Gap(2).Children(func() {
					ui.Text(c, "总金额").FontSize(11).Muted()
					ui.Textf(c, "¥ %s", formatMoney(a.reportTotalAmount)).FontSize(15).Bold().Mono().Color(theme.Primary)
				})
			})

			ui.Column(c).FillWidth().Gap(4).Children(func() {
				ui.Row(c).FillWidth().Items(ui.Center).Children(func() {
					ui.Text(c, "可直接编辑微调后再复制发群").FontSize(11).Muted()
					ui.Spacer(c)
					ui.Text(c, "已按业务员自动统计 GPU 台数").FontSize(11).Muted()
				})
				ui.TextArea(c, &a.reportText, "财务汇报文本", "").FillWidth().Height(220)
			})
		})
	}, func() {
		if ui.Button(c, "关闭").Outline().Clicked() {
			a.reportModalOpen = false
		}
		copyLabel := "复制到剪贴板"
		if a.reportCopied {
			copyLabel = "已复制"
		}
		if ui.Button(c, copyLabel).Clicked() {
			if err := app.SetClipboardText(a.reportText); err != nil {
				a.toaster.Show("复制失败", err.Error(), ui.ToastError)
			} else {
				a.reportCopied = true
				a.toaster.Show("财务汇报文本已复制到剪贴板", "", ui.ToastSuccess)
			}
		}
	})
}

// --- Excel Import Preview Modal ---

func (a *buildBookApp) validImportSelectedRows() []model.ExcelImportRowDTO {
	if a.importPreview == nil {
		return nil
	}
	var out []model.ExcelImportRowDTO
	for idx := range a.importSelection.All() {
		if idx >= 0 && idx < len(a.importPreview.Rows) && a.importPreview.Rows[idx].Valid {
			out = append(out, a.importPreview.Rows[idx])
		}
	}
	return out
}

func (a *buildBookApp) commitExcelImport() {
	selected := a.validImportSelectedRows()
	if len(selected) == 0 {
		a.toaster.Show("请至少勾选一条可导入的装机单", "", ui.ToastError)
		return
	}
	if a.importTargetMode == "archive" && strings.TrimSpace(a.importArchiveName) == "" {
		a.toaster.Show("请填写归档批次名称", "", ui.ToastError)
		return
	}

	orders := make([]model.SaveOrderReq, len(selected))
	for i, r := range selected {
		orders[i] = model.SaveOrderReq{
			OrderDate:     r.OrderDate,
			Salesperson:   r.Salesperson,
			Customer:      r.Customer,
			Operator:      r.Operator,
			System:        r.System,
			MachineQty:    r.MachineQty,
			UnitAmount:    r.UnitAmount,
			HardwareItems: r.HardwareItems,
		}
	}

	_, _ = a.store.AutoBackup("before-import", 15)

	res, err := a.importSvc.CommitExcelImport(model.ExcelImportReq{
		Orders:      orders,
		TargetMode:  a.importTargetMode,
		ArchiveName: strings.TrimSpace(a.importArchiveName),
	})
	if err != nil {
		a.toaster.Show("导入 Excel 失败", err.Error(), ui.ToastError)
		return
	}

	a.importModalOpen = false
	a.importPreview = nil
	a.importSelection.Clear()
	_ = a.reloadAll()
	a.scheduleWebDAVAutoUpload()
	if res.Archive != nil {
		a.toaster.Show("导入成功并生成归档", fmt.Sprintf("「%s」共 %d 单", res.Archive.Name, res.ImportedCount), ui.ToastSuccess)
	} else {
		a.toaster.Show("导入到当前统计成功", fmt.Sprintf("共 %d 单 · %d 台", res.ImportedCount, res.TotalMachines), ui.ToastSuccess)
	}
}

func (a *buildBookApp) viewExcelImportModal(c ui.C) {
	if a.importPreview == nil {
		a.importModalOpen = false
		return
	}
	theme := c.Theme()
	prev := a.importPreview

	// Strip invalid row indices if user clicked select-all checkbox.
	var toRemove []int
	for idx := range a.importSelection.All() {
		if idx < 0 || idx >= len(prev.Rows) || !prev.Rows[idx].Valid {
			toRemove = append(toRemove, idx)
		}
	}
	for _, idx := range toRemove {
		a.importSelection.Remove(idx)
	}

	selected := a.validImportSelectedRows()
	var selMachines int
	var selAmount float64
	for _, r := range selected {
		selMachines += r.MachineQty
		selAmount = model.RoundMoney(selAmount + r.TotalAmount)
	}

	ui.Modal(c, &a.importModalOpen, "导入 Excel 装机统计预览", ui.ModalSpec{
		Description: fmt.Sprintf("文件：%s · 工作表：%s", prev.FileName, prev.SheetName),
		Width:       1040,
		Height:      640,
	}, func() {
		ui.Column(c).Fill().Gap(10).Children(func() {
			// Summary & target mode bar
			ui.Flow(c).FillWidth().Pad(10).Gap(10).Radius(8).Background(theme.Muted).Border(1, theme.Border).Items(ui.Center).Children(func() {
				ui.Badge(c, fmt.Sprintf("解析 %d 行", prev.TotalRows))
				ui.Badge(c, fmt.Sprintf("可导入 %d 行", prev.ValidCount))
				if prev.ErrorCount > 0 {
					ui.Badge(c, fmt.Sprintf("异常跳过 %d 行", prev.ErrorCount))
				}
				ui.Textf(c, "已勾选：%d 单 · %d 台 · ¥ %s", len(selected), selMachines, formatMoney(selAmount)).
					FontSize(12).Bold().Color(theme.Primary)

				ui.Choice(c, &a.importTargetMode, []string{"active", "archive"}, func(m string) string {
					if m == "archive" {
						return "直接生成历史归档"
					}
					return "导入到当前统计"
				})
				if a.importTargetMode == "archive" {
					ui.TextField(c, &a.importArchiveName, "归档批次名称", "输入归档批次名称").Width(240)
				}
				if ui.Button(c, "重新选择文件").Outline().Clicked() {
					a.openExcelImportPicker(a.importTargetMode)
				}
			})

			// Preview table
			ui.Column(c).Grow(1).FillWidth().Radius(8).Background(theme.Card).Border(1, theme.Border).Clip().Children(func() {
				impVBar := ui.ID(c)
				impHBar := ui.ID(c)
				ui.Table(c, &a.importTable, ui.TableSpec{
					Source:         &a.importSource,
					Checkboxes:     true,
					SelectAllLabel: "全选可导入行",
					SelectRowLabel: "勾选导入行",
					Columns: []ui.TableColumn{
						{Title: "行号", Width: 56},
						{Title: "日期", Width: 102},
						{Title: "业务", Width: 76},
						{Title: "客户", Width: 108},
						{Title: "操作员", Width: 72},
						{Title: "系统", Width: 110},
						{Title: "硬件配置摘要", Width: 280},
						{Title: "台数", Width: 56, Alignment: style.TableAlignRight},
						{Title: "单台金额", Width: 84, Alignment: style.TableAlignRight},
						{Title: "金额", Width: 92, Alignment: style.TableAlignRight},
						{Title: "校验状态", Width: 180},
					},
					FitHeadings:              true,
					Striped:                  true,
					RowHeight:                36,
					FontSize:                 12,
					Scrollbar:                impVBar,
					HorizontalScrollbar:      impHBar,
					ScrollbarLabel:           "导入预览纵向滚动条",
					HorizontalScrollbarLabel: "导入预览横向滚动条",
					ScrollbarSize:            10,
					ScrollbarGutter:          14,
				}).Grow(1).FillWidth()
			})

			ui.Text(c, "导入前会自动在 backups/ 创建数据库安全快照，并同步将业务、客户与硬件型号沉淀至联想词库。").FontSize(11).Muted()
		})
	}, func() {
		if ui.Button(c, "取消").Outline().Clicked() {
			a.importModalOpen = false
		}
		if ui.Button(c, fmt.Sprintf("确认导入 (%d 单)", len(selected))).Disabled(len(selected) == 0).Clicked() {
			a.commitExcelImport()
		}
	})
}
