package main

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"buildbook/internal/db"
	"buildbook/internal/model"
	"buildbook/internal/service"
	"github.com/vivaui/viva/app"
	"github.com/vivaui/viva/components"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/style"
	"github.com/vivaui/viva/ui"
	"github.com/vivaui/viva/ui/chart"
	"github.com/vivaui/viva/window"
)

type navTab string

const (
	tabCurrent  navTab = "current"
	tabStats    navTab = "stats"
	tabArchives navTab = "archives"
)

type themeMode string

const (
	themeLight  themeMode = "light"
	themeDark   themeMode = "dark"
	themeSystem themeMode = "system"
)

type drawerMode string

const (
	drawerCreate    drawerMode = "create"
	drawerEdit      drawerMode = "edit"
	drawerDuplicate drawerMode = "duplicate"
)

type hardwareRow struct {
	modelName string
	qtyText   string
	combo     SmartComboboxState
}

// ordersTableSource adapts []model.OrderDTO + dynamic visible categories to ui.TableSource.
type ordersTableSource struct {
	orders     []model.OrderDTO
	categories []string
}

func (s *ordersTableSource) Len() int { return len(s.orders) }

func (s *ordersTableSource) Cell(row, col int) string {
	if row < 0 || row >= len(s.orders) {
		return ""
	}
	o := s.orders[row]
	switch col {
	case 0:
		return o.OrderDate
	case 1:
		return o.Salesperson
	case 2:
		return o.Customer
	}
	hwIdx := col - 3
	if hwIdx >= 0 && hwIdx < len(s.categories) {
		if v := strings.TrimSpace(o.HardwareSummary[s.categories[hwIdx]]); v != "" {
			return v
		}
		return "-"
	}
	tail := hwIdx - len(s.categories)
	switch tail {
	case 0:
		return strconv.Itoa(o.MachineQty)
	case 1:
		return formatMoney(o.UnitAmount)
	case 2:
		return "¥ " + formatMoney(o.TotalAmount)
	}
	return ""
}

type groupStatTableSource struct {
	rows []model.GroupStatDTO
}

func (s *groupStatTableSource) Len() int { return len(s.rows) }

func (s *groupStatTableSource) Cell(row, col int) string {
	if row < 0 || row >= len(s.rows) {
		return ""
	}
	r := s.rows[row]
	switch col {
	case 0:
		return r.Name
	case 1:
		return strconv.Itoa(r.OrderCount)
	case 2:
		return strconv.Itoa(r.TotalMachines)
	case 3:
		return strconv.Itoa(r.GpuMachines)
	case 4:
		return "¥ " + formatMoney(r.TotalAmount)
	}
	return ""
}

type archivesTableSource struct {
	rows []model.ArchiveDTO
}

func (s *archivesTableSource) Len() int { return len(s.rows) }

func (s *archivesTableSource) Cell(row, col int) string {
	if row < 0 || row >= len(s.rows) {
		return ""
	}
	a := s.rows[row]
	switch col {
	case 0:
		return a.Name
	case 1:
		return a.StartDate + " ~ " + a.EndDate
	case 2:
		return strconv.Itoa(a.OrderCount)
	case 3:
		return strconv.Itoa(a.TotalMachines)
	case 4:
		return "¥ " + formatMoney(a.TotalAmount)
	}
	return ""
}

// buildBookApp is the root state model for the BuildBook Viva POC.
type buildBookApp struct {
	store      *db.Store
	orderSvc   *service.OrderService
	archiveSvc *service.ArchiveService
	dictSvc    *service.DictService
	statsSvc   *service.StatsService
	exportSvc  *service.ExportService
	demoMode   bool
	dbPath     string

	activeTab navTab
	themeMode themeMode
	theme     gfx.Theme
	toaster   ui.Toaster

	// Current orders state
	orders            []model.OrderDTO
	sortedOrders      []model.OrderDTO
	orderSummary      model.SummaryDTO
	totalActiveCount  int
	filterKeyword     string
	filterSalesperson string
	filterCustomer    string
	lastFilterKey     string
	hideEmptyCols     bool

	orderSelection ui.Selection
	ordersTable    ui.TableState
	ordersSource   ordersTableSource

	// Dictionary cache for SmartCombobox
	dictMap map[string][]model.DictItemDTO

	// Order drawer state
	drawerOpen        bool
	drawerMode        drawerMode
	editingOrderID    int64
	formOrderDate     string
	formSalesperson   string
	formCustomer      string
	formMachineQty    string
	formUnitAmount    string
	formError         string
	salespersonCombo  SmartComboboxState
	customerCombo     SmartComboboxState
	hardwareRows      map[string][]*hardwareRow
	unitAmountPresets []float64

	// Delete confirmation modal
	deleteModalOpen  bool
	deleteBatchMode  bool
	pendingDeleteID  int64
	pendingDeleteMsg string

	// Stats view state
	statsScope       string
	analytics        model.AnalyticsResponse
	salesChart       chart.BarChartView
	trendChart       chart.BarChartView
	salesTable       ui.TableState
	salesSource      groupStatTableSource
	customerTable    ui.TableState
	customerSource   groupStatTableSource
	chartVersionSeed uint32

	// Archives view state
	archives            []model.ArchiveDTO
	archiveSummary      model.SummaryDTO
	archivesTable       ui.TableState
	archivesSource      archivesTableSource
	selectedArchiveID   int64
	archiveDetail       model.ArchiveDetailResponse
	archiveOrdersTable  ui.TableState
	archiveOrdersSource ordersTableSource
}

func newBuildBookApp(store *db.Store, dbPath string, demoMode bool, initialTheme themeMode) (*buildBookApp, error) {
	a := &buildBookApp{
		store:             store,
		orderSvc:          service.NewOrderService(store),
		archiveSvc:        service.NewArchiveService(store),
		dictSvc:           service.NewDictService(store),
		statsSvc:          service.NewStatsService(store),
		exportSvc:         service.NewExportService(),
		demoMode:          demoMode,
		dbPath:            dbPath,
		activeTab:         tabCurrent,
		themeMode:         initialTheme,
		statsScope:        "active",
		unitAmountPresets: []float64{30, 50, 80, 100},
		hardwareRows:      make(map[string][]*hardwareRow, len(model.HardwareCategories)),
	}
	a.toaster.Position = ui.ToastTopRight
	a.applyTheme()

	a.ordersTable.Selection = &a.orderSelection

	a.resetHardwareRows()
	if err := a.reloadAll(); err != nil {
		return nil, err
	}
	return a, nil
}

func (a *buildBookApp) applyTheme() {
	dark := false
	switch a.themeMode {
	case themeDark:
		dark = true
	case themeSystem:
		dark = app.SystemAppearance() == window.AppearanceDark
	}

	if dark {
		t := gfx.DarkTheme()
		t.Primary = gfx.RGB(59, 130, 246) // Tailwind blue-500
		t.PrimaryForeground = gfx.RGB(255, 255, 255)
		t.Background = gfx.RGB(2, 6, 23)     // slate-950
		t.Card = gfx.RGB(15, 23, 42)         // slate-900
		t.CardElevated = gfx.RGB(30, 41, 59) // slate-800
		t.Muted = gfx.RGB(22, 32, 51)        // subtle slate stripe
		t.Hover = gfx.RGB(30, 41, 59)        // slate-800
		t.Input = gfx.RGB(30, 41, 59)        // slate-800
		t.Selection = gfx.Color{Red: 30.0 / 255, Green: 58.0 / 255, Blue: 138.0 / 255, Alpha: 0.45}
		t.Border = gfx.RGB(30, 41, 59) // slate-800
		t.Chart[0] = gfx.RGB(59, 130, 246)
		t.Chart[1] = gfx.RGB(16, 185, 129)
		a.theme = t
	} else {
		t := gfx.LightTheme()
		t.Primary = gfx.RGB(37, 99, 235) // Tailwind blue-600
		t.PrimaryForeground = gfx.RGB(255, 255, 255)
		t.Background = gfx.RGB(241, 245, 249) // slate-100
		t.Card = gfx.RGB(255, 255, 255)
		t.Selection = gfx.Color{Red: 219.0 / 255, Green: 234.0 / 255, Blue: 254.0 / 255, Alpha: 1}
		t.Border = gfx.RGB(226, 232, 240) // slate-200
		t.Chart[0] = gfx.RGB(37, 99, 235)
		t.Chart[1] = gfx.RGB(16, 185, 129)
		a.theme = t
	}
	a.syncCharts()
}

func (a *buildBookApp) reloadAll() error {
	if err := a.refreshDict(); err != nil {
		return err
	}
	if err := a.refreshOrders(); err != nil {
		return err
	}
	if err := a.refreshStats(); err != nil {
		return err
	}
	if err := a.refreshArchives(); err != nil {
		return err
	}
	return nil
}

func (a *buildBookApp) refreshDict() error {
	m, err := a.dictSvc.ListAllDictMap()
	if err != nil {
		return err
	}
	a.dictMap = m
	return nil
}

func (a *buildBookApp) hasActiveFilter() bool {
	return strings.TrimSpace(a.filterKeyword) != "" ||
		strings.TrimSpace(a.filterSalesperson) != "" ||
		strings.TrimSpace(a.filterCustomer) != ""
}

func (a *buildBookApp) currentFilterKey() string {
	return strings.TrimSpace(a.filterKeyword) + "\x00" +
		strings.TrimSpace(a.filterSalesperson) + "\x00" +
		strings.TrimSpace(a.filterCustomer)
}

func (a *buildBookApp) refreshOrders() error {
	res, err := a.orderSvc.ListActiveOrders(model.OrderFilter{
		Keyword:     strings.TrimSpace(a.filterKeyword),
		Salesperson: strings.TrimSpace(a.filterSalesperson),
		Customer:    strings.TrimSpace(a.filterCustomer),
	})
	if err != nil {
		return err
	}
	// Capture currently checked order IDs before replacing sortedOrders.
	checkedIDs := make(map[int64]struct{}, a.orderSelection.Len())
	for rowIdx := range a.orderSelection.All() {
		if rowIdx >= 0 && rowIdx < len(a.sortedOrders) {
			checkedIDs[a.sortedOrders[rowIdx].ID] = struct{}{}
		}
	}

	a.orders = res.Orders
	a.orderSummary = res.Summary
	a.lastFilterKey = a.currentFilterKey()
	if !a.hasActiveFilter() {
		a.totalActiveCount = res.Summary.OrderCount
	}

	a.rebuildOrderTableData()

	// Restore checked state using the new Source row indices.
	a.orderSelection.Clear()
	for i, o := range a.sortedOrders {
		if _, ok := checkedIDs[o.ID]; ok {
			a.orderSelection.Add(i)
		}
	}
	return nil
}

func (a *buildBookApp) visibleCategories() []string {
	if !a.hideEmptyCols || len(a.orders) == 0 {
		return model.HardwareCategories
	}
	out := make([]string, 0, len(model.HardwareCategories))
	for _, cat := range model.HardwareCategories {
		for _, o := range a.orders {
			if strings.TrimSpace(o.HardwareSummary[cat]) != "" {
				out = append(out, cat)
				break
			}
		}
	}
	if len(out) == 0 {
		return model.HardwareCategories
	}
	return out
}

func (a *buildBookApp) orderTableColumns(cats []string) []ui.TableColumn {
	cols := make([]ui.TableColumn, 0, 6+len(cats))
	cols = append(cols,
		ui.TableColumn{Title: "日期", Width: 108, Sortable: true},
		ui.TableColumn{Title: "业务", Width: 76},
		ui.TableColumn{Title: "客户", Width: 112},
	)
	for _, cat := range cats {
		w := float32(128)
		if cat == "硬盘" || cat == "CPU" || cat == "内存" || cat == "GPU" {
			w = 186
		}
		cols = append(cols, ui.TableColumn{Title: cat, Width: w})
	}
	cols = append(cols,
		ui.TableColumn{Title: "台数", Width: 68, Alignment: style.TableAlignRight, Sortable: true},
		ui.TableColumn{Title: "单台金额", Width: 92, Alignment: style.TableAlignRight, Sortable: true},
		ui.TableColumn{Title: "金额", Width: 104, Alignment: style.TableAlignRight, Sortable: true},
	)
	return cols
}

func (a *buildBookApp) rebuildOrderTableData() {
	cats := a.visibleCategories()
	a.sortedOrders = append(a.sortedOrders[:0], a.orders...)

	col, desc, ok := a.ordersTable.Sort()
	if ok {
		tailStart := 3 + len(cats)
		sort.SliceStable(a.sortedOrders, func(i, j int) bool {
			oi, oj := a.sortedOrders[i], a.sortedOrders[j]
			var less bool
			switch col {
			case 0: // orderDate
				if oi.OrderDate != oj.OrderDate {
					less = oi.OrderDate < oj.OrderDate
				} else {
					less = oi.ID < oj.ID
				}
			case tailStart: // machineQty
				if oi.MachineQty != oj.MachineQty {
					less = oi.MachineQty < oj.MachineQty
				} else {
					less = oi.ID < oj.ID
				}
			case tailStart + 1: // unitAmount
				if oi.UnitAmount != oj.UnitAmount {
					less = oi.UnitAmount < oj.UnitAmount
				} else {
					less = oi.ID < oj.ID
				}
			case tailStart + 2: // totalAmount
				if oi.TotalAmount != oj.TotalAmount {
					less = oi.TotalAmount < oj.TotalAmount
				} else {
					less = oi.ID < oj.ID
				}
			default:
				return false
			}
			if desc {
				return !less
			}
			return less
		})
	}

	a.ordersSource.orders = a.sortedOrders
	a.ordersSource.categories = cats
}

func (a *buildBookApp) refreshStats() error {
	res, err := a.statsSvc.GetAnalytics(a.statsScope)
	if err != nil {
		return err
	}
	a.analytics = res
	a.salesSource.rows = res.BySalesperson
	a.customerSource.rows = res.ByCustomer
	a.syncCharts()
	return nil
}

func (a *buildBookApp) syncCharts() {
	a.chartVersionSeed++

	// Salesperson bar chart
	salesVals := make([]float32, len(a.analytics.BySalesperson))
	salesNames := make([]string, len(a.analytics.BySalesperson))
	for i, r := range a.analytics.BySalesperson {
		salesVals[i] = float32(r.TotalAmount)
		salesNames[i] = r.Name
	}
	a.salesChart.Chart = components.BarChart{
		Series: []components.ChartSeries{
			{Key: "amount", Label: "提成金额 (¥)", Color: a.theme.Chart[0]},
		},
		Values: [][]float32{salesVals},
		Grid:   components.ChartGridHorizontal,
		Legend: components.ChartLegendTop,
		XAxis: components.ChartAxis{
			Format: func(dst []byte, v float32) []byte {
				idx := int(v + 0.5)
				if idx >= 0 && idx < len(salesNames) {
					return append(dst, salesNames[idx]...)
				}
				return dst
			},
		},
		YAxis: components.ChartAxis{
			Format: func(dst []byte, v float32) []byte {
				return append(dst, ("¥" + formatMoney(float64(v)))...)
			},
		},
		ValueFormat: func(dst []byte, v float32) []byte {
			return append(dst, ("¥ " + formatMoney(float64(v)))...)
		},
		Label:   "按业务员提成金额柱状图",
		Version: a.chartVersionSeed,
	}

	// Historical archive trend bar chart
	trendAmounts := make([]float32, len(a.analytics.Trends))
	trendLabels := make([]string, len(a.analytics.Trends))
	for i, t := range a.analytics.Trends {
		trendAmounts[i] = float32(t.TotalAmount)
		label := t.Name
		if len([]rune(label)) > 10 {
			label = string([]rune(label)[:10])
		}
		trendLabels[i] = label
	}
	a.trendChart.Chart = components.BarChart{
		Series: []components.ChartSeries{
			{Key: "trendAmount", Label: "周期总金额 (¥)", Color: a.theme.Chart[1]},
		},
		Values: [][]float32{trendAmounts},
		Grid:   components.ChartGridHorizontal,
		Legend: components.ChartLegendTop,
		XAxis: components.ChartAxis{
			Format: func(dst []byte, v float32) []byte {
				idx := int(v + 0.5)
				if idx >= 0 && idx < len(trendLabels) {
					return append(dst, trendLabels[idx]...)
				}
				return dst
			},
		},
		YAxis: components.ChartAxis{
			Format: func(dst []byte, v float32) []byte {
				return append(dst, ("¥" + formatMoney(float64(v)))...)
			},
		},
		ValueFormat: func(dst []byte, v float32) []byte {
			return append(dst, ("¥ " + formatMoney(float64(v)))...)
		},
		Label:   "历史归档周期金额走势图",
		Version: a.chartVersionSeed,
	}
}

func (a *buildBookApp) refreshArchives() error {
	res, err := a.archiveSvc.ListArchives()
	if err != nil {
		return err
	}
	a.archives = res.Archives
	a.archiveSummary = res.Summary
	a.archivesSource.rows = res.Archives

	if len(a.archives) > 0 {
		found := false
		for _, item := range a.archives {
			if item.ID == a.selectedArchiveID {
				found = true
				break
			}
		}
		if !found {
			a.selectedArchiveID = a.archives[0].ID
		}
		if detail, err := a.archiveSvc.GetArchiveOrders(a.selectedArchiveID); err == nil {
			a.archiveDetail = detail
			a.archiveOrdersSource.orders = detail.Orders
			a.archiveOrdersSource.categories = model.HardwareCategories
		}
	} else {
		a.selectedArchiveID = 0
		a.archiveDetail = model.ArchiveDetailResponse{}
		a.archiveOrdersSource.orders = nil
	}
	return nil
}

func (a *buildBookApp) resetHardwareRows() {
	for _, cat := range model.HardwareCategories {
		a.hardwareRows[cat] = []*hardwareRow{{qtyText: "1"}}
	}
}

func (a *buildBookApp) openDrawer(mode drawerMode, order *model.OrderDTO) {
	a.drawerMode = mode
	a.formError = ""
	a.salespersonCombo = SmartComboboxState{}
	a.customerCombo = SmartComboboxState{}
	a.resetHardwareRows()

	if order == nil {
		a.editingOrderID = 0
		a.formOrderDate = todayString()
		a.formSalesperson = ""
		a.formCustomer = ""
		a.formMachineQty = "1"
		a.formUnitAmount = "50"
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
	a.formMachineQty = strconv.Itoa(max(order.MachineQty, 1))
	a.formUnitAmount = formatMoney(order.UnitAmount)
	a.formUnitAmount = strings.ReplaceAll(a.formUnitAmount, ",", "")
	a.salespersonCombo.lastText = a.formSalesperson
	a.customerCombo.lastText = a.formCustomer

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

func (a *buildBookApp) submitOrderForm() {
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

	req := model.SaveOrderReq{
		OrderDate:     strings.TrimSpace(a.formOrderDate),
		Salesperson:   strings.TrimSpace(a.formSalesperson),
		Customer:      strings.TrimSpace(a.formCustomer),
		MachineQty:    qty,
		UnitAmount:    unit,
		HardwareItems: items,
	}

	if a.drawerMode == drawerEdit && a.editingOrderID > 0 {
		if _, err := a.orderSvc.UpdateOrder(a.editingOrderID, req); err != nil {
			a.formError = err.Error()
			return
		}
		a.toaster.Show("已更新装机单", fmt.Sprintf("%s · %s", req.Salesperson, req.Customer), ui.ToastSuccess)
	} else {
		if _, err := a.orderSvc.CreateOrder(req); err != nil {
			a.formError = err.Error()
			return
		}
		a.toaster.Show("已新增装机单", fmt.Sprintf("%s · %s (%d台)", req.Salesperson, req.Customer, req.MachineQty), ui.ToastSuccess)
	}

	a.drawerOpen = false
	a.formError = ""
	if err := a.reloadAll(); err != nil {
		a.toaster.Show("刷新数据失败", err.Error(), ui.ToastError)
	}
}

func (a *buildBookApp) exportOrdersToExcel(title string, orders []model.OrderDTO) {
	if len(orders) == 0 {
		a.toaster.Show("无可导出记录", "当前列表为空", ui.ToastInfo)
		return
	}
	savePath, err := app.SaveFile(app.SaveFileOptions{
		Title:            "导出装机统计 Excel",
		SuggestedName:    title + ".xlsx",
		DefaultExtension: "xlsx",
		Filters: []app.FileFilter{
			{Name: "Excel 工作簿 (*.xlsx)", Pattern: "*.xlsx"},
		},
	})
	if err != nil {
		if errors.Is(err, app.ErrCanceled) {
			return
		}
		a.toaster.Show("打开保存对话框失败", err.Error(), ui.ToastError)
		return
	}
	if !strings.HasSuffix(strings.ToLower(savePath), ".xlsx") {
		savePath += ".xlsx"
	}
	if err := a.exportSvc.ExportOrdersToFile(title, orders, savePath); err != nil {
		a.toaster.Show("导出 Excel 失败", err.Error(), ui.ToastError)
		return
	}
	a.toaster.Show("Excel 导出成功", savePath, ui.ToastSuccess)
}

func (a *buildBookApp) selectedOrder() *model.OrderDTO {
	idx := a.ordersTable.Selected()
	if idx >= 0 && idx < len(a.sortedOrders) {
		return &a.sortedOrders[idx]
	}
	return nil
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

// page declares the entire BuildBook Viva POC window.
func (a *buildBookApp) page(c ui.C) {
	if ui.Shortcut(c, ui.Primary, "n") {
		a.activeTab = tabCurrent
		a.openDrawer(drawerCreate, nil)
	}

	theme := c.Theme()
	ui.Row(c).Fill().Background(theme.Background).Children(func() {
		a.viewSidebar(c)
		ui.Column(c).Grow(1).MinWidth(0).FillHeight().Children(func() {
			switch a.activeTab {
			case tabCurrent:
				a.viewCurrentOrders(c)
			case tabStats:
				a.viewStats(c)
			case tabArchives:
				a.viewArchives(c)
			}
		})
	})

	a.viewOrderDrawer(c)
	a.viewDeleteModal(c)
	ui.Toasts(c, &a.toaster)
}

func (a *buildBookApp) viewSidebar(c ui.C) {
	theme := c.Theme()
	ui.Column(c).
		Width(220).
		MinWidth(220).
		Shrink(0).
		FillHeight().
		Background(theme.Card).
		Border(1, theme.Border).
		Children(func() {
			// Brand header
			ui.Row(c).FillWidth().Pad(16).Gap(10).Items(ui.Center).Children(func() {
				ui.Column(c).
					Size(36, 36).
					Shrink(0).
					Radius(8).
					Background(theme.Primary).
					Justify(ui.Center).
					Items(ui.Center).
					Children(func() {
						ui.Text(c, "BB").FontSize(14).Bold().Color(theme.PrimaryForeground)
					})
				ui.Column(c).Grow(1).Gap(2).Children(func() {
					ui.Text(c, "BuildBook").FontSize(15).Bold()
					sub := "Viva 原生 POC"
					if a.demoMode {
						sub = "Viva POC · 演示数据"
					}
					ui.Text(c, sub).FontSize(11).Muted()
				})
			})
			ui.Divider(c).FillWidth()

			// Navigation
			ui.Column(c).Grow(1).FillWidth().Pad(10).Gap(4).Children(func() {
				navItems := []struct {
					key   navTab
					label string
					badge int
				}{
					{tabCurrent, "当前统计", a.totalActiveCount},
					{tabStats, "统计看板", 0},
					{tabArchives, "历史归档", len(a.archives)},
				}

				for _, item := range navItems {
					active := a.activeTab == item.key
					btn := ui.ButtonBase(c, item.label).
						FillWidth().
						PadX(12).
						PadY(9).
						Radius(8).
						Items(ui.Center).
						Hover(ui.Look{}.Background(theme.Hover))
					if active {
						btn.Background(theme.Selection)
					}
					btn.Children(func() {
						txt := ui.Text(c, item.label).FontSize(13).Grow(1)
						if active {
							txt.Bold().Color(theme.Primary)
						}
						if item.badge > 0 {
							ui.Badge(c, strconv.Itoa(item.badge))
						}
					})
					if btn.Clicked() {
						a.activeTab = item.key
						if item.key == tabStats {
							_ = a.refreshStats()
						} else if item.key == tabArchives {
							_ = a.refreshArchives()
						}
					}
				}
			})

			ui.Divider(c).FillWidth()

			// Footer: theme switcher & shortcuts
			ui.Column(c).FillWidth().Pad(12).Gap(10).Children(func() {
				ui.Text(c, "外观主题").FontSize(11).Muted()
				prevTheme := a.themeMode
				ui.Choice(c, &a.themeMode, []themeMode{themeLight, themeDark, themeSystem}, func(m themeMode) string {
					switch m {
					case themeLight:
						return "浅色"
					case themeDark:
						return "深色"
					default:
						return "自动"
					}
				})
				if a.themeMode != prevTheme {
					a.applyTheme()
				}
				ui.Text(c, "⌘/Ctrl + N 快速新建单据").FontSize(11).Muted()
				ui.Text(c, "双击行编辑 · 左3列冻结").FontSize(11).Muted()
			})
		})
}

func (a *buildBookApp) viewCurrentOrders(c ui.C) {
	theme := c.Theme()
	cats := a.visibleCategories()
	cols := a.orderTableColumns(cats)

	ui.Column(c).Fill().Pad(16).Gap(12).Children(func() {
		// Top header + KPI + primary actions
		ui.Row(c).FillWidth().Gap(12).Items(ui.Center).Children(func() {
			ui.Column(c).Gap(2).Children(func() {
				ui.Text(c, "当前统计周期").FontSize(18).Bold()
				ui.Textf(c, "共 %d 单 · %d 台 · 合计 ¥ %s",
					a.orderSummary.OrderCount,
					a.orderSummary.TotalMachines,
					formatMoney(a.orderSummary.TotalAmount),
				).FontSize(12).Muted().Mono()
			})
			ui.Spacer(c)

			if ui.Button(c, "导出 Excel").Outline().Clicked() {
				title := fmt.Sprintf("装机统计（共 %d 单）", len(a.sortedOrders))
				a.exportOrdersToExcel(title, a.sortedOrders)
			}
			if ui.Button(c, "+ 新建装机单").Clicked() {
				a.openDrawer(drawerCreate, nil)
			}
		})

		// Filter bar
		ui.Row(c).
			FillWidth().
			Pad(10).
			Gap(8).
			Radius(10).
			Background(theme.Card).
			Border(1, theme.Border).
			Items(ui.Center).
			Children(func() {
				ui.TextField(c, &a.filterKeyword, "关键字搜索", "搜索业务、客户或硬件型号...").Width(240)
				ui.TextField(c, &a.filterSalesperson, "业务员筛选", "业务员").Width(120)
				ui.TextField(c, &a.filterCustomer, "客户筛选", "客户").Width(140)

				if a.currentFilterKey() != a.lastFilterKey {
					if err := a.refreshOrders(); err != nil {
						a.toaster.Show("筛选查询失败", err.Error(), ui.ToastError)
					}
				}

				ui.Spacer(c)

				emptyBtnLabel := "隐藏空列"
				if a.hideEmptyCols {
					emptyBtnLabel = fmt.Sprintf("显示全部列 (-%d)", len(model.HardwareCategories)-len(cats))
				}
				if ui.Button(c, emptyBtnLabel).Outline().Clicked() {
					a.hideEmptyCols = !a.hideEmptyCols
					a.rebuildOrderTableData()
				}
				if a.hasActiveFilter() {
					if ui.Button(c, "重置筛选").Ghost().Clicked() {
						a.filterKeyword = ""
						a.filterSalesperson = ""
						a.filterCustomer = ""
						_ = a.refreshOrders()
					}
				}
			})

		// Selected row / batch action strip
		checkedCount := a.orderSelection.Len()
		selOrder := a.selectedOrder()
		if checkedCount > 0 || selOrder != nil {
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
					if checkedCount > 0 {
						ui.Textf(c, "已勾选 %d 单", checkedCount).FontSize(12).Bold().Color(theme.Primary)
						if ui.Button(c, "批量删除").DestructiveOutline().Clicked() {
							a.deleteBatchMode = true
							a.pendingDeleteMsg = fmt.Sprintf("确认永久删除已勾选的 %d 条装机单？删除后不可恢复。", checkedCount)
							a.deleteModalOpen = true
						}
						if ui.Button(c, "取消勾选").Ghost().Clicked() {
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
							a.openDrawer(drawerDuplicate, selOrder)
						}
						if ui.Button(c, "复制配置").Outline().Clicked() {
							txt := formatSingleOrderText(*selOrder)
							if err := app.SetClipboardText(txt); err != nil {
								a.toaster.Show("复制失败", err.Error(), ui.ToastError)
							} else {
								a.toaster.Show("已复制到剪贴板", selOrder.Customer, ui.ToastSuccess)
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

		// 16-column Data Table container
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
						if a.hasActiveFilter() {
							msg = "没有符合筛选条件的装机单"
						}
						ui.Text(c, msg).FontSize(14).Bold()
						ui.Text(c, "点击右上角「+ 新建装机单」或按 ⌘/Ctrl+N 开始录入").FontSize(12).Muted()
					})
				} else {
					tbl := ui.Table(c, &a.ordersTable, ui.TableSpec{
						Source:          &a.ordersSource,
						Columns:         cols,
						Checkboxes:      true,
						SelectAllLabel:  "全选装机单",
						SelectRowLabel:  "勾选装机单",
						FrozenColumns:   3, // Checkbox + 日期 + 业务 + 客户
						FitHeadings:     true,
						Striped:         true,
						RowHeight:       38,
						FontSize:        12,
						ScrollbarGutter: 12,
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

				// Summary Footer Bar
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
							FontSize(13).
							Bold().
							Mono().
							Color(theme.Primary)
					})
			})
	})
}

func (a *buildBookApp) viewOrderDrawer(c ui.C) {
	theme := c.Theme()
	title := "新建装机单"
	switch a.drawerMode {
	case drawerEdit:
		title = "编辑装机单"
	case drawerDuplicate:
		title = "复制为新装机单"
	}

	qty, _, total := a.parsedFormTotal()

	ui.Drawer(c, &a.drawerOpen, title, ui.DrawerSpec{
		Side:        ui.DrawerRight,
		Size:        620,
		Description: "支持拼音首字母联想（如输入 zs 匹配张三、sx 匹配三星），可自由输入新词条",
	}, func() {
		ui.Scroll(c).Grow(1).FillWidth().Gap(14).Children(func() {
			if a.formError != "" {
				ui.Row(c).
					FillWidth().
					Pad(10).
					Radius(8).
					Background(theme.CardElevated).
					Border(1, theme.Danger).
					Children(func() {
						ui.Text(c, a.formError).FontSize(12).Color(theme.Danger)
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
					ui.Row(c).FillWidth().Gap(10).Children(func() {
						ui.Column(c).Width(150).Gap(4).Children(func() {
							ui.Text(c, "装机日期").FontSize(11).Muted()
							ui.TextField(c, &a.formOrderDate, "装机日期", "YYYY-MM-DD").FillWidth()
						})
						ui.Column(c).Grow(1).Gap(4).Children(func() {
							ui.Text(c, "业务员 (支持拼音联想)").FontSize(11).Muted()
							SmartCombobox(
								c,
								&a.salespersonCombo,
								&a.formSalesperson,
								"业务员",
								"输入姓名或拼音首字母如 zs",
								a.dictMap[model.DictTypeSalesperson],
								0,
							)
						})
					})

					ui.Column(c).FillWidth().Gap(4).Children(func() {
						ui.Text(c, "客户名称 (支持拼音联想)").FontSize(11).Muted()
						SmartCombobox(
							c,
							&a.customerCombo,
							&a.formCustomer,
							"客户",
							"输入客户名或拼音首字母如 xy",
							a.dictMap[model.DictTypeCustomer],
							0,
						)
					})

					ui.Row(c).FillWidth().Gap(10).Items(ui.Center).Children(func() {
						ui.Column(c).Width(100).Gap(4).Children(func() {
							ui.Text(c, "装机台数").FontSize(11).Muted()
							ui.TextField(c, &a.formMachineQty, "装机台数", "1").FillWidth()
						})
						ui.Column(c).Width(130).Gap(4).Children(func() {
							ui.Text(c, "单台提成 (¥)").FontSize(11).Muted()
							ui.TextField(c, &a.formUnitAmount, "单台金额", "50").FillWidth()
						})
						ui.Column(c).Grow(1).Gap(4).Children(func() {
							ui.Text(c, "快捷金额档位").FontSize(11).Muted()
							ui.Row(c).Gap(6).Children(func() {
								for _, preset := range a.unitAmountPresets {
									p := preset
									if ui.Button(c, "¥"+formatMoney(p)).Outline().Clicked() {
										a.formUnitAmount = strings.ReplaceAll(formatMoney(p), ",", "")
									}
								}
							})
						})
					})

					ui.Row(c).FillWidth().PadTop(4).Items(ui.Center).Children(func() {
						ui.Textf(c, "实时汇总：%d 台", qty).FontSize(12).Muted()
						ui.Spacer(c)
						ui.Textf(c, "预计提成 ¥ %s", formatMoney(total)).FontSize(15).Bold().Mono().Color(theme.Primary)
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
					ui.Text(c, "硬件配置明细（支持多型号组合与拼音联想）").FontSize(13).Bold()
					for _, cat := range model.HardwareCategories {
						category := cat
						c.Key(category)
						rows := a.hardwareRows[category]
						dictItems := a.dictMap[model.HardwareDictType(category)]

						ui.Column(c).FillWidth().Gap(6).Children(func() {
							ui.Row(c).FillWidth().Items(ui.Center).Children(func() {
								ui.Text(c, category).FontSize(12).Bold()
								ui.Spacer(c)
								if ui.Button(c, "+ 添加"+category).Ghost().Clicked() {
									a.hardwareRows[category] = append(a.hardwareRows[category], &hardwareRow{qtyText: "1"})
								}
							})

							for idx := 0; idx < len(rows); idx++ {
								row := rows[idx]
								c.KeyInt(idx)
								removeThis := false
								ui.Row(c).FillWidth().Gap(6).Items(ui.Center).Children(func() {
									ui.Column(c).Grow(1).Children(func() {
										SmartCombobox(
											c,
											&row.combo,
											&row.modelName,
											category+"型号",
											"输入"+category+"型号或拼音如 sx / intel",
											dictItems,
											0,
										)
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
									a.hardwareRows[category] = append(rows[:idx], rows[idx+1:]...)
									break
								}
							}
						})
					}
				})
		})
	}, func() {
		if ui.Button(c, "取消").Outline().Clicked() {
			a.drawerOpen = false
		}
		saveLabel := "保存装机单"
		if a.drawerMode == drawerEdit {
			saveLabel = "保存修改"
		}
		if ui.Button(c, saveLabel).Clicked() {
			a.submitOrderForm()
		}
	})
}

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
		}
	})
}

func (a *buildBookApp) viewStats(c ui.C) {
	theme := c.Theme()
	ui.Scroll(c).Fill().Pad(16).Gap(14).Children(func() {
		// Header & Scope Switcher
		ui.Row(c).FillWidth().Items(ui.Center).Gap(12).Children(func() {
			ui.Column(c).Gap(2).Children(func() {
				ui.Text(c, "业务与客户统计看板").FontSize(18).Bold()
				ui.Text(c, "使用 Viva 原生 GPU 柱状图 (ui/chart.Bar) 渲染业务汇总与历史周期走势").FontSize(12).Muted()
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
					ui.Text(c, "按业务员提成金额分布 (GPU BarChart)").FontSize(13).Bold()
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
					ui.Text(c, "历史归档周期金额走势 (GPU BarChart)").FontSize(13).Bold()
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
					ui.Table(c, &a.salesTable, ui.TableSpec{
						Source:    &a.salesSource,
						Columns:   statCols,
						Striped:   true,
						RowHeight: 34,
						FontSize:  12,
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
					ui.Table(c, &a.customerTable, ui.TableSpec{
						Source:    &a.customerSource,
						Columns:   statCols,
						Striped:   true,
						RowHeight: 34,
						FontSize:  12,
					}).FillWidth().Height(210)
				})
		})
	})
}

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

func (a *buildBookApp) viewArchives(c ui.C) {
	theme := c.Theme()
	ui.Column(c).Fill().Pad(16).Gap(12).Children(func() {
		ui.Row(c).FillWidth().Items(ui.Center).Children(func() {
			ui.Column(c).Gap(2).Children(func() {
				ui.Text(c, "历史归档批次").FontSize(18).Bold()
				ui.Textf(c, "共 %d 个批次 · 累计 %d 单 · %d 台 · ¥ %s",
					len(a.archives),
					a.archiveSummary.OrderCount,
					a.archiveSummary.TotalMachines,
					formatMoney(a.archiveSummary.TotalAmount),
				).FontSize(12).Muted().Mono()
			})
			ui.Spacer(c)
			if len(a.archiveDetail.Orders) > 0 {
				if ui.Button(c, "导出选中批次 Excel").Outline().Clicked() {
					a.exportOrdersToExcel(a.archiveDetail.Archive.Name, a.archiveDetail.Orders)
				}
			}
		})

		// Top: Archive batch list
		ui.Column(c).
			FillWidth().
			Height(210).
			Radius(10).
			Background(theme.Card).
			Border(1, theme.Border).
			Clip().
			Children(func() {
				ui.Table(c, &a.archivesTable, ui.TableSpec{
					Source: &a.archivesSource,
					Columns: []ui.TableColumn{
						{Title: "归档批次名称", Width: 240},
						{Title: "日期范围", Width: 220},
						{Title: "单数", Width: 80, Alignment: style.TableAlignRight},
						{Title: "总台数", Width: 90, Alignment: style.TableAlignRight},
						{Title: "结算总金额", Alignment: style.TableAlignRight},
					},
					Striped:   true,
					RowHeight: 36,
					FontSize:  12,
				}).Fill()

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
			})

		// Bottom: Selected archive orders preview
		ui.Column(c).
			Grow(1).
			FillWidth().
			Radius(10).
			Background(theme.Card).
			Border(1, theme.Border).
			Clip().
			Children(func() {
				ui.Row(c).FillWidth().PadX(14).PadY(10).Items(ui.Center).Children(func() {
					header := "归档明细预览"
					if a.archiveDetail.Archive.Name != "" {
						header = "归档明细：" + a.archiveDetail.Archive.Name
					}
					ui.Text(c, header).FontSize(13).Bold()
					ui.Spacer(c)
					ui.Textf(c, "%d 单", len(a.archiveDetail.Orders)).FontSize(12).Muted()
				})
				ui.Divider(c).FillWidth()
				ui.Table(c, &a.archiveOrdersTable, ui.TableSpec{
					Source:          &a.archiveOrdersSource,
					Columns:         a.orderTableColumns(model.HardwareCategories),
					FrozenColumns:   3,
					FitHeadings:     true,
					Striped:         true,
					RowHeight:       36,
					FontSize:        12,
					ScrollbarGutter: 12,
				}).Grow(1).FillWidth()
			})
	})
}

func newAppConfig(m *buildBookApp) app.Config {
	page := ui.NewPage(ui.PageConfig{
		View:  m.page,
		Theme: &m.theme,
	})
	return ui.Configure(page, app.Config{
		Title:     "BuildBook 装机簿 (Viva POC)",
		Width:     1380,
		Height:    840,
		MinWidth:  1020,
		MinHeight: 640,
	})
}
