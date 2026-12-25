package main

import (
	"fmt"
	"strings"

	"buildbook/internal/model"
	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/style"
	"github.com/vivaui/viva/ui"
)

func (a *buildBookApp) archiveSearchHasCriteria() bool {
	return strings.TrimSpace(a.archiveSearchKeyword) != "" ||
		strings.TrimSpace(a.archiveSearchStartDate) != "" ||
		strings.TrimSpace(a.archiveSearchEndDate) != ""
}

func (a *buildBookApp) runArchiveGlobalSearch() error {
	if !a.archiveSearchHasCriteria() {
		a.archiveSearchActive = false
		a.archiveSearchOrders = nil
		a.archiveSearchSource.orders = nil
		a.archiveSearchSummary = model.SummaryDTO{}
		return nil
	}
	res, err := a.archiveSvc.SearchArchivedOrders(model.OrderFilter{
		Keyword:   strings.TrimSpace(a.archiveSearchKeyword),
		StartDate: strings.TrimSpace(a.archiveSearchStartDate),
		EndDate:   strings.TrimSpace(a.archiveSearchEndDate),
	})
	if err != nil {
		return err
	}
	a.archiveSearchActive = true
	a.archiveSearchOrders = res.Orders
	a.archiveSearchSummary = res.Summary
	a.archiveSearchSource.orders = res.Orders
	return nil
}

func (a *buildBookApp) selectedArchiveIDs() []int64 {
	var ids []int64
	for idx := range a.archiveSelection.All() {
		if idx >= 0 && idx < len(a.archives) {
			ids = append(ids, a.archives[idx].ID)
		}
	}
	return ids
}

func (a *buildBookApp) selectedArchiveBatch() *model.ArchiveDTO {
	idx := a.archivesTable.Selected()
	if idx >= 0 && idx < len(a.archives) {
		return &a.archives[idx]
	}
	if a.selectedArchiveID > 0 {
		for i := range a.archives {
			if a.archives[i].ID == a.selectedArchiveID {
				return &a.archives[i]
			}
		}
	}
	return nil
}

func (a *buildBookApp) reuseHistoricalOrderByID(orderID int64) {
	copied, err := a.orderSvc.DuplicateOrder(orderID)
	if err != nil {
		a.toaster.Show("复用历史单失败", err.Error(), ui.ToastError)
		return
	}
	a.activeTab = tabCurrent
	a.openDrawer(drawerDuplicate, &copied)
}

func (a *buildBookApp) archiveSearchTableColumns() []ui.TableColumn {
	cols := make([]ui.TableColumn, 0, 9+len(model.HardwareCategories))
	cols = append(cols,
		ui.TableColumn{Title: "所属归档批次", Width: 170},
		ui.TableColumn{Title: "日期", Width: 108},
		ui.TableColumn{Title: "业务", Width: 76},
		ui.TableColumn{Title: "客户", Width: 112},
		ui.TableColumn{Title: "操作员", Width: 76},
		ui.TableColumn{Title: "系统", Width: 126},
	)
	for _, cat := range model.HardwareCategories {
		w := float32(128)
		if cat == "硬盘" || cat == "CPU" || cat == "内存" || cat == "GPU" {
			w = 180
		}
		cols = append(cols, ui.TableColumn{Title: cat, Width: w})
	}
	cols = append(cols,
		ui.TableColumn{Title: "台数", Width: 68, Alignment: style.TableAlignRight},
		ui.TableColumn{Title: "单台金额", Width: 92, Alignment: style.TableAlignRight},
		ui.TableColumn{Title: "金额", Width: 104, Alignment: style.TableAlignRight},
	)
	return cols
}

func (a *buildBookApp) viewArchives(c ui.C) {
	theme := c.Theme()
	ui.Column(c).Fill().Pad(16).Gap(10).Children(func() {
		// 4 Cumulative KPI cards
		ui.Row(c).FillWidth().Gap(10).Children(func() {
			a.kpiCard(c, "历史归档批次数", fmt.Sprintf("%d 批", len(a.archives)), theme.Foreground)
			a.kpiCard(c, "历史累计总单数", fmt.Sprintf("%d 单", a.archiveSummary.OrderCount), theme.Foreground)
			a.kpiCard(c, "历史累计总台数", fmt.Sprintf("%d 台", a.archiveSummary.TotalMachines), theme.Foreground)
			a.kpiCard(c, "历史累计总金额", "¥ "+formatMoney(a.archiveSummary.TotalAmount), theme.Chart[1])
		})

		// Global Search & Multi-Batch Action Bar
		ui.Flow(c).
			FillWidth().
			Pad(10).
			Gap(8).
			Radius(10).
			Background(theme.Card).
			Border(1, theme.Border).
			Items(ui.Center).
			Children(func() {
				kwField := ui.TextField(c, &a.archiveSearchKeyword, "跨归档搜索", "跨全部历史归档搜索：业务/客户/操作员/系统/型号/批次名...").Width(320)
				if kwField.Submitted() {
					if err := a.runArchiveGlobalSearch(); err != nil {
						a.toaster.Show("全局搜索失败", err.Error(), ui.ToastError)
					}
				}
				ui.Text(c, "日期").FontSize(11).Muted()
				ui.TextField(c, &a.archiveSearchStartDate, "开始日期", "YYYY-MM-DD").Width(112)
				ui.Text(c, "至").FontSize(11).Muted()
				ui.TextField(c, &a.archiveSearchEndDate, "结束日期", "YYYY-MM-DD").Width(112)

				if ui.Button(c, "全局搜索").Disabled(!a.archiveSearchHasCriteria()).Clicked() {
					if err := a.runArchiveGlobalSearch(); err != nil {
						a.toaster.Show("全局搜索失败", err.Error(), ui.ToastError)
					}
				}
				if a.archiveSearchActive || a.archiveSearchHasCriteria() {
					if ui.Button(c, "返回批次列表").Ghost().Clicked() {
						a.archiveSearchKeyword = ""
						a.archiveSearchStartDate = ""
						a.archiveSearchEndDate = ""
						a.archiveSearchActive = false
						a.archiveSearchOrders = nil
						a.archiveSearchSource.orders = nil
					}
				}

				if !a.archiveSearchActive {
					selIDs := a.selectedArchiveIDs()
					if len(selIDs) > 0 {
						ui.Textf(c, "已选 %d 批", len(selIDs)).FontSize(12).Bold().Color(theme.Primary)
						if ui.Button(c, "合并财务汇报").Outline().Clicked() {
							if _, orders, err := a.archiveSvc.GetMultiArchiveOrders(selIDs); err != nil {
								a.toaster.Show("读取多批数据失败", err.Error(), ui.ToastError)
							} else {
								a.openFinanceReportModal(
									fmt.Sprintf("合并财务汇报（%d 个批次）", len(selIDs)),
									ordersToReportLikes(orders),
								)
							}
						}
						if ui.Button(c, "合并导出 Excel").Outline().Clicked() {
							if archives, orders, err := a.archiveSvc.GetMultiArchiveOrders(selIDs); err != nil {
								a.toaster.Show("读取多批数据失败", err.Error(), ui.ToastError)
							} else if len(orders) == 0 {
								a.toaster.Show("选中的归档批次中没有记录", "", ui.ToastInfo)
							} else {
								title := fmt.Sprintf("装机合并统计（%s 至 %s，共 %d 批）", orders[0].OrderDate, orders[len(orders)-1].OrderDate, len(archives))
								if len(archives) == 1 && strings.TrimSpace(archives[0].Name) != "" {
									title = archives[0].Name
								}
								a.exportOrdersToExcel(title, orders)
							}
						}
					}
					if ui.Button(c, "导入历史 Excel").Outline().Clicked() {
						a.openExcelImportPicker("archive")
					}
				}
			})

		if a.archiveSearchActive {
			a.viewArchiveSearchResults(c)
			return
		}

		// Batch list panel
		ui.Column(c).
			FillWidth().
			Height(245).
			Radius(10).
			Background(theme.Card).
			Border(1, theme.Border).
			Clip().
			Children(func() {
				// Selected batch action bar
				if selBatch := a.selectedArchiveBatch(); selBatch != nil {
					ui.Row(c).FillWidth().PadX(14).PadY(8).Gap(8).Background(theme.CardElevated).Items(ui.Center).Children(func() {
						ui.Textf(c, "当前批次：%s（%d 单 · %d 台 · ¥%s）",
							selBatch.Name, selBatch.OrderCount, selBatch.TotalMachines, formatMoney(selBatch.TotalAmount)).
							FontSize(12).Bold().Ellipsis().Grow(1)
						if ui.Button(c, "重命名").Outline().Clicked() {
							a.renameArchiveID = selBatch.ID
							a.renameArchiveName = selBatch.Name
							a.renameArchiveModalOpen = true
						}
						if ui.Button(c, "财务汇报").Outline().Clicked() {
							if detail, err := a.archiveSvc.GetArchiveOrders(selBatch.ID); err != nil {
								a.toaster.Show("读取归档明细失败", err.Error(), ui.ToastError)
							} else {
								a.openFinanceReportModal("财务汇报 · "+detail.Archive.Name, ordersToReportLikes(detail.Orders))
							}
						}
						if ui.Button(c, "重导 Excel").Outline().Clicked() {
							if detail, err := a.archiveSvc.GetArchiveOrders(selBatch.ID); err != nil {
								a.toaster.Show("读取归档明细失败", err.Error(), ui.ToastError)
							} else {
								title := detail.Archive.Name
								if strings.TrimSpace(title) == "" {
									title = fmt.Sprintf("装机统计（%s 至 %s）", detail.Archive.StartDate, detail.Archive.EndDate)
								}
								a.exportOrdersToExcel(title, detail.Orders)
							}
						}
						if ui.Button(c, "撤销归档").DestructiveOutline().Clicked() {
							a.pendingUnarchiveArchive = *selBatch
							a.unarchiveModalOpen = true
						}
					})
					ui.Divider(c).FillWidth()
				}

				if len(a.archives) == 0 {
					ui.Column(c).Grow(1).FillWidth().Justify(ui.Center).Items(ui.Center).Gap(4).Children(func() {
						ui.Text(c, "暂无历史归档记录").FontSize(14).Bold()
						ui.Text(c, "在「当前统计」点击「归档并导出 Excel」后，结算批次将永久保存在这里").FontSize(12).Muted()
					})
				} else {
					archVBar := ui.ID(c)
					archHBar := ui.ID(c)
					ui.Table(c, &a.archivesTable, ui.TableSpec{
						Source:                   &a.archivesSource,
						Checkboxes:               true,
						SelectAllLabel:           "全选归档批次",
						SelectRowLabel:           "勾选归档批次",
						Columns: []ui.TableColumn{
							{Title: "归档名称", Width: 230},
							{Title: "装机日期区间", Width: 210},
							{Title: "单数", Width: 68, Alignment: style.TableAlignRight},
							{Title: "总台数", Width: 76, Alignment: style.TableAlignRight},
							{Title: "总金额", Width: 120, Alignment: style.TableAlignRight},
							{Title: "归档时间"},
						},
						Striped:                  true,
						RowHeight:                36,
						FontSize:                 12,
						Scrollbar:                archVBar,
						HorizontalScrollbar:      archHBar,
						ScrollbarLabel:           "归档批次纵向滚动条",
						HorizontalScrollbarLabel: "归档批次横向滚动条",
						ScrollbarSize:            10,
						ScrollbarGutter:          14,
					}).Grow(1).FillWidth()

					if sel := a.archivesTable.Selected(); sel >= 0 && sel < len(a.archives) {
						if a.archives[sel].ID != a.selectedArchiveID {
							a.selectedArchiveID = a.archives[sel].ID
							if detail, err := a.archiveSvc.GetArchiveOrders(a.selectedArchiveID); err == nil {
								a.archiveDetail = detail
								a.archiveOrdersSource.orders = detail.Orders
								a.archiveOrdersSource.categories = model.HardwareCategories
							}
						}
					}
				}
			})

		// Selected archive detail orders panel
		ui.Column(c).
			Grow(1).
			FillWidth().
			Radius(10).
			Background(theme.Card).
			Border(1, theme.Border).
			Clip().
			Children(func() {
				ui.Row(c).FillWidth().PadX(14).PadY(8).Gap(8).Items(ui.Center).Children(func() {
					header := "归档明细预览"
					if a.archiveDetail.Archive.Name != "" {
						header = "归档明细：" + a.archiveDetail.Archive.Name
					}
					ui.Text(c, header).FontSize(13).Bold()
					ui.Textf(c, "（%d 单）", len(a.archiveDetail.Orders)).FontSize(12).Muted()
					ui.Spacer(c)

					ordIdx := a.archiveOrdersTable.Selected()
					if ordIdx >= 0 && ordIdx < len(a.archiveDetail.Orders) {
						o := a.archiveDetail.Orders[ordIdx]
						if ui.Button(c, "复用为新单").Outline().Clicked() {
							a.reuseHistoricalOrderByID(o.ID)
						}
						if ui.Button(c, "复制配置文本").Outline().Clicked() {
							txt := formatSingleOrderText(ordersToReportLikes([]model.OrderDTO{o})[0])
							if err := app.SetClipboardText(txt); err != nil {
								a.toaster.Show("复制失败", err.Error(), ui.ToastError)
							} else {
								a.toaster.Show("已复制配置文本", o.Customer, ui.ToastSuccess)
							}
						}
					}
				})
				ui.Divider(c).FillWidth()
				detailVBar := ui.ID(c)
				detailHBar := ui.ID(c)
				ui.Table(c, &a.archiveOrdersTable, ui.TableSpec{
					Source:                   &a.archiveOrdersSource,
					Columns:                  a.orderTableColumns(model.HardwareCategories),
					FrozenColumns:            3,
					FitHeadings:              true,
					Striped:                  true,
					RowHeight:                36,
					FontSize:                 12,
					Scrollbar:                detailVBar,
					HorizontalScrollbar:      detailHBar,
					ScrollbarLabel:           "归档明细纵向滚动条",
					HorizontalScrollbarLabel: "归档明细横向滚动条",
					ScrollbarSize:            10,
					ScrollbarGutter:          14,
				}).Grow(1).FillWidth()
			})
	})
}

func (a *buildBookApp) viewArchiveSearchResults(c ui.C) {
	theme := c.Theme()
	ui.Column(c).
		Grow(1).
		FillWidth().
		Radius(10).
		Background(theme.Card).
		Border(1, theme.Border).
		Clip().
		Children(func() {
			ui.Row(c).FillWidth().PadX(14).PadY(9).Gap(8).Background(theme.CardElevated).Items(ui.Center).Children(func() {
				ui.Textf(c, "全局检索结果：共 %d 单 · %d 台 · 合计 ¥ %s",
					a.archiveSearchSummary.OrderCount,
					a.archiveSearchSummary.TotalMachines,
					formatMoney(a.archiveSearchSummary.TotalAmount),
				).FontSize(12).Bold().Color(theme.Primary)
				ui.Spacer(c)

				if idx := a.archiveSearchTable.Selected(); idx >= 0 && idx < len(a.archiveSearchOrders) {
					o := a.archiveSearchOrders[idx]
					if ui.Button(c, "复用为新单").Outline().Clicked() {
						a.reuseHistoricalOrderByID(o.ID)
					}
					if ui.Button(c, "复制配置文本").Outline().Clicked() {
						txt := formatSingleOrderText(archivedOrdersToReportLikes([]model.ArchivedOrderDTO{o})[0])
						if err := app.SetClipboardText(txt); err != nil {
							a.toaster.Show("复制失败", err.Error(), ui.ToastError)
						} else {
							a.toaster.Show("已复制配置文本", o.Customer, ui.ToastSuccess)
						}
					}
				}
				if len(a.archiveSearchOrders) > 0 {
					if ui.Button(c, "复制搜索结果财务汇报").Outline().Clicked() {
						a.openFinanceReportModal("搜索结果财务汇报", archivedOrdersToReportLikes(a.archiveSearchOrders))
					}
				}
			})
			ui.Divider(c).FillWidth()

			if len(a.archiveSearchOrders) == 0 {
				ui.Column(c).Grow(1).FillWidth().Justify(ui.Center).Items(ui.Center).Children(func() {
					ui.Text(c, "在所有历史归档中未找到匹配的装机记录").FontSize(13).Muted()
				})
			} else {
				searchVBar := ui.ID(c)
				searchHBar := ui.ID(c)
				ui.Table(c, &a.archiveSearchTable, ui.TableSpec{
					Source:                   &a.archiveSearchSource,
					Columns:                  a.archiveSearchTableColumns(),
					FrozenColumns:            4,
					FitHeadings:              true,
					Striped:                  true,
					RowHeight:                36,
					FontSize:                 12,
					Scrollbar:                searchVBar,
					HorizontalScrollbar:      searchHBar,
					ScrollbarLabel:           "归档搜索纵向滚动条",
					HorizontalScrollbarLabel: "归档搜索横向滚动条",
					ScrollbarSize:            10,
					ScrollbarGutter:          14,
				}).Grow(1).FillWidth()
			}
		})
}

func (a *buildBookApp) viewArchiveRenameModal(c ui.C) {
	ui.Modal(c, &a.renameArchiveModalOpen, "重命名归档批次", ui.ModalSpec{
		Width: 420,
	}, func() {
		ui.Column(c).FillWidth().Gap(6).Children(func() {
			ui.Text(c, "新归档名称").FontSize(12).Bold()
			tf := ui.TextField(c, &a.renameArchiveName, "新归档名称", "请输入新的归档名称").FillWidth()
			if tf.Submitted() {
				a.saveArchiveRename()
			}
		})
	}, func() {
		if ui.Button(c, "取消").Outline().Clicked() {
			a.renameArchiveModalOpen = false
		}
		if ui.Button(c, "保存").Clicked() {
			a.saveArchiveRename()
		}
	})
}

func (a *buildBookApp) saveArchiveRename() {
	next := strings.TrimSpace(a.renameArchiveName)
	if next == "" {
		a.toaster.Show("归档名称不能为空", "", ui.ToastError)
		return
	}
	if _, err := a.archiveSvc.RenameArchive(a.renameArchiveID, next); err != nil {
		a.toaster.Show("重命名失败", err.Error(), ui.ToastError)
		return
	}
	a.renameArchiveModalOpen = false
	_ = a.reloadAll()
	a.scheduleWebDAVAutoUpload()
	a.toaster.Show("归档名称已更新", next, ui.ToastSuccess)
}

func (a *buildBookApp) viewUnarchiveModal(c ui.C) {
	msg := fmt.Sprintf("确认撤销归档「%s」？该批次内的 %d 条装机记录将退回「当前统计」。",
		a.pendingUnarchiveArchive.Name, a.pendingUnarchiveArchive.OrderCount)
	ui.Modal(c, &a.unarchiveModalOpen, "确认撤销归档？", ui.ModalSpec{
		Description: msg,
		Width:       440,
	}, nil, func() {
		if ui.Button(c, "取消").Outline().Clicked() {
			a.unarchiveModalOpen = false
		}
		if ui.Button(c, "确认撤销并退回").Destructive().Clicked() {
			name := a.pendingUnarchiveArchive.Name
			err := a.archiveSvc.UnarchiveBatch(a.pendingUnarchiveArchive.ID)
			a.unarchiveModalOpen = false
			if err != nil {
				a.toaster.Show("撤销归档失败", err.Error(), ui.ToastError)
				return
			}
			a.selectedArchiveID = 0
			_ = a.reloadAll()
			a.activeTab = tabCurrent
			a.scheduleWebDAVAutoUpload()
			a.toaster.Show("已撤销归档", fmt.Sprintf("「%s」记录已退回当前统计", name), ui.ToastSuccess)
		}
	})
}
