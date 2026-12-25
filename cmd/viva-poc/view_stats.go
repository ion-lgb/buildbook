package main

import (
	"fmt"

	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/style"
	"github.com/vivaui/viva/ui"
	"github.com/vivaui/viva/ui/chart"
)

func (a *buildBookApp) kpiCard(c ui.C, label, value string, accent gfx.Color) {
	theme := c.Theme()
	ui.Column(c).
		Grow(1).
		Pad(14).
		Gap(6).
		Radius(10).
		Background(theme.Card).
		Border(1, theme.Border).
		Children(func() {
			ui.Text(c, label).FontSize(12).Muted()
			ui.Text(c, value).FontSize(22).Bold().Mono().Color(accent)
		})
}

func (a *buildBookApp) viewStats(c ui.C) {
	theme := c.Theme()
	ui.Scroll(c).Fill().Pad(16).Gap(14).Children(func() {
		// Header & Scope Switcher
		ui.Row(c).FillWidth().Items(ui.Center).Gap(10).Children(func() {
			ui.Column(c).Gap(2).Children(func() {
				ui.Text(c, "业务与客户统计看板").FontSize(18).Bold()
				ui.Text(c, "按业务员、客户、操作员汇总单数、台数、GPU 机型占比与结算金额，并展示历史周期走势").FontSize(12).Muted()
			})
			ui.Spacer(c)

			prevScope := a.statsScope
			ui.Choice(c, &a.statsScope, []string{"active", "archived", "all"}, func(s string) string {
				switch s {
				case "active":
					return "当前未归档"
				case "archived":
					return "历史已归档"
				default:
					return "全部累计"
				}
			})
			if a.statsScope != prevScope {
				_ = a.refreshStats()
			}

			if ui.Button(c, "刷新").Outline().Clicked() {
				_ = a.refreshStats()
			}
			if ui.Button(c, "复制财务汇报").Outline().Disabled(len(a.analytics.BySalesperson) == 0).Clicked() {
				rows := make([]SalespersonReportRow, len(a.analytics.BySalesperson))
				for i, r := range a.analytics.BySalesperson {
					rows[i] = SalespersonReportRow{
						Name:          r.Name,
						TotalMachines: r.TotalMachines,
						GpuMachines:   r.GpuMachines,
						TotalAmount:   r.TotalAmount,
					}
				}
				a.openFinanceReportFromStats(
					"统计看板 · 财务结算汇报",
					rows,
					a.analytics.Summary.TotalMachines,
					a.analytics.GpuMachines,
					a.analytics.Summary.TotalAmount,
				)
			}
		})

		// 4 KPI Cards
		ui.Row(c).FillWidth().Gap(12).Children(func() {
			a.kpiCard(c, "总单数", fmt.Sprintf("%d 单", a.analytics.Summary.OrderCount), theme.Foreground)
			a.kpiCard(c, "总装配台数", fmt.Sprintf("%d 台", a.analytics.Summary.TotalMachines), theme.Foreground)
			a.kpiCard(c, "含 GPU 机型台数", fmt.Sprintf("%d 台", a.analytics.GpuMachines), theme.Chart[1])
			a.kpiCard(c, "总提成金额", "¥ "+formatMoney(a.analytics.Summary.TotalAmount), theme.Primary)
		})

		// Native GPU Bar Charts side-by-side
		ui.Row(c).FillWidth().Gap(12).Children(func() {
			ui.Column(c).
				Grow(1).
				Pad(14).
				Gap(8).
				Radius(10).
				Background(theme.Card).
				Border(1, theme.Border).
				Children(func() {
					ui.Text(c, "按业务员提成金额分布").FontSize(13).Bold()
					if len(a.analytics.BySalesperson) == 0 {
						ui.Text(c, "当前范围暂无数据").FontSize(12).Muted()
					} else {
						chart.Bar(c, "按业务员提成金额", &a.salesChart).FillWidth().Height(220)
					}
				})

			ui.Column(c).
				Grow(1).
				Pad(14).
				Gap(8).
				Radius(10).
				Background(theme.Card).
				Border(1, theme.Border).
				Children(func() {
					ui.Text(c, "历史归档周期金额走势").FontSize(13).Bold()
					if len(a.analytics.Trends) == 0 {
						ui.Text(c, "暂无历史归档周期数据").FontSize(12).Muted()
					} else {
						chart.Bar(c, "历史归档周期走势", &a.trendChart).FillWidth().Height(220)
					}
				})
		})

		// Breakdown Tables side-by-side
		statCols := []ui.TableColumn{
			{Title: "名称", Width: 140},
			{Title: "单数", Width: 64, Alignment: style.TableAlignRight},
			{Title: "总台数", Width: 72, Alignment: style.TableAlignRight},
			{Title: "GPU台数", Width: 78, Alignment: style.TableAlignRight},
			{Title: "总金额", Alignment: style.TableAlignRight},
		}
		ui.Row(c).FillWidth().Gap(12).Children(func() {
			ui.Column(c).
				Grow(1).
				Pad(14).
				Gap(8).
				Radius(10).
				Background(theme.Card).
				Border(1, theme.Border).
				Children(func() {
					ui.Text(c, "按业务员汇总明细").FontSize(13).Bold()
					salesVBar := ui.ID(c)
					salesHBar := ui.ID(c)
					ui.Table(c, &a.salesTable, ui.TableSpec{
						Source:                   &a.salesSource,
						Columns:                  statCols,
						Striped:                  true,
						RowHeight:                34,
						FontSize:                 12,
						Scrollbar:                salesVBar,
						HorizontalScrollbar:      salesHBar,
						ScrollbarLabel:           "业务员汇总纵向滚动条",
						HorizontalScrollbarLabel: "业务员汇总横向滚动条",
						ScrollbarSize:            10,
						ScrollbarGutter:          14,
					}).FillWidth().Height(210)
				})

			ui.Column(c).
				Grow(1).
				Pad(14).
				Gap(8).
				Radius(10).
				Background(theme.Card).
				Border(1, theme.Border).
				Children(func() {
					ui.Text(c, "按客户汇总明细").FontSize(13).Bold()
					custVBar := ui.ID(c)
					custHBar := ui.ID(c)
					ui.Table(c, &a.customerTable, ui.TableSpec{
						Source:                   &a.customerSource,
						Columns:                  statCols,
						Striped:                  true,
						RowHeight:                34,
						FontSize:                 12,
						Scrollbar:                custVBar,
						HorizontalScrollbar:      custHBar,
						ScrollbarLabel:           "客户汇总纵向滚动条",
						HorizontalScrollbarLabel: "客户汇总横向滚动条",
						ScrollbarSize:            10,
						ScrollbarGutter:          14,
					}).FillWidth().Height(210)
				})
		})

		// Operator Breakdown Table
		ui.Column(c).
			FillWidth().
			Pad(14).
			Gap(8).
			Radius(10).
			Background(theme.Card).
			Border(1, theme.Border).
			Children(func() {
				ui.Text(c, "按操作员汇总明细").FontSize(13).Bold()
				opVBar := ui.ID(c)
				opHBar := ui.ID(c)
				ui.Table(c, &a.operatorTable, ui.TableSpec{
					Source:                   &a.operatorSource,
					Columns:                  statCols,
					Striped:                  true,
					RowHeight:                34,
					FontSize:                 12,
					Scrollbar:                opVBar,
					HorizontalScrollbar:      opHBar,
					ScrollbarLabel:           "操作员汇总纵向滚动条",
					HorizontalScrollbarLabel: "操作员汇总横向滚动条",
					ScrollbarSize:            10,
					ScrollbarGutter:          14,
				}).FillWidth().Height(190)
			})
	})
}
