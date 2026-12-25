package main

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"buildbook/internal/model"
	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/ui"
)

type quickStatPill struct {
	name     string
	machines int
	amount   float64
}

func (a *buildBookApp) computeQuickGroupStats() (sales, customers, operators []quickStatPill) {
	bySales := make(map[string]*quickStatPill)
	byCust := make(map[string]*quickStatPill)
	byOp := make(map[string]*quickStatPill)

	for _, o := range a.orders {
		sp := strings.TrimSpace(o.Salesperson)
		if sp == "" {
			sp = "未填写"
		}
		if e, ok := bySales[sp]; ok {
			e.machines += o.MachineQty
			e.amount = model.RoundMoney(e.amount + o.TotalAmount)
		} else {
			bySales[sp] = &quickStatPill{name: sp, machines: o.MachineQty, amount: model.RoundMoney(o.TotalAmount)}
		}

		cust := strings.TrimSpace(o.Customer)
		if cust == "" {
			cust = "未填写"
		}
		if e, ok := byCust[cust]; ok {
			e.machines += o.MachineQty
			e.amount = model.RoundMoney(e.amount + o.TotalAmount)
		} else {
			byCust[cust] = &quickStatPill{name: cust, machines: o.MachineQty, amount: model.RoundMoney(o.TotalAmount)}
		}

		op := strings.TrimSpace(o.Operator)
		if op == "" {
			op = "未填写"
		}
		if e, ok := byOp[op]; ok {
			e.machines += o.MachineQty
			e.amount = model.RoundMoney(e.amount + o.TotalAmount)
		} else {
			byOp[op] = &quickStatPill{name: op, machines: o.MachineQty, amount: model.RoundMoney(o.TotalAmount)}
		}
	}

	sales = make([]quickStatPill, 0, len(bySales))
	for _, v := range bySales {
		sales = append(sales, *v)
	}
	sort.Slice(sales, func(i, j int) bool { return sales[i].amount > sales[j].amount })

	customers = make([]quickStatPill, 0, len(byCust))
	for _, v := range byCust {
		customers = append(customers, *v)
	}
	sort.Slice(customers, func(i, j int) bool { return customers[i].amount > customers[j].amount })

	operators = make([]quickStatPill, 0, len(byOp))
	for _, v := range byOp {
		operators = append(operators, *v)
	}
	sort.Slice(operators, func(i, j int) bool { return operators[i].amount > operators[j].amount })
	return sales, customers, operators
}

func (a *buildBookApp) selectedOrder() *model.OrderDTO {
	idx := a.ordersTable.Selected()
	if idx >= 0 && idx < len(a.sortedOrders) {
		return &a.sortedOrders[idx]
	}
	return nil
}

func (a *buildBookApp) selectedOrders() []model.OrderDTO {
	var out []model.OrderDTO
	for rowIdx := range a.orderSelection.All() {
		if rowIdx >= 0 && rowIdx < len(a.sortedOrders) {
			out = append(out, a.sortedOrders[rowIdx])
		}
	}
	return out
}

func (a *buildBookApp) selectedOrderIDs() []int64 {
	var ids []int64
	for rowIdx := range a.orderSelection.All() {
		if rowIdx >= 0 && rowIdx < len(a.sortedOrders) {
			ids = append(ids, a.sortedOrders[rowIdx].ID)
		}
	}
	return ids
}

func (a *buildBookApp) viewCurrentOrders(c ui.C) {
	theme := c.Theme()
	cats := a.visibleCategories()
	cols := a.orderTableColumns(cats)
	hasFilter := a.hasActiveFilter()

	ui.Column(c).Fill().Pad(16).Gap(10).Children(func() {
		// Top Summary KPI Cards + Primary Actions
		ui.Row(c).FillWidth().Gap(12).Items(ui.Center).Children(func() {
			countLbl := "当前总单数"
			machLbl := "当前总台数"
			amtLbl := "当前总金额"
			if hasFilter {
				countLbl = "筛选单数"
				machLbl = "筛选台数"
				amtLbl = "筛选总金额"
			}
			ui.Row(c).Gap(10).Children(func() {
				ui.Column(c).MinWidth(120).PadX(14).PadY(9).Gap(2).Radius(10).Background(theme.Card).Border(1, theme.Border).Children(func() {
					ui.Text(c, countLbl).FontSize(11).Muted()
					ui.Textf(c, "%d 单", a.orderSummary.OrderCount).FontSize(18).Bold().Mono()
				})
				ui.Column(c).MinWidth(120).PadX(14).PadY(9).Gap(2).Radius(10).Background(theme.Card).Border(1, theme.Border).Children(func() {
					ui.Text(c, machLbl).FontSize(11).Muted()
					ui.Textf(c, "%d 台", a.orderSummary.TotalMachines).FontSize(18).Bold().Mono()
				})
				ui.Column(c).MinWidth(155).PadX(14).PadY(9).Gap(2).Radius(10).Background(theme.Selection).Border(1, theme.Border).Children(func() {
					ui.Text(c, amtLbl).FontSize(11).Color(theme.Primary)
					ui.Textf(c, "¥ %s", formatMoney(a.orderSummary.TotalAmount)).FontSize(18).Bold().Mono().Color(theme.Primary)
				})
			})
			ui.Spacer(c)

			ui.Flow(c).Gap(8).Items(ui.Center).Children(func() {
				if ui.Button(c, "财务汇报").Outline().Disabled(len(a.sortedOrders) == 0).Clicked() {
					a.openFinanceReportModal("当前统计 · 财务结算汇报", ordersToReportLikes(a.sortedOrders))
				}
				if ui.Button(c, "导入 Excel").Outline().Clicked() {
					a.openExcelImportPicker("active")
				}
				if ui.Button(c, "仅导出 Excel").Outline().Disabled(len(a.sortedOrders) == 0).Clicked() {
					orders, err := a.orderSvc.ListActiveOrdersForExport(a.currentOrderFilter())
					if err != nil {
						a.toaster.Show("查询待导出记录失败", err.Error(), ui.ToastError)
					} else if len(orders) == 0 {
						a.toaster.Show("无可导出记录", "当前筛选结果为空", ui.ToastInfo)
					} else {
						title := fmt.Sprintf("装机统计（%s 至 %s）", orders[0].OrderDate, orders[len(orders)-1].OrderDate)
						a.exportOrdersToExcel(title, orders)
					}
				}
				if ui.Button(c, "归档并导出 Excel").Outline().Disabled(a.totalActiveCount == 0).Clicked() {
					a.openArchiveDialogAll()
				}
				if ui.Button(c, "+ 新建装机单").Clicked() {
					a.openDrawer(drawerCreate, nil)
				}
			})
		})

		// Filter Bar
		ui.Flow(c).
			FillWidth().
			Pad(10).
			Gap(8).
			Radius(10).
			Background(theme.Card).
			Border(1, theme.Border).
			Items(ui.Center).
			Children(func() {
				ui.TextField(c, &a.filterKeyword, "关键字搜索", "搜索业务/客户/操作员/系统/型号...").Width(220)
				ui.TextField(c, &a.filterSalesperson, "业务员筛选", "业务员").Width(92)
				ui.TextField(c, &a.filterCustomer, "客户筛选", "客户").Width(108)
				ui.TextField(c, &a.filterOperator, "操作员筛选", "操作员").Width(92)
				ui.TextField(c, &a.filterSystem, "系统筛选", "系统").Width(104)
				ui.Text(c, "日期").FontSize(11).Muted()
				ui.TextField(c, &a.filterStartDate, "开始日期", "YYYY-MM-DD").Width(112)
				ui.Text(c, "至").FontSize(11).Muted()
				ui.TextField(c, &a.filterEndDate, "结束日期", "YYYY-MM-DD").Width(112)

				if a.currentFilterKey() != a.lastFilterKey {
					if err := a.refreshOrders(); err != nil {
						a.toaster.Show("筛选查询失败", err.Error(), ui.ToastError)
					}
				}

				emptyBtnLabel := "隐藏空列"
				if a.hideEmptyCols {
					hidden := len(model.HardwareCategories) - len(cats)
					if hidden > 0 {
						emptyBtnLabel = fmt.Sprintf("已隐藏 %d 空列", hidden)
					} else {
						emptyBtnLabel = "显示全部列"
					}
				}
				emptyBtn := ui.Button(c, emptyBtnLabel).Outline()
				if emptyBtn.Clicked() {
					a.hideEmptyCols = !a.hideEmptyCols
					a.rebuildOrderTableData()
				}

				qsLabel := "快速汇总"
				if a.showQuickSummary {
					qsLabel = "收起汇总"
				}
				if ui.Button(c, qsLabel).Outline().Clicked() {
					a.showQuickSummary = !a.showQuickSummary
				}

				if hasFilter {
					if ui.Button(c, "重置筛选").Ghost().Clicked() {
						a.filterKeyword = ""
						a.filterSalesperson = ""
						a.filterCustomer = ""
						a.filterOperator = ""
						a.filterSystem = ""
						a.filterStartDate = ""
						a.filterEndDate = ""
						_ = a.refreshOrders()
					}
				}
			})

		// Collapsible Quick Summary Strip
		if a.showQuickSummary && len(a.orders) > 0 {
			salesPills, custPills, opPills := a.computeQuickGroupStats()
			ui.Column(c).
				FillWidth().
				PadX(12).
				PadY(8).
				Gap(6).
				Radius(10).
				Background(theme.Card).
				Border(1, theme.Border).
				Children(func() {
					ui.Flow(c).FillWidth().Gap(6).Items(ui.Center).Children(func() {
						ui.Text(c, "按业务：").FontSize(11).Bold().Muted()
						for _, sp := range salesPills {
							p := sp
							c.Key("sp:" + p.name)
							label := fmt.Sprintf("%s · %d台 · ¥%s", p.name, p.machines, formatMoney(p.amount))
							btn := ui.Button(c, label)
							if strings.TrimSpace(a.filterSalesperson) == p.name {
								btn.Tooltip("点击取消按此业务筛选")
							} else {
								btn.Outline()
							}
							if btn.Clicked() {
								if strings.TrimSpace(a.filterSalesperson) == p.name {
									a.filterSalesperson = ""
								} else {
									a.filterSalesperson = p.name
								}
								_ = a.refreshOrders()
							}
						}
					})
					ui.Flow(c).FillWidth().Gap(6).Items(ui.Center).Children(func() {
						ui.Text(c, "按客户：").FontSize(11).Bold().Muted()
						for _, cust := range custPills {
							p := cust
							c.Key("cu:" + p.name)
							label := fmt.Sprintf("%s · %d台 · ¥%s", p.name, p.machines, formatMoney(p.amount))
							btn := ui.Button(c, label)
							if strings.TrimSpace(a.filterCustomer) == p.name {
								btn.Tooltip("点击取消按此客户筛选")
							} else {
								btn.Outline()
							}
							if btn.Clicked() {
								if strings.TrimSpace(a.filterCustomer) == p.name {
									a.filterCustomer = ""
								} else {
									a.filterCustomer = p.name
								}
								_ = a.refreshOrders()
							}
						}
					})
					ui.Flow(c).FillWidth().Gap(6).Items(ui.Center).Children(func() {
						ui.Text(c, "按操作员：").FontSize(11).Bold().Muted()
						for _, op := range opPills {
							p := op
							c.Key("op:" + p.name)
							label := fmt.Sprintf("%s · %d台 · ¥%s", p.name, p.machines, formatMoney(p.amount))
							btn := ui.Button(c, label)
							if strings.TrimSpace(a.filterOperator) == p.name {
								btn.Tooltip("点击取消按此操作员筛选")
							} else {
								btn.Outline()
							}
							if btn.Clicked() {
								if strings.TrimSpace(a.filterOperator) == p.name {
									a.filterOperator = ""
								} else {
									a.filterOperator = p.name
								}
								_ = a.refreshOrders()
							}
						}
					})
				})
		}

		// Selected row / Batch Action Strip
		selOrders := a.selectedOrders()
		selOrder := a.selectedOrder()
		if len(selOrders) > 0 || selOrder != nil {
			ui.Row(c).
				FillWidth().
				PadX(12).
				PadY(8).
				Gap(8).
				Radius(8).
				Background(theme.Card).
				Border(1, theme.Border).
				Items(ui.Center).
				Children(func() {
					if len(selOrders) > 0 {
						var machines int
						var amount float64
						for _, o := range selOrders {
							machines += o.MachineQty
							amount = model.RoundMoney(amount + o.TotalAmount)
						}
						ui.Textf(c, "已选 %d 单 · %d 台 · ¥ %s", len(selOrders), machines, formatMoney(amount)).
							FontSize(12).Bold().Color(theme.Primary)
						ui.Spacer(c)
						if ui.Button(c, "归档并导出已选").Outline().Clicked() {
							a.openArchiveDialogSelected(selOrders)
						}
						if ui.Button(c, "仅导出已选 Excel").Outline().Clicked() {
							ids := a.selectedOrderIDs()
							if list, err := a.orderSvc.ListActiveOrdersByIDsForExport(ids); err != nil {
								a.toaster.Show("查询已选记录失败", err.Error(), ui.ToastError)
							} else {
								title := fmt.Sprintf("装机统计（%s 至 %s，共 %d 单）", list[0].OrderDate, list[len(list)-1].OrderDate, len(list))
								a.exportOrdersToExcel(title, list)
							}
						}
						if ui.Button(c, "已选财务汇报").Outline().Clicked() {
							a.openFinanceReportModal(fmt.Sprintf("已选 %d 单 · 财务汇报", len(selOrders)), ordersToReportLikes(selOrders))
						}
						if ui.Button(c, "批量删除").DestructiveOutline().Clicked() {
							a.deleteBatchMode = true
							a.pendingDeleteMsg = fmt.Sprintf("确认永久删除已勾选的 %d 条装机单？删除后不可恢复。", len(selOrders))
							a.deleteModalOpen = true
						}
						if ui.Button(c, "取消选择").Ghost().Clicked() {
							a.orderSelection.Clear()
						}
					} else if selOrder != nil {
						ui.Textf(c, "当前选中：%s · %s · %s（%d台 / ¥%s）",
							selOrder.OrderDate, selOrder.Salesperson, selOrder.Customer,
							selOrder.MachineQty, formatMoney(selOrder.TotalAmount),
						).FontSize(12).Ellipsis().Grow(1)

						if ui.Button(c, "编辑").Outline().Clicked() {
							a.openDrawer(drawerEdit, selOrder)
						}
						if ui.Button(c, "复制为新单").Outline().Clicked() {
							if copied, err := a.orderSvc.DuplicateOrder(selOrder.ID); err != nil {
								a.toaster.Show("复制失败", err.Error(), ui.ToastError)
							} else {
								a.openDrawer(drawerDuplicate, &copied)
							}
						}
						if ui.Button(c, "复制配置").Outline().Clicked() {
							txt := formatSingleOrderText(ordersToReportLikes([]model.OrderDTO{*selOrder})[0])
							if err := app.SetClipboardText(txt); err != nil {
								a.toaster.Show("复制失败", err.Error(), ui.ToastError)
							} else {
								a.toaster.Show("已复制配置文本到剪贴板", selOrder.Customer, ui.ToastSuccess)
							}
						}
						if ui.Button(c, "删除").DestructiveOutline().Clicked() {
							a.deleteBatchMode = false
							a.pendingDeleteID = selOrder.ID
							a.pendingDeleteMsg = fmt.Sprintf("确认删除 %s · %s · %s（%d台，¥%s）？",
								selOrder.OrderDate, selOrder.Salesperson, selOrder.Customer,
								selOrder.MachineQty, formatMoney(selOrder.TotalAmount))
							a.deleteModalOpen = true
						}
					}
				})
		}

		// 16-column Data Table Container
		ui.Column(c).
			Grow(1).
			FillWidth().
			Radius(10).
			Background(theme.Card).
			Border(1, theme.Border).
			Clip().
			Children(func() {
				if len(a.sortedOrders) == 0 {
					ui.Column(c).Grow(1).FillWidth().Justify(ui.Center).Items(ui.Center).Gap(6).Children(func() {
						msg := "当前统计周期暂无装机记录"
						if hasFilter {
							msg = "没有符合筛选条件的装机单"
						}
						ui.Text(c, msg).FontSize(14).Bold()
						ui.Text(c, "点击右上角「+ 新建装机单」或按 ⌘/Ctrl+N 开始录入").FontSize(12).Muted()
					})
				} else {
					vbarID := ui.ID(c)
					hbarID := ui.ID(c)
					tbl := ui.Table(c, &a.ordersTable, ui.TableSpec{
						Source:                   &a.ordersSource,
						Columns:                  cols,
						Checkboxes:               true,
						SelectAllLabel:           "全选装机单",
						SelectRowLabel:           "勾选装机单",
						FrozenColumns:            3,
						FitHeadings:              true,
						Striped:                  true,
						RowHeight:                38,
						FontSize:                 12,
						Scrollbar:                vbarID,
						HorizontalScrollbar:      hbarID,
						ScrollbarLabel:           "装机单纵向滚动条",
						HorizontalScrollbarLabel: "装机单横向滚动条",
						ScrollbarSize:            10,
						ScrollbarGutter:          14,
					}).Grow(1).FillWidth()

					if colIdx, ok := tbl.HeaderClicked(); ok {
						a.ordersTable.SortBy(colIdx)
						a.rebuildOrderTableData()
					}
					if tbl.DoubleClicked() {
						if o := a.selectedOrder(); o != nil {
							a.openDrawer(drawerEdit, o)
						}
					}
				}

				ui.Divider(c).FillWidth()
				ui.Row(c).
					FillWidth().
					PadX(14).
					PadY(10).
					Gap(16).
					Background(theme.CardElevated).
					Items(ui.Center).
					Children(func() {
						ui.Textf(c, "合计（共 %d 单）", a.orderSummary.OrderCount).FontSize(12).Bold()
						ui.Spacer(c)
						ui.Textf(c, "总台数：%d 台", a.orderSummary.TotalMachines).FontSize(12).Bold().Mono()
						ui.Textf(c, "总提成：¥ %s", formatMoney(a.orderSummary.TotalAmount)).
							FontSize(13).Bold().Mono().Color(theme.Primary)
					})
			})
	})
}

// --- Order Drawer ---

func (a *buildBookApp) openDrawer(mode drawerMode, order *model.OrderDTO) {
	a.drawerMode = mode
	a.formError = ""
	a.salespersonCombo = SmartComboboxState{}
	a.customerCombo = SmartComboboxState{}
	a.operatorCombo = SmartComboboxState{}
	a.systemCombo = SmartComboboxState{}
	a.selectedTemplateIdx = 0
	a.lastTemplateIdx = 0
	a.showSaveTemplateBox = false
	a.newTemplateName = ""
	a.showTextParser = false
	a.rawPasteText = ""
	a.editingPresets = false
	a.newPresetInput = ""
	a.editingOperators = false
	a.newOperatorInput = ""
	a.editingSystems = false
	a.newSystemInput = ""
	a.resetHardwareRows()

	if order == nil {
		a.editingOrderID = 0
		a.formOrderDate = todayString()
		a.formSalesperson = ""
		a.formCustomer = ""
		a.formOperator = a.defaultOperator
		a.formSystem = ""
		a.operatorCombo.lastText = a.formOperator
		a.systemCombo.lastText = ""
		a.formMachineQty = "1"
		a.formUnitAmount = "0"
		a.drawerOpen = true
		return
	}

	if mode == drawerEdit {
		a.editingOrderID = order.ID
		a.formOrderDate = order.OrderDate
	} else {
		a.editingOrderID = 0
		a.formOrderDate = todayString()
	}
	a.formSalesperson = order.Salesperson
	a.formCustomer = order.Customer
	a.formOperator = order.Operator
	if mode == drawerDuplicate && strings.TrimSpace(a.formOperator) == "" {
		a.formOperator = a.defaultOperator
	}
	a.formSystem = order.System
	a.formMachineQty = strconv.Itoa(max(order.MachineQty, 1))
	a.formUnitAmount = strings.ReplaceAll(formatMoney(order.UnitAmount), ",", "")
	a.salespersonCombo.lastText = a.formSalesperson
	a.customerCombo.lastText = a.formCustomer
	a.operatorCombo.lastText = a.formOperator
	a.systemCombo.lastText = a.formSystem

	grouped := make(map[string][]*hardwareRow)
	for _, item := range order.HardwareItems {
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
			a.hardwareRows[cat] = rows
		}
	}
	a.drawerOpen = true
}

func (a *buildBookApp) parsedFormTotal() (int, float64, float64) {
	qty, err := strconv.Atoi(strings.TrimSpace(a.formMachineQty))
	if err != nil || qty < 0 {
		qty = 0
	}
	unit, err := strconv.ParseFloat(strings.TrimSpace(a.formUnitAmount), 64)
	if err != nil || unit < 0 {
		unit = 0
	}
	return qty, unit, model.RoundMoney(float64(qty) * unit)
}

func (a *buildBookApp) collectOrderHardwareInputs() []model.HardwareItemInput {
	var items []model.HardwareItemInput
	for _, cat := range model.HardwareCategories {
		for _, r := range a.hardwareRows[cat] {
			name := strings.TrimSpace(r.modelName)
			if name == "" {
				continue
			}
			itemQty, err := strconv.Atoi(strings.TrimSpace(r.qtyText))
			if err != nil || itemQty < 1 {
				itemQty = 1
			}
			items = append(items, model.HardwareItemInput{
				Category:  cat,
				ModelName: name,
				Quantity:  itemQty,
			})
		}
	}
	return items
}

func (a *buildBookApp) applyTemplateToOrderForm(tpl model.TemplateDTO) {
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
			a.hardwareRows[cat] = rows
		} else {
			a.hardwareRows[cat] = []*hardwareRow{{qtyText: "1"}}
		}
	}
	if tpl.DefaultUnitAmount > 0 {
		a.formUnitAmount = strings.ReplaceAll(formatMoney(tpl.DefaultUnitAmount), ",", "")
	}
	a.toaster.Show("已导入模板", tpl.Name, ui.ToastInfo)
}

func (a *buildBookApp) applyParsedConfig(p ParsedOrderConfig) {
	if !p.HasContent() {
		a.toaster.Show("未识别到内容", "没有可填入的字段或硬件配置", ui.ToastInfo)
		return
	}
	if p.OrderDate != "" {
		a.formOrderDate = p.OrderDate
	}
	if p.Salesperson != "" {
		a.formSalesperson = p.Salesperson
		a.salespersonCombo.lastText = p.Salesperson
	}
	if p.Customer != "" {
		a.formCustomer = p.Customer
		a.customerCombo.lastText = p.Customer
	}
	if p.HasMachineQty {
		a.formMachineQty = strconv.Itoa(p.MachineQty)
	}
	if p.HasUnitAmount {
		a.formUnitAmount = strings.ReplaceAll(formatMoney(p.UnitAmount), ",", "")
	}
	if len(p.HardwareItems) > 0 {
		nextRows := make(map[string][]*hardwareRow, len(model.HardwareCategories))
		if !a.replaceHardwareOnParse {
			for _, cat := range model.HardwareCategories {
				for _, r := range a.hardwareRows[cat] {
					if strings.TrimSpace(r.modelName) != "" {
						nextRows[cat] = append(nextRows[cat], r)
					}
				}
			}
		}
		for _, item := range p.HardwareItems {
			qty := max(item.Quantity, 1)
			r := &hardwareRow{
				modelName: item.ModelName,
				qtyText:   strconv.Itoa(qty),
			}
			r.combo.lastText = item.ModelName
			nextRows[item.Category] = append(nextRows[item.Category], r)
		}
		for _, cat := range model.HardwareCategories {
			if len(nextRows[cat]) == 0 {
				a.hardwareRows[cat] = []*hardwareRow{{qtyText: "1"}}
			} else {
				a.hardwareRows[cat] = nextRows[cat]
			}
		}
	}
	a.showTextParser = false
	a.toaster.Show("已填入识别结果", fmt.Sprintf("共 %d 项硬件", len(p.HardwareItems)), ui.ToastSuccess)
}

func (a *buildBookApp) submitOrderForm(continueNext bool) {
	if strings.TrimSpace(a.formOrderDate) == "" {
		a.formError = "请填写装机日期"
		return
	}
	if strings.TrimSpace(a.formSalesperson) == "" {
		a.formError = "请填写业务员"
		return
	}
	if strings.TrimSpace(a.formCustomer) == "" {
		a.formError = "请填写客户名称"
		return
	}
	qty, err := strconv.Atoi(strings.TrimSpace(a.formMachineQty))
	if err != nil || qty < 1 {
		a.formError = "台数必须是大于等于 1 的整数"
		return
	}
	unit, err := strconv.ParseFloat(strings.TrimSpace(a.formUnitAmount), 64)
	if err != nil || unit < 0 {
		a.formError = "单台金额必须是大于等于 0 的数字"
		return
	}

	req := model.SaveOrderReq{
		OrderDate:     strings.TrimSpace(a.formOrderDate),
		Salesperson:   strings.TrimSpace(a.formSalesperson),
		Customer:      strings.TrimSpace(a.formCustomer),
		Operator:      strings.TrimSpace(a.formOperator),
		System:        strings.TrimSpace(a.formSystem),
		MachineQty:    qty,
		UnitAmount:    unit,
		HardwareItems: a.collectOrderHardwareInputs(),
	}

	if a.drawerMode == drawerEdit && a.editingOrderID > 0 {
		if _, err := a.orderSvc.UpdateOrder(a.editingOrderID, req); err != nil {
			a.formError = err.Error()
			return
		}
		a.toaster.Show("已更新装机单", fmt.Sprintf("%s · %s", req.Salesperson, req.Customer), ui.ToastSuccess)
		a.drawerOpen = false
	} else {
		if _, err := a.orderSvc.CreateOrder(req); err != nil {
			a.formError = err.Error()
			return
		}
		a.toaster.Show("已保存装机单", fmt.Sprintf("%s · %s (%d台)", req.Salesperson, req.Customer, req.MachineQty), ui.ToastSuccess)
		if continueNext {
			a.editingOrderID = 0
			a.formMachineQty = "1"
			a.resetHardwareRows()
			a.selectedTemplateIdx = 0
			a.lastTemplateIdx = 0
			a.showSaveTemplateBox = false
			if !a.keepBasicOnContinue {
				a.formOrderDate = todayString()
				a.formSalesperson = ""
				a.formCustomer = ""
				a.formOperator = a.defaultOperator
				a.formSystem = ""
				a.formUnitAmount = "0"
				a.salespersonCombo = SmartComboboxState{}
				a.customerCombo = SmartComboboxState{}
				a.operatorCombo = SmartComboboxState{lastText: a.formOperator}
				a.systemCombo = SmartComboboxState{}
			}
		} else {
			a.drawerOpen = false
		}
	}

	a.formError = ""
	if err := a.reloadAll(); err != nil {
		a.toaster.Show("刷新数据失败", err.Error(), ui.ToastError)
	}
	a.scheduleWebDAVAutoUpload()
}

func (a *buildBookApp) saveOrderFormAsTemplate() {
	name := strings.TrimSpace(a.newTemplateName)
	if name == "" {
		a.toaster.Show("请输入模板名称", "", ui.ToastError)
		return
	}
	items := a.collectOrderHardwareInputs()
	if len(items) == 0 {
		a.toaster.Show("硬件配置为空", "请至少填写一项硬件配置后再存为模板", ui.ToastError)
		return
	}
	unit, _ := strconv.ParseFloat(strings.TrimSpace(a.formUnitAmount), 64)
	if unit < 0 {
		unit = 0
	}
	if _, err := a.templateSvc.SaveTemplate(model.SaveTemplateReq{
		ID:                0,
		Name:              name,
		Items:             items,
		DefaultUnitAmount: unit,
	}); err != nil {
		a.toaster.Show("保存模板失败", err.Error(), ui.ToastError)
		return
	}
	a.showSaveTemplateBox = false
	a.newTemplateName = ""
	_ = a.refreshTemplates()
	a.scheduleWebDAVAutoUpload()
	a.toaster.Show("模板已保存", name, ui.ToastSuccess)
}

func (a *buildBookApp) viewOrderDrawer(c ui.C) {
	theme := c.Theme()
	title := "新建装机单"
	switch a.drawerMode {
	case drawerEdit:
		title = fmt.Sprintf("编辑装机单 #%d", a.editingOrderID)
	case drawerDuplicate:
		title = "复制为新装机单"
	}

	qty, _, total := a.parsedFormTotal()

	ui.Drawer(c, &a.drawerOpen, title, ui.DrawerSpec{
		Side: ui.DrawerRight,
		Size: 680,
		// Viva v0.6.12's modal TrapFocus blocks hits and scroll inside non-modal ui.Popover children.
		NonModal:    true,
		Description: "支持拼音联想（如 zs -> 张三）、配置模板导入与粘贴文本自动识别",
	}, func() {
		bodyCol := ui.Column(c).Grow(1).FillWidth().Gap(10)
		if bodyCol.Shortcut(ui.Primary, "enter") {
			a.submitOrderForm(false)
		}
		bodyCol.Children(func() {
			// Toolbar: Smart Text Parser toggle + Apply Template dropdown
			ui.Row(c).FillWidth().Gap(8).Items(ui.Center).Children(func() {
				parserLabel := "粘贴文本识别"
				if a.showTextParser {
					parserLabel = "收起文本识别"
				}
				pBtn := ui.Button(c, parserLabel)
				if !a.showTextParser {
					pBtn.Outline()
				}
				if pBtn.Clicked() {
					a.showTextParser = !a.showTextParser
				}

				ui.Spacer(c)

				choices := make([]int, len(a.templates)+1)
				for i := range choices {
					choices[i] = i
				}
				if a.selectedTemplateIdx >= len(choices) {
					a.selectedTemplateIdx = 0
				}
				ui.Select(c, &a.selectedTemplateIdx, choices, func(idx int) string {
					if idx == 0 || idx > len(a.templates) {
						return "从配置模板导入..."
					}
					return a.templates[idx-1].Name
				}).Width(220)
				if a.selectedTemplateIdx != a.lastTemplateIdx {
					a.lastTemplateIdx = a.selectedTemplateIdx
					if a.selectedTemplateIdx > 0 && a.selectedTemplateIdx <= len(a.templates) {
						a.applyTemplateToOrderForm(a.templates[a.selectedTemplateIdx-1])
					}
				}
			})

			ui.Scroll(c).Grow(1).FillWidth().Gap(12).Children(func() {
				if a.formError != "" {
					ui.Row(c).FillWidth().Pad(10).Radius(8).Background(theme.CardElevated).Border(1, theme.Danger).Children(func() {
						ui.Text(c, a.formError).FontSize(12).Color(theme.Danger)
					})
				}

				// Collapsible Smart Text Parser Panel
				if a.showTextParser {
					parsed := parseOrderConfigText(a.rawPasteText, ParseTextOptions{
						DictMap:   a.dictMap,
						MatchDict: a.matchDictOnParse,
					})
					ui.Column(c).
						FillWidth().
						Pad(12).
						Gap(8).
						Radius(10).
						Background(theme.Selection).
						Border(1, theme.Primary).
						Children(func() {
							ui.Row(c).FillWidth().Items(ui.Center).Gap(8).Children(func() {
								ui.Text(c, "粘贴微信/钉钉配置单自动识别填表").FontSize(12).Bold().Color(theme.Primary)
								ui.Spacer(c)
								if ui.Button(c, "从剪贴板粘贴").Outline().Clicked() {
									if txt, err := app.ClipboardText(); err != nil {
										a.toaster.Show("读取剪贴板失败", "请直接使用 Ctrl+V 粘贴", ui.ToastInfo)
									} else if strings.TrimSpace(txt) == "" {
										a.toaster.Show("剪贴板为空", "", ui.ToastInfo)
									} else {
										a.rawPasteText = txt
									}
								}
								if a.rawPasteText != "" {
									if ui.Button(c, "清空").Ghost().Clicked() {
										a.rawPasteText = ""
									}
								}
							})

							ui.TextArea(c, &a.rawPasteText, "配置文本",
								"示例：\n业务：张三 ｜ 客户：某科技\n1. CPU：8480+ *2\n2. 内存：三星 64G DDR5 *8\n3. 硬盘：960G M.2 *1 + 16T HDD *4\nGPU：RTX 4090 *4\n台数：2台 ｜ 单台：80元").
								FillWidth().Height(105)

							ui.Row(c).FillWidth().Items(ui.Center).Gap(12).Children(func() {
								ui.Checkbox(c, &a.matchDictOnParse, "匹配词库标准名称")
								ui.Checkbox(c, &a.replaceHardwareOnParse, "清空原有硬件后填入")
								ui.Spacer(c)
								if ui.Button(c, "一键填入表单").Disabled(!parsed.HasContent()).Clicked() {
									a.applyParsedConfig(parsed)
								}
							})

							if strings.TrimSpace(a.rawPasteText) != "" {
								ui.Flow(c).FillWidth().Gap(6).Children(func() {
									if parsed.OrderDate != "" {
										ui.Badge(c, "日期："+parsed.OrderDate)
									}
									if parsed.Salesperson != "" {
										ui.Badge(c, "业务："+parsed.Salesperson)
									}
									if parsed.Customer != "" {
										ui.Badge(c, "客户："+parsed.Customer)
									}
									if parsed.HasMachineQty {
										ui.Badge(c, fmt.Sprintf("台数：%d", parsed.MachineQty))
									}
									if parsed.HasUnitAmount {
										ui.Badge(c, "单台：¥"+plainMoney(parsed.UnitAmount))
									}
									for _, it := range parsed.HardwareItems {
										tag := fmt.Sprintf("%s: %s", it.Category, it.ModelName)
										if it.Quantity > 1 {
											tag += fmt.Sprintf(" ×%d", it.Quantity)
										}
										if it.MatchedDict {
											tag += " ✓"
										}
										ui.Badge(c, tag)
									}
								})
								if len(parsed.UnmatchedLines) > 0 {
									ui.Row(c).FillWidth().Pad(8).Radius(6).Background(theme.Card).Border(1, theme.Border).Items(ui.Center).Gap(8).Children(func() {
										ui.Textf(c, "未自动归类（%d 行）：%s", len(parsed.UnmatchedLines), strings.Join(parsed.UnmatchedLines, "；")).
											FontSize(11).Muted().Ellipsis().Grow(1)
										if ui.Button(c, "追加到「其他」").Outline().Clicked() {
											var existing []*hardwareRow
											for _, r := range a.hardwareRows["其他"] {
												if strings.TrimSpace(r.modelName) != "" {
													existing = append(existing, r)
												}
											}
											for _, line := range parsed.UnmatchedLines {
												nr := &hardwareRow{modelName: line, qtyText: "1"}
												nr.combo.lastText = line
												existing = append(existing, nr)
											}
											a.hardwareRows["其他"] = existing
											a.toaster.Show("已追加到「其他」", fmt.Sprintf("共 %d 条", len(parsed.UnmatchedLines)), ui.ToastSuccess)
										}
									})
								}
							}
						})
				}

				// Basic info card
				ui.Column(c).
					FillWidth().
					Pad(12).
					Gap(10).
					Radius(10).
					Background(theme.Card).
					Border(1, theme.Border).
					Children(func() {
						ui.Text(c, "基础信息").FontSize(13).Bold()

						// Row 1: Date | Salesperson | Operator
						ui.Row(c).FillWidth().Gap(10).Items(ui.Start).Children(func() {
							ui.Column(c).Width(134).Gap(4).Children(func() {
								ui.Row(c).FillWidth().Height(22).Items(ui.Center).Children(func() {
									ui.Text(c, "装机日期 *").FontSize(11).Muted()
								})
								ui.TextField(c, &a.formOrderDate, "装机日期", "YYYY-MM-DD").FillWidth()
							})
							ui.Column(c).Grow(1).Basis(0).MinWidth(0).Gap(4).Children(func() {
								ui.Row(c).FillWidth().Height(22).Items(ui.Center).Children(func() {
									ui.Text(c, "业务员 * (拼音)").FontSize(11).Muted()
								})
								SmartCombobox(c, &a.salespersonCombo, &a.formSalesperson, "业务员", "姓名或拼音如 zs", a.dictMap[model.DictTypeSalesperson], 0)
							})
							ui.Column(c).Grow(1).Basis(0).MinWidth(0).Gap(4).Children(func() {
								ui.Row(c).FillWidth().Height(22).Gap(4).Items(ui.Center).Children(func() {
									ui.Text(c, "操作员").FontSize(11).Muted()
									ui.Spacer(c)
									if curOp := strings.TrimSpace(a.formOperator); curOp != "" && curOp != a.defaultOperator && !a.editingOperators {
										if ui.Button(c, "设为默认").XSmall().Ghost().Height(20).PadX(6).FontSize(11).Clicked() {
											a.setDefaultOperator(curOp)
											a.toaster.Show("已设为默认操作员", curOp, ui.ToastSuccess)
										}
									}
									opToggle := "管理操作员"
									if a.editingOperators {
										opToggle = "完成操作员"
									}
									if ui.Button(c, opToggle).XSmall().Ghost().Height(20).PadX(6).FontSize(11).Clicked() {
										a.editingOperators = !a.editingOperators
									}
								})
								SmartCombobox(c, &a.operatorCombo, &a.formOperator, "操作员", "输入或下拉选择", a.mergedOperatorOptions(), 0)
							})
						})

						// Compact operator quick-chip bar (only when user has added custom operators)
						if !a.editingOperators && len(a.operatorPresets) > 0 {
							ui.Flow(c).FillWidth().Gap(6).Items(ui.Center).Children(func() {
								ui.Text(c, "常用操作员：").FontSize(11).Muted()
								for _, op := range a.operatorPresets {
									name := op
									c.Key("opchip:" + name)
									lbl := name
									if name == a.defaultOperator {
										lbl += " ★"
									}
									btn := ui.Button(c, lbl).XSmall()
									if strings.TrimSpace(a.formOperator) != name {
										btn.Outline()
									}
									if btn.Clicked() {
										a.formOperator = name
										a.operatorCombo.lastText = name
									}
								}
							})
						}

						// Collapsible Operator manager panel
						if a.editingOperators {
							ui.Column(c).
								FillWidth().
								Pad(8).
								Gap(6).
								Radius(8).
								Background(theme.Muted).
								Border(1, theme.Border).
								Children(func() {
									if len(a.operatorPresets) > 0 {
										ui.Flow(c).FillWidth().Gap(6).Items(ui.Center).Children(func() {
											removeOpIdx := -1
											for i, op := range a.operatorPresets {
												name := op
												c.Key("opmgr:" + name)
												lbl := name
												if name == a.defaultOperator {
													lbl += " ★"
												}
												lbl += " ×"
												if ui.Button(c, lbl).XSmall().Outline().Clicked() {
													removeOpIdx = i
												}
											}
											if removeOpIdx >= 0 {
												a.removeOperatorPreset(removeOpIdx)
											}
										})
									}
									ui.Flow(c).FillWidth().Gap(6).Items(ui.Center).Children(func() {
										ui.TextField(c, &a.newOperatorInput, "新增操作员", "输入姓名如 小王").Width(140)
										if ui.Button(c, "添加操作员").Small().Outline().Clicked() {
											if !a.addOperatorPreset(a.newOperatorInput, false) {
												a.toaster.Show("操作员名称为空", "请输入自定义操作员姓名", ui.ToastError)
											} else {
												added := strings.TrimSpace(a.newOperatorInput)
												a.formOperator = added
												a.operatorCombo.lastText = added
												a.newOperatorInput = ""
											}
										}
										if ui.Button(c, "添加并设默认").Small().Clicked() {
											if !a.addOperatorPreset(a.newOperatorInput, true) {
												a.toaster.Show("操作员名称为空", "请输入自定义操作员姓名", ui.ToastError)
											} else {
												added := strings.TrimSpace(a.newOperatorInput)
												a.formOperator = added
												a.operatorCombo.lastText = added
												a.newOperatorInput = ""
												a.toaster.Show("已添加默认操作员", added, ui.ToastSuccess)
											}
										}
										ui.Text(c, "默认操作员新建时自动填入；点标签可移除").FontSize(11).Muted()
									})
								})
						}

						// Row 2: Customer | System
						ui.Row(c).FillWidth().Gap(10).Items(ui.Start).Children(func() {
							ui.Column(c).Grow(1).Basis(0).MinWidth(0).Gap(4).Children(func() {
								ui.Row(c).FillWidth().Height(22).Items(ui.Center).Children(func() {
									ui.Text(c, "客户名称 * (支持拼音)").FontSize(11).Muted()
								})
								SmartCombobox(c, &a.customerCombo, &a.formCustomer, "客户", "输入客户名或拼音如 xy", a.dictMap[model.DictTypeCustomer], 0)
							})
							ui.Column(c).Grow(1).Basis(0).MinWidth(0).Gap(4).Children(func() {
								ui.Row(c).FillWidth().Height(22).Items(ui.Center).Children(func() {
									ui.Text(c, "系统 (下拉可选预设)").FontSize(11).Muted()
									ui.Spacer(c)
									sysToggle := "自定义系统"
									if a.editingSystems {
										sysToggle = "完成系统"
									}
									if ui.Button(c, sysToggle).XSmall().Ghost().Height(20).PadX(6).FontSize(11).Clicked() {
										a.editingSystems = !a.editingSystems
									}
								})
								SmartCombobox(c, &a.systemCombo, &a.formSystem, "系统", "输入或点右侧箭头选预设", a.mergedSystemOptions(), 0)
							})
						})

						// Collapsible System preset manager panel
						if a.editingSystems {
							ui.Column(c).
								FillWidth().
								Pad(8).
								Gap(6).
								Radius(8).
								Background(theme.Muted).
								Border(1, theme.Border).
								Children(func() {
									if len(a.systemPresets) > 0 {
										ui.Flow(c).FillWidth().Gap(6).Items(ui.Center).Children(func() {
											removeSysIdx := -1
											for i, sysName := range a.systemPresets {
												name := sysName
												c.Key("sysmgr:" + name)
												if ui.Button(c, name+" ×").XSmall().Outline().Clicked() {
													removeSysIdx = i
												}
											}
											if removeSysIdx >= 0 {
												a.removeSystemPreset(removeSysIdx)
											}
										})
									}
									ui.Flow(c).FillWidth().Gap(6).Items(ui.Center).Children(func() {
										ui.TextField(c, &a.newSystemInput, "新增系统预设", "如 Kylin V10").Width(150)
										if ui.Button(c, "添加系统").Small().Outline().Clicked() {
											if !a.addSystemPreset(a.newSystemInput) {
												a.toaster.Show("系统名称为空", "请输入系统名称", ui.ToastError)
											} else {
												added := strings.TrimSpace(a.newSystemInput)
												a.formSystem = added
												a.systemCombo.lastText = added
												a.newSystemInput = ""
											}
										}
										ui.Text(c, "点击标签可移除预设").FontSize(11).Muted()
									})
								})
						}

						// Row 3: Quantity | Unit Amount | Quick Presets
						ui.Row(c).FillWidth().Gap(10).Items(ui.Start).Children(func() {
							ui.Column(c).Width(84).Gap(4).Children(func() {
								ui.Row(c).FillWidth().Height(22).Items(ui.Center).Children(func() {
									ui.Text(c, "装机台数 *").FontSize(11).Muted()
								})
								ui.TextField(c, &a.formMachineQty, "装机台数", "1").FillWidth()
							})
							ui.Column(c).Width(110).Gap(4).Children(func() {
								ui.Row(c).FillWidth().Height(22).Items(ui.Center).Children(func() {
									ui.Text(c, "单台提成 (¥)").FontSize(11).Muted()
								})
								ui.TextField(c, &a.formUnitAmount, "单台金额", "0").FillWidth()
							})
							ui.Column(c).Grow(1).Gap(4).Children(func() {
								ui.Row(c).FillWidth().Height(22).Items(ui.Center).Children(func() {
									ui.Text(c, "快捷金额档位").FontSize(11).Muted()
									ui.Spacer(c)
									presetToggle := "自定义"
									if a.editingPresets {
										presetToggle = "完成"
									}
									if ui.Button(c, presetToggle).XSmall().Ghost().Height(20).PadX(6).FontSize(11).Clicked() {
										a.editingPresets = !a.editingPresets
									}
								})
								ui.Flow(c).FillWidth().Gap(6).Children(func() {
									removeIdx := -1
									for i, preset := range a.unitAmountPresets {
										p := preset
										c.KeyInt(i)
										label := "¥" + plainMoney(p)
										if a.editingPresets {
											label += " ×"
										}
										btn := ui.Button(c, label).Small().Outline()
										if btn.Clicked() {
											if a.editingPresets {
												removeIdx = i
											} else {
												a.formUnitAmount = plainMoney(p)
											}
										}
									}
									if removeIdx >= 0 {
										next := append([]float64(nil), a.unitAmountPresets[:removeIdx]...)
										next = append(next, a.unitAmountPresets[removeIdx+1:]...)
										a.unitAmountPresets = normalizePresets(next)
										a.saveUIPrefs()
									}
								})
								if a.editingPresets {
									ui.Row(c).FillWidth().Gap(6).Items(ui.Center).Children(func() {
										ui.TextField(c, &a.newPresetInput, "新增金额档位", "如 120").Width(96)
										if ui.Button(c, "添加").Small().Outline().Clicked() {
											val, err := strconv.ParseFloat(strings.TrimSpace(a.newPresetInput), 64)
											if err != nil || val <= 0 {
												a.toaster.Show("金额档位无效", "请输入大于 0 的数字", ui.ToastError)
											} else {
												a.unitAmountPresets = normalizePresets(append(a.unitAmountPresets, val))
												a.newPresetInput = ""
												a.saveUIPrefs()
											}
										}
										ui.Text(c, "点击档位可移除").FontSize(10).Muted()
									})
								}
							})
						})

						ui.Row(c).FillWidth().PadTop(2).Items(ui.Center).Children(func() {
							ui.Textf(c, "实时汇总：%d 台", qty).FontSize(12).Muted()
							ui.Spacer(c)
							ui.Textf(c, "本单金额 ¥ %s", formatMoney(total)).FontSize(16).Bold().Mono().Color(theme.Primary)
						})
					})

				// Hardware configuration rows
				ui.Column(c).
					FillWidth().
					Pad(12).
					Gap(10).
					Radius(10).
					Background(theme.Card).
					Border(1, theme.Border).
					Children(func() {
						ui.Text(c, "硬件配置明细（同类多型号点右侧 + 增行，列表自动用 \" / \" 拼接）").FontSize(12).Bold()
						a.renderHardwareGroupList(c, a.hardwareRows)
					})

				// Inline Save as Template Box
				if a.showSaveTemplateBox {
					ui.Row(c).
						FillWidth().
						Pad(10).
						Gap(8).
						Radius(8).
						Background(theme.Selection).
						Border(1, theme.Primary).
						Items(ui.Center).
						Children(func() {
							ui.TextField(c, &a.newTemplateName, "新模板名称", "输入模板名称（如：双路 8480+ 4U 存储型）").Grow(1)
							if ui.Button(c, "确认保存模板").Clicked() {
								a.saveOrderFormAsTemplate()
							}
							if ui.Button(c, "取消").Ghost().Clicked() {
								a.showSaveTemplateBox = false
							}
						})
				}
			})
		})
	}, func() {
		if ui.Button(c, "存为模板").Outline().Clicked() {
			a.showSaveTemplateBox = !a.showSaveTemplateBox
		}
		if a.drawerMode != drawerEdit {
			ui.Checkbox(c, &a.keepBasicOnContinue, "再录保留基础信息")
		}
		ui.Spacer(c)
		if ui.Button(c, "取消").Outline().Clicked() {
			a.drawerOpen = false
		}
		if a.drawerMode != drawerEdit {
			if ui.Button(c, "保存并再录一单").Outline().Clicked() {
				a.submitOrderForm(true)
			}
		}
		saveLabel := "保存装机单"
		if a.drawerMode == drawerEdit {
			saveLabel = "保存修改"
		}
		if ui.Button(c, saveLabel).Clicked() {
			a.submitOrderForm(false)
		}
	})
}

func (a *buildBookApp) renderHardwareGroupList(c ui.C, groupMap map[string][]*hardwareRow) {
	theme := c.Theme()
	for _, cat := range model.HardwareCategories {
		category := cat
		c.Key(category)
		rows := groupMap[category]
		dictItems := a.dictMap[model.HardwareDictType(category)]

		ui.Column(c).FillWidth().Gap(6).Children(func() {
			ui.Row(c).FillWidth().Items(ui.Center).Children(func() {
				ui.Text(c, category).FontSize(12).Bold()
				ui.Spacer(c)
				if ui.Button(c, "+ 添加"+category).Ghost().Clicked() {
					groupMap[category] = append(groupMap[category], &hardwareRow{qtyText: "1"})
				}
			})

			for idx := 0; idx < len(rows); idx++ {
				row := rows[idx]
				c.KeyInt(idx)
				removeThis := false
				ui.Row(c).FillWidth().Gap(6).Items(ui.Center).Children(func() {
					ui.Column(c).Grow(1).Children(func() {
						SmartCombobox(c, &row.combo, &row.modelName, category+"型号", "输入"+category+"型号或拼音", dictItems, 0)
					})
					ui.Text(c, "×").FontSize(12).Muted()
					ui.TextField(c, &row.qtyText, category+"数量", "1").Width(54)
					if len(rows) > 1 {
						if ui.Button(c, "删").Ghost().Color(theme.Danger).Clicked() {
							removeThis = true
						}
					}
				})
				if removeThis {
					groupMap[category] = append(rows[:idx], rows[idx+1:]...)
					break
				}
			}
		})
	}
}

// --- Delete Order Modal ---

func (a *buildBookApp) viewDeleteModal(c ui.C) {
	ui.Modal(c, &a.deleteModalOpen, "确认删除装机单？", ui.ModalSpec{
		Description: a.pendingDeleteMsg,
		Width:       420,
	}, nil, func() {
		if ui.Button(c, "取消").Outline().Clicked() {
			a.deleteModalOpen = false
		}
		if ui.Button(c, "确认删除").Destructive().Clicked() {
			var err error
			if a.deleteBatchMode {
				ids := a.selectedOrderIDs()
				_, err = a.orderSvc.DeleteOrdersBatch(ids)
				if err == nil {
					a.orderSelection.Clear()
				}
			} else {
				err = a.orderSvc.DeleteOrder(a.pendingDeleteID)
			}
			a.deleteModalOpen = false
			if err != nil {
				a.toaster.Show("删除失败", err.Error(), ui.ToastError)
				return
			}
			a.toaster.Show("已删除装机单", "", ui.ToastSuccess)
			_ = a.reloadAll()
			a.scheduleWebDAVAutoUpload()
		}
	})
}

// --- Archive Dialog Modal ---

func buildSuggestedArchiveName(list []model.OrderDTO) string {
	if len(list) == 0 {
		return ""
	}
	minDate, maxDate := list[0].OrderDate, list[0].OrderDate
	for _, o := range list {
		if o.OrderDate < minDate {
			minDate = o.OrderDate
		}
		if o.OrderDate > maxDate {
			maxDate = o.OrderDate
		}
	}
	return fmt.Sprintf("%s 至 %s 装机统计", minDate, maxDate)
}

func (a *buildBookApp) openArchiveDialogAll() {
	res, err := a.orderSvc.ListActiveOrders(model.OrderFilter{})
	if err != nil {
		a.toaster.Show("读取待归档装机单失败", err.Error(), ui.ToastError)
		return
	}
	if len(res.Orders) == 0 {
		a.toaster.Show("无待归档记录", "当前统计中没有可归档的装机单", ui.ToastInfo)
		return
	}
	a.archiveDialogOrders = res.Orders
	a.archiveDialogPreselectedIDs = nil
	a.totalActiveCount = res.Summary.OrderCount
	a.archiveScopeMode = "all"
	latest := res.Orders[0].OrderDate
	for _, o := range res.Orders {
		if o.OrderDate > latest {
			latest = o.OrderDate
		}
	}
	a.archiveCutoffDate = latest
	a.archiveUserEditedName = false
	a.archiveName = buildSuggestedArchiveName(res.Orders)
	a.archiveLastAutoKey = "all\x00" + latest
	a.archiveDialogOpen = true
}

func (a *buildBookApp) openArchiveDialogSelected(selected []model.OrderDTO) {
	if len(selected) == 0 {
		return
	}
	ids := make([]int64, len(selected))
	for i, o := range selected {
		ids[i] = o.ID
	}
	a.archiveDialogOrders = append([]model.OrderDTO(nil), selected...)
	a.archiveDialogPreselectedIDs = ids
	a.archiveScopeMode = "all"
	a.archiveUserEditedName = false
	a.archiveName = buildSuggestedArchiveName(selected)
	a.archiveLastAutoKey = "sel"
	a.archiveDialogOpen = true
}

func (a *buildBookApp) archiveDialogTargetOrders() []model.OrderDTO {
	if len(a.archiveDialogPreselectedIDs) > 0 || a.archiveScopeMode == "all" {
		return a.archiveDialogOrders
	}
	cutoff := strings.TrimSpace(a.archiveCutoffDate)
	if cutoff == "" {
		return a.archiveDialogOrders
	}
	var out []model.OrderDTO
	for _, o := range a.archiveDialogOrders {
		if o.OrderDate <= cutoff {
			out = append(out, o)
		}
	}
	return out
}

func (a *buildBookApp) confirmArchiveAndExport() {
	targets := a.archiveDialogTargetOrders()
	if len(targets) == 0 {
		return
	}
	isPartial := len(a.archiveDialogPreselectedIDs) > 0 || a.archiveScopeMode == "cutoff"
	var targetIDs []int64
	if isPartial {
		targetIDs = make([]int64, len(targets))
		for i, o := range targets {
			targetIDs[i] = o.ID
		}
	}

	var exportOrders []model.OrderDTO
	var err error
	if len(targetIDs) > 0 {
		exportOrders, err = a.orderSvc.ListActiveOrdersByIDsForExport(targetIDs)
	} else {
		exportOrders, err = a.orderSvc.ListActiveOrdersForExport(model.OrderFilter{})
	}
	if err != nil {
		a.toaster.Show("读取待归档明细失败", err.Error(), ui.ToastError)
		return
	}
	if len(exportOrders) == 0 {
		a.toaster.Show("当前范围没有可归档的装机单", "", ui.ToastInfo)
		return
	}

	name := strings.TrimSpace(a.archiveName)
	if name == "" {
		name = fmt.Sprintf("%s 至 %s 装机统计", exportOrders[0].OrderDate, exportOrders[len(exportOrders)-1].OrderDate)
	}
	defaultFile := sanitizeFileName(name) + ".xlsx"
	dialogTitle := "归档并导出 Excel"
	if len(targetIDs) > 0 {
		dialogTitle = "部分归档并导出 Excel"
	}

	savePath, err := app.SaveFile(app.SaveFileOptions{
		Title:            dialogTitle,
		SuggestedName:    defaultFile,
		DefaultExtension: "xlsx",
		Filters: []app.FileFilter{
			{Name: "Excel 工作簿 (*.xlsx)", Pattern: "*.xlsx"},
		},
	})
	if err != nil {
		if errors.Is(err, app.ErrCanceled) {
			a.toaster.Show("已取消保存", "本次未执行归档", ui.ToastInfo)
			return
		}
		a.toaster.Show("打开保存对话框失败", err.Error(), ui.ToastError)
		return
	}
	if strings.TrimSpace(savePath) == "" {
		a.toaster.Show("已取消保存", "本次未执行归档", ui.ToastInfo)
		return
	}
	savePath = ensureXLSXExt(savePath)

	if err := a.exportSvc.ExportOrdersToFile(name, exportOrders, savePath); err != nil {
		a.toaster.Show("导出 Excel 失败", err.Error(), ui.ToastError)
		return
	}

	_, _ = a.store.AutoBackup("before-archive", 15)

	var arch model.ArchiveDTO
	if len(targetIDs) > 0 {
		arch, err = a.archiveSvc.ArchiveSelectedOrders(name, targetIDs)
	} else {
		arch, err = a.archiveSvc.ArchiveActiveOrders(name)
	}
	if err != nil {
		a.toaster.Show("归档失败", err.Error(), ui.ToastError)
		return
	}

	a.archiveDialogOpen = false
	a.orderSelection.Clear()
	_ = a.reloadAll()
	a.scheduleWebDAVAutoUpload()
	a.toaster.Show("归档并导出成功", fmt.Sprintf("「%s」已封存至历史归档", arch.Name), ui.ToastSuccess)
}

func (a *buildBookApp) viewArchiveDialog(c ui.C) {
	theme := c.Theme()
	title := "归档并导出 Excel"
	if len(a.archiveDialogPreselectedIDs) > 0 {
		title = "部分归档并导出 Excel"
	}

	targets := a.archiveDialogTargetOrders()
	var totalMachines int
	var totalAmount float64
	for _, o := range targets {
		totalMachines += o.MachineQty
		totalAmount = model.RoundMoney(totalAmount + o.TotalAmount)
	}
	remaining := max(0, a.totalActiveCount-len(targets))
	isPartial := len(a.archiveDialogPreselectedIDs) > 0 || (a.archiveScopeMode == "cutoff" && remaining > 0)

	ui.Modal(c, &a.archiveDialogOpen, title, ui.ModalSpec{
		Width: 480,
	}, func() {
		ui.Column(c).FillWidth().Gap(12).Children(func() {
			if len(a.archiveDialogPreselectedIDs) > 0 {
				ui.Row(c).FillWidth().Pad(10).Radius(8).Background(theme.Selection).Border(1, theme.Border).Children(func() {
					msg := fmt.Sprintf("部分归档：已勾选 %d 单", len(a.archiveDialogPreselectedIDs))
					if remaining > 0 {
						msg += fmt.Sprintf("（其余 %d 单保留在当前统计）", remaining)
					}
					ui.Text(c, msg).FontSize(12).Color(theme.Primary)
				})
			} else {
				ui.Column(c).FillWidth().Gap(8).Children(func() {
					ui.Text(c, "归档范围").FontSize(12).Bold()
					ui.Choice(c, &a.archiveScopeMode, []string{"all", "cutoff"}, func(m string) string {
						if m == "all" {
							return fmt.Sprintf("全部未归档 (%d 单)", a.totalActiveCount)
						}
						return "按截止日期部分归档"
					})
					if a.archiveScopeMode == "cutoff" {
						ui.Row(c).FillWidth().Pad(8).Radius(8).Background(theme.Muted).Items(ui.Center).Gap(8).Children(func() {
							ui.Text(c, "截止日期（含当日）：").FontSize(12)
							ui.Spacer(c)
							ui.TextField(c, &a.archiveCutoffDate, "截止日期", "YYYY-MM-DD").Width(130)
						})
					}
					autoKey := a.archiveScopeMode + "\x00" + strings.TrimSpace(a.archiveCutoffDate)
					if autoKey != a.archiveLastAutoKey {
						a.archiveLastAutoKey = autoKey
						if !a.archiveUserEditedName {
							a.archiveName = buildSuggestedArchiveName(a.archiveDialogTargetOrders())
						}
					}
				})
			}

			// Summary boxes
			ui.Row(c).FillWidth().Pad(12).Radius(8).Background(theme.Muted).Border(1, theme.Border).Gap(10).Children(func() {
				ui.Column(c).Grow(1).Items(ui.Center).Gap(2).Children(func() {
					ui.Text(c, "本批单数").FontSize(11).Muted()
					ui.Textf(c, "%d", len(targets)).FontSize(16).Bold().Mono()
				})
				ui.Column(c).Grow(1).Items(ui.Center).Gap(2).Children(func() {
					ui.Text(c, "本批台数").FontSize(11).Muted()
					ui.Textf(c, "%d", totalMachines).FontSize(16).Bold().Mono()
				})
				ui.Column(c).Grow(1).Items(ui.Center).Gap(2).Children(func() {
					ui.Text(c, "本批金额").FontSize(11).Muted()
					ui.Textf(c, "¥ %s", formatMoney(totalAmount)).FontSize(16).Bold().Mono().Color(theme.Primary)
				})
			})

			ui.Column(c).FillWidth().Gap(4).Children(func() {
				ui.Text(c, "归档批次名称").FontSize(12).Bold()
				before := a.archiveName
				ui.TextField(c, &a.archiveName, "归档批次名称", "例如：2026-12-01 至 2026-12-25 装机统计").FillWidth()
				if a.archiveName != before {
					a.archiveUserEditedName = true
				}
			})

			hint := "确认后将先弹出 Excel 保存路径选择框；若取消保存，本次归档会自动中止。导出成功后本批记录将封存至「历史归档」并清空当前统计。"
			if len(targets) == 0 {
				hint = "当前选定范围内没有可归档的装机单，请调整截止日期或勾选记录。"
			} else if isPartial {
				hint = fmt.Sprintf("确认后将先弹出 Excel 保存路径选择框；导出成功后仅封存本批 %d 单，其余 %d 单继续保留在「当前统计」。", len(targets), remaining)
			}
			ui.Column(c).FillWidth().Pad(10).Radius(6).Background(theme.CardElevated).Border(1, theme.Border).Children(func() {
				ui.Wrap(c, hint).FontSize(11).Muted()
			})
		})
	}, func() {
		if ui.Button(c, "取消").Outline().Clicked() {
			a.archiveDialogOpen = false
		}
		if ui.Button(c, "选择路径并归档导出").Disabled(len(targets) == 0).Clicked() {
			a.confirmArchiveAndExport()
		}
	})
}
