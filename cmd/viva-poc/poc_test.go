package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"buildbook/internal/db"
	"buildbook/internal/model"
	"buildbook/internal/service"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/headless"
)

func openDemoApp(t *testing.T, initialTheme themeMode) *buildBookApp {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "buildbook-poc-test.db")
	store, err := db.Open(dbPath)
	if err != nil {
		t.Fatalf("open temp db: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })

	if err := seedDemoData(
		service.NewOrderService(store),
		service.NewArchiveService(store),
		service.NewTemplateService(store),
	); err != nil {
		t.Fatalf("seed demo data: %v", err)
	}

	appModel, err := newBuildBookApp(store, dbPath, true, initialTheme, true)
	if err != nil {
		t.Fatalf("newBuildBookApp: %v", err)
	}
	return appModel
}

func TestPinyinMatching(t *testing.T) {
	cases := []struct {
		text, query string
		wantMatch   bool
	}{
		{"张三", "zs", true},
		{"张三", "zhangsan", true},
		{"星云智算", "xyzs", true},
		{"三星 64G DDR5 4800", "sx 64g", true},
		{"Intel D7-P5520 7.68T U.2", "u.2", true},
		{"希捷 Exos X20 18T SATA", "xj 18t", true},
		{"张三", "ls", false},
	}
	for _, tc := range cases {
		score := matchPinyinQuery(tc.text, tc.query)
		if (score > 0) != tc.wantMatch {
			t.Errorf("matchPinyinQuery(%q, %q) = %d, wantMatch=%v", tc.text, tc.query, score, tc.wantMatch)
		}
	}
}

func TestTextParserRoundTripAndRules(t *testing.T) {
	// 1. Round-trip with formatSingleOrderText
	sampleOrder := ReportOrderLike{
		OrderDate:   "2026-12-05",
		Salesperson: "张三",
		Customer:    "某科技",
		MachineQty:  5,
		UnitAmount:  80,
		TotalAmount: 400,
		HardwareSummary: map[string]string{
			"CPU": "8480+ ×2",
			"主板":  "超微 X13DEI",
			"硬盘":  "三星 PM9A3 1T M.2 / 希捷 16T 企业级 HDD ×4",
			"GPU": "RTX 4090 ×4",
		},
	}
	text := formatSingleOrderText(sampleOrder)
	parsed := parseOrderConfigText(text, ParseTextOptions{})
	if parsed.OrderDate != "2026-12-05" || parsed.Salesperson != "张三" || parsed.Customer != "某科技" {
		t.Fatalf("basic fields mismatch: %+v", parsed)
	}
	if !parsed.HasMachineQty || parsed.MachineQty != 5 || !parsed.HasUnitAmount || parsed.UnitAmount != 80 {
		t.Fatalf("qty/amount mismatch: %+v", parsed)
	}
	if len(parsed.UnmatchedLines) != 0 {
		t.Fatalf("unexpected unmatched lines: %v", parsed.UnmatchedLines)
	}
	wantHW := []ParsedHardwareItem{
		{Category: "CPU", ModelName: "8480+", OriginalName: "8480+", Quantity: 2},
		{Category: "主板", ModelName: "超微 X13DEI", OriginalName: "超微 X13DEI", Quantity: 1},
		{Category: "硬盘", ModelName: "三星 PM9A3 1T M.2", OriginalName: "三星 PM9A3 1T M.2", Quantity: 1},
		{Category: "硬盘", ModelName: "希捷 16T 企业级 HDD", OriginalName: "希捷 16T 企业级 HDD", Quantity: 4},
		{Category: "GPU", ModelName: "RTX 4090", OriginalName: "RTX 4090", Quantity: 4},
	}
	if !reflect.DeepEqual(parsed.HardwareItems, wantHW) {
		t.Fatalf("hardware mismatch:\ngot:  %+v\nwant: %+v", parsed.HardwareItems, wantHW)
	}

	// 2. WeChat numbered list with mixed separators, 系统盘/数据盘, and PCIe x16 guard
	wechat := strings.Join([]string{
		"客户：星辰计算",
		"1. CPU: 8480+ *2",
		"2、内存: 8*三星 64G DDR5",
		"3. 系统盘: 三星 PM9A3 960G M.2 *1",
		"4. 数据盘: 希捷 16T HDD *4 + 英特尔 P5520 U.2 x2",
		"- 显卡: RTX 4090 x 4",
		"• 网卡: Mellanox CX6 100G PCIe x16",
		"数量: 3台",
	}, "\n")
	p2 := parseOrderConfigText(wechat, ParseTextOptions{})
	if p2.Customer != "星辰计算" || p2.MachineQty != 3 || len(p2.HardwareItems) != 7 {
		t.Fatalf("wechat parse mismatch: %+v", p2)
	}
	if p2.HardwareItems[6].Category != "网卡" || p2.HardwareItems[6].Quantity != 1 || !strings.Contains(p2.HardwareItems[6].ModelName, "PCIe x16") {
		t.Fatalf("PCIe x16 guard failed: %+v", p2.HardwareItems[6])
	}

	// 3. Unlabeled classification & unmatched lines
	unlabeled := strings.Join([]string{
		"Intel Xeon 4314 *2",
		"超微 X12DPi-N6",
		"三星 32G DDR4 *8",
		"2000W 冗余电源 *2",
		"这是一句无法分类的聊天说明",
	}, "\n")
	p3 := parseOrderConfigText(unlabeled, ParseTextOptions{})
	if len(p3.HardwareItems) != 4 || !reflect.DeepEqual(p3.UnmatchedLines, []string{"这是一句无法分类的聊天说明"}) {
		t.Fatalf("unlabeled parse mismatch: %+v", p3)
	}

	// 4. Dictionary normalization (unique matches normalize; ambiguous stays unchanged)
	dictMap := map[string][]model.DictItemDTO{
		"hw:CPU": {{Value: "Intel Xeon Platinum 8480+", UseCount: 12}},
		"hw:GPU": {{Value: "NVIDIA RTX 4090 24G", UseCount: 10}},
		"hw:内存": {
			{Value: "三星 32G DDR5", UseCount: 8},
			{Value: "三星 64G DDR5", UseCount: 20},
		},
	}
	dictSample := "CPU: 8480+ *2\nGPU: rtx409024g *4\n内存: 三星 DDR5 *8"
	matched := parseOrderConfigText(dictSample, ParseTextOptions{DictMap: dictMap, MatchDict: true})
	if matched.HardwareItems[0].ModelName != "Intel Xeon Platinum 8480+" || !matched.HardwareItems[0].MatchedDict {
		t.Fatalf("expected CPU dict match, got %+v", matched.HardwareItems[0])
	}
	if matched.HardwareItems[1].ModelName != "NVIDIA RTX 4090 24G" || !matched.HardwareItems[1].MatchedDict {
		t.Fatalf("expected GPU dict match, got %+v", matched.HardwareItems[1])
	}
	if matched.HardwareItems[2].ModelName != "三星 DDR5" || matched.HardwareItems[2].MatchedDict {
		t.Fatalf("expected ambiguous memory to stay unmatched, got %+v", matched.HardwareItems[2])
	}
}

func TestFinanceReportFormatting(t *testing.T) {
	orders := []ReportOrderLike{
		{Salesperson: "张三", MachineQty: 2, TotalAmount: 100, HardwareSummary: map[string]string{}},
		{Salesperson: "张三", MachineQty: 3, TotalAmount: 300, HardwareSummary: map[string]string{"GPU": "RTX 4090 ×2"}},
		{Salesperson: "李四", MachineQty: 4, TotalAmount: 400, HardwareSummary: map[string]string{"GPU": "L40S ×4"}},
	}
	got := formatFinanceReport(orders)
	want := "装机数量：\n\n张三：5台（3台GPU）\n李四：4台（GPU）\n\n共计：9台（7台GPU）\n金额：800元"
	if got != want {
		t.Fatalf("formatFinanceReport mismatch:\ngot:\n%s\nwant:\n%s", got, want)
	}
}

func TestVivaFullFeatureHeadlessFlow(t *testing.T) {
	m := openDemoApp(t, themeLight)

	var canvas gfx.Canvas
	session, err := headless.Open(newAppConfig(m), &canvas, headless.Options{Scale: 1})
	if err != nil {
		t.Fatalf("headless.Open: %v", err)
	}
	defer session.Close()

	shotDir := os.Getenv("VIVA_POC_SCREENSHOT_DIR")
	maybeShot := func(name string) {
		if shotDir == "" {
			return
		}
		if err := os.MkdirAll(shotDir, 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", shotDir, err)
		}
		if err := session.Screenshot(filepath.Join(shotDir, name)); err != nil {
			t.Logf("screenshot %s skipped/failed: %v", name, err)
		}
	}

	// 1. Current Orders view
	if !session.HasText("当前总单数") || !session.HasText("星云智算") {
		t.Fatalf("expected Current Orders KPI and seeded customer, got: %v", session.Texts())
	}
	if err := session.ClickLabel("快速汇总"); err != nil {
		t.Fatalf("click 快速汇总: %v", err)
	}
	if err := session.Frame(); err != nil {
		t.Fatalf("frame quick summary: %v", err)
	}
	if !session.HasText("按业务：") {
		t.Fatalf("expected quick summary strip")
	}
	maybeShot("01-orders-light.png")

	// 2. Finance Report Modal
	if err := session.ClickLabel("财务汇报"); err != nil {
		t.Fatalf("click 财务汇报: %v", err)
	}
	_ = session.Advance(250 * time.Millisecond)
	if !m.reportModalOpen || !strings.Contains(m.reportText, "装机数量：") {
		t.Fatalf("expected finance report modal with generated text, open=%v", m.reportModalOpen)
	}
	if err := session.ClickLabel("关闭"); err != nil {
		t.Fatalf("close finance report modal: %v", err)
	}
	_ = session.Advance(250 * time.Millisecond)

	// 3. Archive Dialog Modal
	if err := session.ClickLabel("归档并导出 Excel"); err != nil {
		t.Fatalf("click 归档并导出 Excel: %v", err)
	}
	_ = session.Advance(250 * time.Millisecond)
	if !m.archiveDialogOpen {
		t.Fatalf("expected archive dialog modal open")
	}
	if err := session.ClickLabel("取消"); err != nil {
		t.Fatalf("close archive dialog: %v", err)
	}
	_ = session.Advance(250 * time.Millisecond)

	// 4. Order Drawer: Smart Text Parser + Pinyin SmartCombobox
	if err := session.ClickLabel("+ 新建装机单"); err != nil {
		t.Fatalf("click + 新建装机单: %v", err)
	}
	_ = session.Advance(350 * time.Millisecond)
	if !m.drawerOpen {
		t.Fatalf("expected order drawer open")
	}
	if err := session.ClickLabel("粘贴文本识别"); err != nil {
		t.Fatalf("click 粘贴文本识别: %v", err)
	}
	_ = session.Frame()
	if !m.showTextParser {
		t.Fatalf("expected text parser panel visible")
	}
	maybeShot("02-drawer-parser.png")

	if err := session.ClickLabel("收起文本识别"); err != nil {
		t.Fatalf("click 收起文本识别: %v", err)
	}
	if err := session.ClickLabel("业务员"); err != nil {
		t.Fatalf("click 业务员 field: %v", err)
	}
	if err := session.Type("zs"); err != nil {
		t.Fatalf("type pinyin zs: %v", err)
	}
	_ = session.Frame()
	if !m.salespersonCombo.open {
		t.Fatalf("expected salesperson pinyin combobox popover to open on typing 'zs'")
	}
	clickOption(t, session, "张三")
	_ = session.Frame()
	if m.formSalesperson != "张三" {
		t.Fatalf("expected formSalesperson=张三 after clicking option, got %q", m.formSalesperson)
	}
	if err := session.ClickLabel("取消"); err != nil {
		t.Fatalf("click 取消: %v", err)
	}
	_ = session.Advance(350 * time.Millisecond)

	// 5. Stats view
	if err := session.ClickLabel("统计看板"); err != nil {
		t.Fatalf("click 统计看板: %v", err)
	}
	_ = session.Frame()
	if !session.HasText("业务与客户统计看板") {
		t.Fatalf("expected stats heading")
	}
	maybeShot("03-stats-light.png")

	// 6. Archives view + Global Search
	if err := session.ClickLabel("历史归档"); err != nil {
		t.Fatalf("click 历史归档: %v", err)
	}
	_ = session.Frame()
	if !session.HasText("历史归档批次数") {
		t.Fatalf("expected archives KPI heading")
	}
	m.archiveSearchKeyword = "星云智算"
	if err := m.runArchiveGlobalSearch(); err != nil {
		t.Fatalf("runArchiveGlobalSearch: %v", err)
	}
	_ = session.Frame()
	if !m.archiveSearchActive || len(m.archiveSearchOrders) == 0 {
		t.Fatalf("expected cross-archive search results for 星云智算")
	}
	maybeShot("04-archives-search.png")

	// 7. Templates view
	if err := session.ClickLabel("配置模板"); err != nil {
		t.Fatalf("click 配置模板: %v", err)
	}
	_ = session.Frame()
	if !session.HasText("常用配置模板") || !session.HasText("双路 8468 4卡 L40S AI 推理 4U") {
		t.Fatalf("expected seeded template card")
	}
	maybeShot("05-templates-light.png")

	// 8. Settings view (Dict / WebDAV / Backup sub-tabs)
	if err := session.ClickLabel("词库与备份"); err != nil {
		t.Fatalf("click 词库与备份: %v", err)
	}
	_ = session.Frame()
	if !session.HasText("联想词库纠错与管理") {
		t.Fatalf("expected dict sub-tab")
	}
	if err := session.ClickLabel("WebDAV 云同步"); err != nil {
		t.Fatalf("click WebDAV 云同步: %v", err)
	}
	_ = session.Frame()
	if !session.HasText("WebDAV 多设备云同步") {
		t.Fatalf("expected WebDAV sub-tab")
	}
	if err := session.ClickLabel("本地备份与恢复"); err != nil {
		t.Fatalf("click 本地备份与恢复: %v", err)
	}
	_ = session.Frame()
	if !session.HasText("本地数据库与备份恢复（SQLite 单文件）") {
		t.Fatalf("expected backup sub-tab")
	}
	maybeShot("06-settings-backup.png")

	// 9. Dark Theme toggle check
	if err := session.ClickLabel("深色"); err != nil {
		t.Fatalf("click 深色: %v", err)
	}
	_ = session.Frame()
	if err := session.ClickLabel("当前统计"); err != nil {
		t.Fatalf("click 当前统计: %v", err)
	}
	_ = session.Frame()
	maybeShot("07-orders-dark.png")
}

func TestTableHorizontalScrollbarDrag(t *testing.T) {
	m := openDemoApp(t, themeLight)

	var canvas gfx.Canvas
	session, err := headless.Open(newAppConfig(m), &canvas, headless.Options{Scale: 1})
	if err != nil {
		t.Fatalf("headless.Open: %v", err)
	}
	defer session.Close()

	if err := session.Frame(); err != nil {
		t.Fatalf("initial frame: %v", err)
	}
	// Move pointer over the table so Viva reveals the hover scrollbar thumb.
	if err := session.Move(600, 360); err != nil {
		t.Fatalf("move pointer over table: %v", err)
	}
	if err := session.Frame(); err != nil {
		t.Fatalf("frame after hover: %v", err)
	}

	hbar, ok := session.Hit("装机单横向滚动条")
	if !ok || hbar.ID.IsZero() {
		t.Fatalf("expected interactive horizontal scrollbar hit named 装机单横向滚动条, ok=%v hit=%+v", ok, hbar)
	}

	startX := hbar.Bounds.X + 4
	startY := hbar.Bounds.Y + hbar.Bounds.Height/2
	if err := session.Press(startX, startY); err != nil {
		t.Fatalf("press horizontal scrollbar thumb: %v", err)
	}
	if err := session.Move(startX+120, startY); err != nil {
		t.Fatalf("drag horizontal scrollbar thumb: %v", err)
	}
	if err := session.Release(startX+120, startY); err != nil {
		t.Fatalf("release horizontal scrollbar thumb: %v", err)
	}
	if err := session.Frame(); err != nil {
		t.Fatalf("frame after drag: %v", err)
	}
	if m.ordersTable.Scroll.OffsetX <= 0 {
		t.Fatalf("expected ordersTable horizontal scroll OffsetX > 0 after dragging scrollbar, got %v (maxX=%v, bounds=%+v)",
			m.ordersTable.Scroll.OffsetX, m.ordersTable.Scroll.MaxX(), hbar.Bounds)
	}
}

func clickOption(t *testing.T, session *headless.Session, label string) {
	t.Helper()
	hits := session.Snapshot().Hits
	for i := len(hits) - 1; i >= 0; i-- {
		h := hits[i]
		if h.Label == label && h.Role == gfx.RoleOption && !h.ID.IsZero() {
			if err := session.Click(h.Bounds.X+h.Bounds.Width/2, h.Bounds.Y+h.Bounds.Height/2); err != nil {
				t.Fatalf("click option %q: %v", label, err)
			}
			return
		}
	}
	t.Fatalf("no RoleOption hit labeled %q", label)
}

func TestSmartComboboxSelectInsideDrawer(t *testing.T) {
	m := openDemoApp(t, themeLight)

	var canvas gfx.Canvas
	session, err := headless.Open(newAppConfig(m), &canvas, headless.Options{Scale: 1})
	if err != nil {
		t.Fatalf("headless.Open: %v", err)
	}
	defer session.Close()

	if err := session.Frame(); err != nil {
		t.Fatalf("initial frame: %v", err)
	}

	// Open Order Drawer
	if err := session.ClickLabel("+ 新建装机单"); err != nil {
		t.Fatalf("click + 新建装机单: %v", err)
	}
	if err := session.Advance(350 * time.Millisecond); err != nil {
		t.Fatalf("advance drawer open: %v", err)
	}
	if !m.drawerOpen {
		t.Fatalf("expected order drawer open")
	}

	// 1. Mouse click after pinyin typing in Order Drawer
	if err := session.ClickLabel("业务员"); err != nil {
		t.Fatalf("click 业务员: %v", err)
	}
	if err := session.Type("zs"); err != nil {
		t.Fatalf("type zs: %v", err)
	}
	if err := session.Frame(); err != nil {
		t.Fatalf("frame after typing zs: %v", err)
	}
	if !m.salespersonCombo.open {
		t.Fatalf("expected salesperson combobox popover open after typing zs")
	}
	clickOption(t, session, "张三")
	if err := session.Frame(); err != nil {
		t.Fatalf("frame after selecting 张三: %v", err)
	}
	if m.formSalesperson != "张三" || m.salespersonCombo.open {
		t.Fatalf("expected formSalesperson=张三 and popover closed, got %q open=%v", m.formSalesperson, m.salespersonCombo.open)
	}
	if !session.HasText("张三") {
		t.Fatalf("expected text 张三 rendered after selection")
	}

	// 2. Chevron toggle + mouse click in Order Drawer
	if err := session.ClickLabel("展开客户联想"); err != nil {
		t.Fatalf("click 展开客户联想: %v", err)
	}
	if err := session.Frame(); err != nil {
		t.Fatalf("frame after chevron toggle: %v", err)
	}
	if !m.customerCombo.open {
		t.Fatalf("expected customer combobox popover open after chevron click")
	}
	clickOption(t, session, "星云智算")
	if err := session.Frame(); err != nil {
		t.Fatalf("frame after selecting 星云智算: %v", err)
	}
	if m.formCustomer != "星云智算" || m.customerCombo.open {
		t.Fatalf("expected formCustomer=星云智算 and popover closed, got %q open=%v", m.formCustomer, m.customerCombo.open)
	}

	// 3. Keyboard selection (Down + Enter)
	m.formSalesperson = ""
	m.salespersonCombo = SmartComboboxState{}
	if err := session.Frame(); err != nil {
		t.Fatalf("frame after clearing salesperson: %v", err)
	}
	if err := session.ClickLabel("业务员"); err != nil {
		t.Fatalf("click 业务员 for keyboard test: %v", err)
	}
	if err := session.Type("ls"); err != nil {
		t.Fatalf("type ls: %v", err)
	}
	if err := session.Frame(); err != nil {
		t.Fatalf("frame after typing ls: %v", err)
	}
	if !m.salespersonCombo.open {
		t.Fatalf("expected salesperson popover open after typing ls")
	}
	if err := session.Driver().Key(gfx.KeyDown, 0); err != nil {
		t.Fatalf("key down: %v", err)
	}
	if err := session.Driver().Key(gfx.KeyEnter, 0); err != nil {
		t.Fatalf("key enter: %v", err)
	}
	if err := session.Frame(); err != nil {
		t.Fatalf("frame after keyboard select: %v", err)
	}
	if m.formSalesperson != "李四" || m.salespersonCombo.open {
		t.Fatalf("expected formSalesperson=李四 and popover closed after Down+Enter, got %q open=%v", m.formSalesperson, m.salespersonCombo.open)
	}

	// 4. Escape closes Popover before Drawer
	if err := session.ClickLabel("展开客户联想"); err != nil {
		t.Fatalf("click 展开客户联想 for escape test: %v", err)
	}
	if err := session.Frame(); err != nil {
		t.Fatalf("frame before first escape: %v", err)
	}
	if !m.customerCombo.open || !m.drawerOpen {
		t.Fatalf("expected both customer popover and drawer open, got popover=%v drawer=%v", m.customerCombo.open, m.drawerOpen)
	}
	if err := session.Driver().Key(gfx.KeyEscape, 0); err != nil {
		t.Fatalf("first escape: %v", err)
	}
	if err := session.Frame(); err != nil {
		t.Fatalf("frame after first escape: %v", err)
	}
	if m.customerCombo.open || !m.drawerOpen {
		t.Fatalf("expected first Escape to close only popover, got popover=%v drawer=%v", m.customerCombo.open, m.drawerOpen)
	}
	if err := session.Driver().Key(gfx.KeyEscape, 0); err != nil {
		t.Fatalf("second escape: %v", err)
	}
	if err := session.Advance(350 * time.Millisecond); err != nil {
		t.Fatalf("advance after second escape: %v", err)
	}
	if m.drawerOpen {
		t.Fatalf("expected second Escape to close drawer")
	}

	// 5. SmartCombobox inside Template Drawer
	if err := session.ClickLabel("配置模板"); err != nil {
		t.Fatalf("click 配置模板: %v", err)
	}
	if err := session.Frame(); err != nil {
		t.Fatalf("frame templates view: %v", err)
	}
	if err := session.ClickLabel("+ 新建模板"); err != nil {
		t.Fatalf("click + 新建模板: %v", err)
	}
	if err := session.Advance(350 * time.Millisecond); err != nil {
		t.Fatalf("advance template drawer open: %v", err)
	}
	if !m.templateDrawerOpen {
		t.Fatalf("expected template drawer open")
	}
	if err := session.ClickLabel("展开CPU型号联想"); err != nil {
		t.Fatalf("click 展开CPU型号联想: %v", err)
	}
	if err := session.Frame(); err != nil {
		t.Fatalf("frame after CPU chevron click: %v", err)
	}
	var firstCPUOption string
	hits := session.Snapshot().Hits
	for i := len(hits) - 1; i >= 0; i-- {
		if hits[i].Role == gfx.RoleOption && !hits[i].ID.IsZero() {
			firstCPUOption = hits[i].Label
			break
		}
	}
	if firstCPUOption == "" {
		t.Fatalf("expected at least one RoleOption hit in CPU combobox popover inside template drawer")
	}
	clickOption(t, session, firstCPUOption)
	if err := session.Frame(); err != nil {
		t.Fatalf("frame after selecting CPU option: %v", err)
	}
	if m.tplHardwareRows["CPU"][0].modelName == "" || m.tplHardwareRows["CPU"][0].combo.open {
		t.Fatalf("expected template CPU modelName set and popover closed, got %q open=%v",
			m.tplHardwareRows["CPU"][0].modelName, m.tplHardwareRows["CPU"][0].combo.open)
	}
}

func TestOperatorAndSystemWorkflow(t *testing.T) {
	m := openDemoApp(t, themeLight)

	var canvas gfx.Canvas
	session, err := headless.Open(newAppConfig(m), &canvas, headless.Options{Scale: 1})
	if err != nil {
		t.Fatalf("headless.Open: %v", err)
	}
	defer session.Close()

	if err := session.Frame(); err != nil {
		t.Fatalf("initial frame: %v", err)
	}

	// Open Order Drawer and capture screenshot if BUILDBOOK_DRAWER_SHOT is set
	if err := session.ClickLabel("+ 新建装机单"); err != nil {
		t.Fatalf("click + 新建装机单: %v", err)
	}
	if err := session.Advance(500 * time.Millisecond); err != nil {
		t.Fatalf("advance drawer open: %v", err)
	}
	if shotPath := os.Getenv("BUILDBOOK_DRAWER_SHOT"); shotPath != "" {
		if err := session.Screenshot(shotPath); err != nil {
			t.Fatalf("screenshot drawer (empty): %v", err)
		}
	}
	if err := session.ClickLabel("管理操作员"); err != nil {
		t.Fatalf("click 管理操作员: %v", err)
	}
	_ = session.Frame()
	if err := session.ClickLabel("新增操作员"); err != nil {
		t.Fatalf("click 新增操作员: %v", err)
	}
	if err := session.Type("小王"); err != nil {
		t.Fatalf("type 小王: %v", err)
	}
	if err := session.ClickLabel("添加并设默认"); err != nil {
		t.Fatalf("click 添加并设默认: %v", err)
	}
	_ = session.Frame()
	if m.defaultOperator != "小王" || m.formOperator != "小王" {
		t.Fatalf("expected defaultOperator & formOperator = 小王, got default=%q form=%q", m.defaultOperator, m.formOperator)
	}

	// Add second custom operator "小李"
	if err := session.ClickLabel("新增操作员"); err != nil {
		t.Fatalf("click 新增操作员 2: %v", err)
	}
	if err := session.Type("小李"); err != nil {
		t.Fatalf("type 小李: %v", err)
	}
	if err := session.ClickLabel("添加操作员"); err != nil {
		t.Fatalf("click 添加操作员: %v", err)
	}
	if err := session.ClickLabel("完成操作员"); err != nil {
		t.Fatalf("click 完成操作员: %v", err)
	}
	_ = session.Frame()
	if len(m.operatorPresets) != 2 {
		t.Fatalf("expected 2 operator presets, got %v", m.operatorPresets)
	}

	// Close and reopen Order Drawer -> defaultOperator auto-filled
	if err := session.ClickLabel("取消"); err != nil {
		t.Fatalf("click 取消: %v", err)
	}
	_ = session.Advance(350 * time.Millisecond)
	if err := session.ClickLabel("+ 新建装机单"); err != nil {
		t.Fatalf("reopen drawer: %v", err)
	}
	_ = session.Advance(500 * time.Millisecond)
	if m.formOperator != "小王" {
		t.Fatalf("expected defaultOperator 小王 auto-filled on new order, got %q", m.formOperator)
	}
	if shotPath := os.Getenv("BUILDBOOK_DRAWER_SHOT_OPS"); shotPath != "" {
		if err := session.Screenshot(shotPath); err != nil {
			t.Fatalf("screenshot drawer (with operators): %v", err)
		}
	}

	// Switch operator via quick chip
	if err := session.ClickLabel("小李"); err != nil {
		t.Fatalf("click operator chip 小李: %v", err)
	}
	_ = session.Frame()
	if m.formOperator != "小李" {
		t.Fatalf("expected formOperator 小李 after clicking chip, got %q", m.formOperator)
	}

	// Verify System dropdown contains preset "Ubuntu 22.04" and selects it
	if err := session.ClickLabel("展开系统联想"); err != nil {
		t.Fatalf("click 展开系统联想: %v", err)
	}
	_ = session.Frame()
	clickOption(t, session, "Ubuntu 22.04")
	_ = session.Frame()
	if m.formSystem != "Ubuntu 22.04" || m.systemCombo.open {
		t.Fatalf("expected formSystem Ubuntu 22.04 from dropdown, got %q open=%v", m.formSystem, m.systemCombo.open)
	}

	// Also add and select a custom system preset via collapsible manager
	if err := session.ClickLabel("自定义系统"); err != nil {
		t.Fatalf("click 自定义系统: %v", err)
	}
	_ = session.Frame()
	if err := session.ClickLabel("新增系统预设"); err != nil {
		t.Fatalf("click 新增系统预设: %v", err)
	}
	if err := session.Type("Kylin V10"); err != nil {
		t.Fatalf("type Kylin V10: %v", err)
	}
	if err := session.ClickLabel("添加系统"); err != nil {
		t.Fatalf("click 添加系统: %v", err)
	}
	if err := session.ClickLabel("完成系统"); err != nil {
		t.Fatalf("click 完成系统: %v", err)
	}
	_ = session.Frame()
	if m.formSystem != "Kylin V10" {
		t.Fatalf("expected formSystem Kylin V10, got %q", m.formSystem)
	}

	// Save order and verify filter by operator & system
	m.formSalesperson = "张三"
	m.formCustomer = "星云智算"
	m.formMachineQty = "1"
	m.formUnitAmount = "60"
	m.submitOrderForm(false)
	_ = session.Advance(350 * time.Millisecond)
	if m.drawerOpen || m.formError != "" {
		t.Fatalf("expected order saved and drawer closed, open=%v err=%q", m.drawerOpen, m.formError)
	}

	m.filterOperator = "小李"
	m.filterSystem = "Kylin V10"
	_ = session.Frame()
	if len(m.sortedOrders) != 1 || m.sortedOrders[0].Operator != "小李" || m.sortedOrders[0].System != "Kylin V10" {
		t.Fatalf("expected filtered order 小李 / Kylin V10, got %+v", m.sortedOrders)
	}

	// Stats view renders operator breakdown table
	if err := session.ClickLabel("统计看板"); err != nil {
		t.Fatalf("click 统计看板: %v", err)
	}
	_ = session.Frame()
	if !session.HasText("按操作员汇总明细") {
		t.Fatalf("expected 按操作员汇总明细 section in stats view")
	}
	if len(m.analytics.ByOperator) == 0 {
		t.Fatalf("expected non-empty ByOperator analytics")
	}
}
