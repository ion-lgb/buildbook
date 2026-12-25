package service

import (
	"path/filepath"
	"testing"

	"buildbook/internal/db"
	"buildbook/internal/model"
	"github.com/xuri/excelize/v2"
)

func setupTestServices(t *testing.T) (
	*db.Store,
	*OrderService,
	*ArchiveService,
	*DictService,
	*TemplateService,
	*ExportService,
) {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "test.db")
	store, err := db.Open(dbPath)
	if err != nil {
		t.Fatalf("db.Open: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })

	return store,
		NewOrderService(store),
		NewArchiveService(store),
		NewDictService(store),
		NewTemplateService(store),
		NewExportService()
}

func TestOrderCRUDMultiDiskAndDictSeeding(t *testing.T) {
	_, orders, _, dicts, _, _ := setupTestServices(t)

	// Create order with 3 distinct disk models in one category.
	created, err := orders.CreateOrder(model.SaveOrderReq{
		OrderDate:   "2026-12-01",
		Salesperson: "张三",
		Customer:    "某科技",
		MachineQty:  10,
		UnitAmount:  30,
		HardwareItems: []model.HardwareItemInput{
			{Category: "CPU", ModelName: "8480+", Quantity: 2},
			{Category: "主板", ModelName: "超微 X13DEI", Quantity: 1},
			{Category: "内存", ModelName: "三星 64G", Quantity: 8},
			{Category: "硬盘", ModelName: "三星 PM9A3 1T M.2", Quantity: 1},
			{Category: "硬盘", ModelName: "英特尔 P5520 NVMe U.2", Quantity: 2},
			{Category: "硬盘", ModelName: "希捷 16T 企业级 HDD", Quantity: 4},
		},
	})
	if err != nil {
		t.Fatalf("CreateOrder failed: %v", err)
	}

	if created.TotalAmount != 300 {
		t.Fatalf("expected totalAmount=300, got %v", created.TotalAmount)
	}
	expectedDisk := "三星 PM9A3 1T M.2 / 英特尔 P5520 NVMe U.2 ×2 / 希捷 16T 企业级 HDD ×4"
	if got := created.HardwareSummary["硬盘"]; got != expectedDisk {
		t.Fatalf("unexpected disk summary:\nwant: %s\ngot:  %s", expectedDisk, got)
	}
	if got := created.HardwareSummary["主板"]; got != "超微 X13DEI" {
		t.Fatalf("expected quantity 1 omitted, got %q", got)
	}

	// Verify autocomplete_dict seeded each disk model independently (not concatenated).
	diskDict, err := dicts.ListDictItems(model.HardwareDictType("硬盘"))
	if err != nil {
		t.Fatalf("ListDictItems failed: %v", err)
	}
	if len(diskDict) != 3 {
		t.Fatalf("expected 3 independent disk dict entries, got %d: %+v", len(diskDict), diskDict)
	}

	// Filter by hardware keyword "U.2".
	filtered, err := orders.ListActiveOrders(model.OrderFilter{Keyword: "u.2"})
	if err != nil {
		t.Fatalf("ListActiveOrders filter failed: %v", err)
	}
	if len(filtered.Orders) != 1 || filtered.Summary.TotalMachines != 10 || filtered.Summary.TotalAmount != 300 {
		t.Fatalf("unexpected filtered response: %+v", filtered)
	}

	// Duplicate order returns preset copy with ID=0.
	dup, err := orders.DuplicateOrder(created.ID)
	if err != nil {
		t.Fatalf("DuplicateOrder failed: %v", err)
	}
	if dup.ID != 0 || len(dup.HardwareItems) != 6 {
		t.Fatalf("unexpected duplicate preset: %+v", dup)
	}

	// Update order.
	updated, err := orders.UpdateOrder(created.ID, model.SaveOrderReq{
		OrderDate:   "2026-12-01",
		Salesperson: "张三",
		Customer:    "某科技",
		MachineQty:  3,
		UnitAmount:  30,
		HardwareItems: []model.HardwareItemInput{
			{Category: "CPU", ModelName: "8480+", Quantity: 2},
			{Category: "硬盘", ModelName: "三星 PM9A3 1T M.2", Quantity: 1},
		},
	})
	if err != nil {
		t.Fatalf("UpdateOrder failed: %v", err)
	}
	if updated.TotalAmount != 90 || len(updated.HardwareItems) != 2 {
		t.Fatalf("unexpected updated order: %+v", updated)
	}

	// Delete order.
	if err := orders.DeleteOrder(created.ID); err != nil {
		t.Fatalf("DeleteOrder failed: %v", err)
	}
	afterDel, err := orders.ListActiveOrders(model.OrderFilter{})
	if err != nil {
		t.Fatalf("ListActiveOrders after delete failed: %v", err)
	}
	if len(afterDel.Orders) != 0 {
		t.Fatalf("expected 0 active orders after delete, got %d", len(afterDel.Orders))
	}
}

func TestArchiveAndUnarchiveWorkflow(t *testing.T) {
	_, orders, archives, _, _, _ := setupTestServices(t)

	_, err := orders.CreateOrder(model.SaveOrderReq{
		OrderDate:   "2026-12-01",
		Salesperson: "张三",
		Customer:    "某科技",
		MachineQty:  3,
		UnitAmount:  30,
	})
	if err != nil {
		t.Fatalf("CreateOrder 1 failed: %v", err)
	}
	_, err = orders.CreateOrder(model.SaveOrderReq{
		OrderDate:   "2026-12-15",
		Salesperson: "李四",
		Customer:    "某数据",
		MachineQty:  1,
		UnitAmount:  50,
	})
	if err != nil {
		t.Fatalf("CreateOrder 2 failed: %v", err)
	}

	suggested, err := archives.GetSuggestedArchiveName()
	if err != nil {
		t.Fatalf("GetSuggestedArchiveName failed: %v", err)
	}
	if suggested != "2026-12-01 至 2026-12-15 装机统计" {
		t.Fatalf("unexpected suggested name: %q", suggested)
	}

	batch, err := archives.ArchiveActiveOrders("")
	if err != nil {
		t.Fatalf("ArchiveActiveOrders failed: %v", err)
	}
	if batch.OrderCount != 2 || batch.TotalMachines != 4 || batch.TotalAmount != 140 {
		t.Fatalf("unexpected batch stats: %+v", batch)
	}

	activeAfter, err := orders.ListActiveOrders(model.OrderFilter{})
	if err != nil {
		t.Fatalf("ListActiveOrders failed: %v", err)
	}
	if len(activeAfter.Orders) != 0 {
		t.Fatalf("expected active orders cleared after archive, got %d", len(activeAfter.Orders))
	}

	listResp, err := archives.ListArchives()
	if err != nil {
		t.Fatalf("ListArchives failed: %v", err)
	}
	if len(listResp.Archives) != 1 || listResp.Summary.TotalAmount != 140 {
		t.Fatalf("unexpected archive list response: %+v", listResp)
	}

	detail, err := archives.GetArchiveOrders(batch.ID)
	if err != nil {
		t.Fatalf("GetArchiveOrders failed: %v", err)
	}
	if len(detail.Orders) != 2 || detail.Orders[0].OrderDate != "2026-12-01" {
		t.Fatalf("unexpected archive detail orders: %+v", detail.Orders)
	}

	// Unarchive rollback.
	if err := archives.UnarchiveBatch(batch.ID); err != nil {
		t.Fatalf("UnarchiveBatch failed: %v", err)
	}
	activeRestored, err := orders.ListActiveOrders(model.OrderFilter{})
	if err != nil {
		t.Fatalf("ListActiveOrders after unarchive: %v", err)
	}
	if len(activeRestored.Orders) != 2 {
		t.Fatalf("expected 2 orders back in active list, got %d", len(activeRestored.Orders))
	}
}

func TestDictCorrectionMergeAndTemplateCRUD(t *testing.T) {
	_, orders, _, dicts, templates, _ := setupTestServices(t)

	// Seed "超微 X13DEI" twice and typo "超微 X13DE1" once.
	for i := 0; i < 2; i++ {
		_, err := orders.CreateOrder(model.SaveOrderReq{
			OrderDate:   "2026-12-01",
			Salesperson: "张三",
			Customer:    "某科技",
			MachineQty:  1,
			UnitAmount:  30,
			HardwareItems: []model.HardwareItemInput{
				{Category: "主板", ModelName: "超微 X13DEI", Quantity: 1},
			},
		})
		if err != nil {
			t.Fatalf("CreateOrder %d: %v", i, err)
		}
	}
	_, err := orders.CreateOrder(model.SaveOrderReq{
		OrderDate:   "2026-12-02",
		Salesperson: "张三",
		Customer:    "某科技",
		MachineQty:  1,
		UnitAmount:  30,
		HardwareItems: []model.HardwareItemInput{
			{Category: "主板", ModelName: "超微 X13DE1", Quantity: 1},
		},
	})
	if err != nil {
		t.Fatalf("CreateOrder typo: %v", err)
	}

	mbItems, err := dicts.ListDictItems(model.HardwareDictType("主板"))
	if err != nil || len(mbItems) != 2 {
		t.Fatalf("expected 2 board dict items, got %v (err=%v)", mbItems, err)
	}

	var typoID int64
	for _, it := range mbItems {
		if it.Value == "超微 X13DE1" {
			typoID = it.ID
		}
	}
	if err := dicts.UpdateDictItem(typoID, "超微 X13DEI"); err != nil {
		t.Fatalf("UpdateDictItem merge failed: %v", err)
	}

	mergedItems, err := dicts.ListDictItems(model.HardwareDictType("主板"))
	if err != nil {
		t.Fatalf("ListDictItems after merge: %v", err)
	}
	if len(mergedItems) != 1 || mergedItems[0].UseCount != 3 {
		t.Fatalf("expected merged item with useCount=3, got %+v", mergedItems)
	}

	// Template CRUD.
	tpl, err := templates.SaveTemplate(model.SaveTemplateReq{
		Name:              "标准双路机型",
		DefaultUnitAmount: 35,
		Items: []model.HardwareItemInput{
			{Category: "CPU", ModelName: "8480+", Quantity: 2},
			{Category: "硬盘", ModelName: "三星 PM9A3 1T M.2", Quantity: 2},
		},
	})
	if err != nil {
		t.Fatalf("SaveTemplate failed: %v", err)
	}
	if _, err := templates.SaveTemplate(model.SaveTemplateReq{
		Name: "标准双路机型",
		Items: []model.HardwareItemInput{
			{Category: "CPU", ModelName: "9654", Quantity: 2},
		},
	}); err == nil {
		t.Fatalf("expected duplicate template name error")
	}

	tplList, err := templates.ListTemplates()
	if err != nil || len(tplList) != 1 || tplList[0].ID != tpl.ID {
		t.Fatalf("unexpected template list: %+v (err=%v)", tplList, err)
	}
	if err := templates.DeleteTemplate(tpl.ID); err != nil {
		t.Fatalf("DeleteTemplate failed: %v", err)
	}
}

func TestExportExcelReadBack(t *testing.T) {
	_, ordersSvc, _, _, _, exportSvc := setupTestServices(t)

	_, err := ordersSvc.CreateOrder(model.SaveOrderReq{
		OrderDate:   "2026-12-01",
		Salesperson: "张三",
		Customer:    "某科技",
		Operator:    "小陈",
		System:      "Ubuntu 22.04",
		MachineQty:  3,
		UnitAmount:  30,
		HardwareItems: []model.HardwareItemInput{
			{Category: "CPU", ModelName: "8480+", Quantity: 2},
			{Category: "主板", ModelName: "超微 X13DEI", Quantity: 1},
			{Category: "内存", ModelName: "三星 64G", Quantity: 8},
			{Category: "硬盘", ModelName: "三星 1T M.2", Quantity: 1},
			{Category: "硬盘", ModelName: "英特尔 U.2", Quantity: 2},
			{Category: "硬盘", ModelName: "希捷 16T HDD", Quantity: 4},
			{Category: "电源", ModelName: "2000W", Quantity: 2},
			{Category: "机箱", ModelName: "4U 24盘", Quantity: 1},
			{Category: "GPU", ModelName: "4090", Quantity: 2},
			{Category: "网卡", ModelName: "X710-DA2", Quantity: 1},
			{Category: "阵列卡", ModelName: "9560-16i", Quantity: 1},
			{Category: "其他", ModelName: "导轨", Quantity: 1},
		},
	})
	if err != nil {
		t.Fatalf("CreateOrder 1 failed: %v", err)
	}
	_, err = ordersSvc.CreateOrder(model.SaveOrderReq{
		OrderDate:   "2026-12-02",
		Salesperson: "李四",
		Customer:    "某数据",
		Operator:    "小周",
		System:      "Windows Server 2022",
		MachineQty:  1,
		UnitAmount:  50,
		HardwareItems: []model.HardwareItemInput{
			{Category: "CPU", ModelName: "9654", Quantity: 2},
			{Category: "硬盘", ModelName: "致态 2T M.2", Quantity: 2},
		},
	})
	if err != nil {
		t.Fatalf("CreateOrder 2 failed: %v", err)
	}

	exportOrders, err := ordersSvc.ListActiveOrdersForExport(model.OrderFilter{})
	if err != nil {
		t.Fatalf("ListActiveOrdersForExport failed: %v", err)
	}

	outPath := filepath.Join(t.TempDir(), "report.xlsx")
	title := "装机统计（2026-12-01 至 2026-12-02）"
	if err := exportSvc.ExportOrdersToFile(title, exportOrders, outPath); err != nil {
		t.Fatalf("ExportOrdersToFile failed: %v", err)
	}

	f, err := excelize.OpenFile(outPath)
	if err != nil {
		t.Fatalf("excelize.OpenFile failed: %v", err)
	}
	defer f.Close()

	// Verify Sheet 1 title and exact 16 headers.
	a1, _ := f.GetCellValue(sheetMain, "A1")
	if a1 != title {
		t.Fatalf("unexpected A1 title: %q", a1)
	}

	expectedHeaders := []string{
		"日期", "业务", "客户", "操作员", "系统",
		"CPU", "主板", "内存", "硬盘", "电源", "机箱", "GPU", "网卡", "阵列卡", "其他",
		"台数", "单台金额", "金额",
	}
	for i, want := range expectedHeaders {
		cell, _ := excelize.CoordinatesToCellName(i+1, 2)
		got, _ := f.GetCellValue(sheetMain, cell)
		if got != want {
			t.Fatalf("header %s: want %q, got %q", cell, want, got)
		}
	}

	// Verify operator & system cells D3 / E3.
	d3, _ := f.GetCellValue(sheetMain, "D3")
	e3, _ := f.GetCellValue(sheetMain, "E3")
	if d3 != "小陈" || e3 != "Ubuntu 22.04" {
		t.Fatalf("unexpected operator/system cells: D3=%q E3=%q", d3, e3)
	}

	// Verify multi-disk cell I3.
	i3, _ := f.GetCellValue(sheetMain, "I3")
	wantI3 := "三星 1T M.2 / 英特尔 U.2 ×2 / 希捷 16T HDD ×4"
	if i3 != wantI3 {
		t.Fatalf("I3 disk string: want %q, got %q", wantI3, i3)
	}

	// Verify formulas on row 3 and total row 5.
	r3Formula, _ := f.GetCellFormula(sheetMain, "R3")
	if r3Formula != "P3*Q3" {
		t.Fatalf("expected R3 formula P3*Q3, got %q", r3Formula)
	}
	a5, _ := f.GetCellValue(sheetMain, "A5")
	p5Formula, _ := f.GetCellFormula(sheetMain, "P5")
	r5Formula, _ := f.GetCellFormula(sheetMain, "R5")
	if a5 != "合计" || p5Formula != "SUM(P3:P4)" || r5Formula != "SUM(R3:R4)" {
		t.Fatalf("unexpected total row: A5=%q P5=%q R5=%q", a5, p5Formula, r5Formula)
	}

	// Verify Sheet 2 ("业务与客户汇总") exists and has expected blocks & SUM formulas.
	salesTitle, _ := f.GetCellValue(sheetSummary, "A1")
	custTitle, _ := f.GetCellValue(sheetSummary, "F1")
	opTitle, _ := f.GetCellValue(sheetSummary, "K1")
	if salesTitle != "按业务员汇总" || custTitle != "按客户汇总" || opTitle != "按操作员汇总" {
		t.Fatalf("unexpected summary titles: %q / %q / %q", salesTitle, custTitle, opTitle)
	}
	salesSumFormula, _ := f.GetCellFormula(sheetSummary, "D5")
	if salesSumFormula != "SUM(D3:D4)" {
		t.Fatalf("expected summary D5 formula SUM(D3:D4), got %q", salesSumFormula)
	}
}

func TestArchiveRenameSearchMultiAndStatsAndDictSync(t *testing.T) {
	store, ordersSvc, archiveSvc, dictSvc, _, _ := setupTestServices(t)
	statsSvc := NewStatsService(store)

	// Batch 1 orders: 1 GPU order + 1 non-GPU order.
	_, err := ordersSvc.CreateOrder(model.SaveOrderReq{
		OrderDate:   "2026-11-10",
		Salesperson: "高陈龙",
		Customer:    "甲科技",
		MachineQty:  2,
		UnitAmount:  40,
		HardwareItems: []model.HardwareItemInput{
			{Category: "CPU", ModelName: "8480+", Quantity: 2},
			{Category: "GPU", ModelName: "4090", Quantity: 2},
		},
	})
	if err != nil {
		t.Fatalf("CreateOrder 1: %v", err)
	}
	batch1, err := archiveSvc.ArchiveActiveOrders("11月上旬")
	if err != nil {
		t.Fatalf("ArchiveActiveOrders 1: %v", err)
	}

	// Rename archive.
	renamed, err := archiveSvc.RenameArchive(batch1.ID, "2026年11月上旬结算")
	if err != nil {
		t.Fatalf("RenameArchive: %v", err)
	}
	if renamed.Name != "2026年11月上旬结算" {
		t.Fatalf("unexpected renamed archive: %+v", renamed)
	}

	// Batch 2 orders: typo "409O" (letter O instead of 0) to test DictSync.
	_, err = ordersSvc.CreateOrder(model.SaveOrderReq{
		OrderDate:   "2026-12-01",
		Salesperson: "黄文潮",
		Customer:    "乙数据",
		MachineQty:  3,
		UnitAmount:  50,
		HardwareItems: []model.HardwareItemInput{
			{Category: "GPU", ModelName: "409O", Quantity: 4},
		},
	})
	if err != nil {
		t.Fatalf("CreateOrder 2: %v", err)
	}
	batch2, err := archiveSvc.ArchiveActiveOrders("2026年12月第一批")
	if err != nil {
		t.Fatalf("ArchiveActiveOrders 2: %v", err)
	}

	// Dict sync: fix "409O" -> "4090" with syncOrders=true.
	gpuDict, err := dictSvc.ListDictItems(model.HardwareDictType("GPU"))
	if err != nil {
		t.Fatalf("ListDictItems GPU: %v", err)
	}
	var typoID int64
	for _, it := range gpuDict {
		if it.Value == "409O" {
			typoID = it.ID
		}
	}
	if typoID == 0 {
		t.Fatalf("expected to find typo 409O in GPU dict")
	}
	if err := dictSvc.UpdateDictItemWithSync(typoID, "4090", true); err != nil {
		t.Fatalf("UpdateDictItemWithSync: %v", err)
	}

	// Search archived orders for "4090" -> should find BOTH orders now!
	searchRes, err := archiveSvc.SearchArchivedOrders(model.OrderFilter{Keyword: "4090"})
	if err != nil {
		t.Fatalf("SearchArchivedOrders: %v", err)
	}
	if len(searchRes.Orders) != 2 || searchRes.Summary.TotalMachines != 5 || searchRes.Summary.TotalAmount != 230 {
		t.Fatalf("unexpected search results after dict sync: %+v", searchRes)
	}
	if searchRes.Orders[0].ArchiveName == "" {
		t.Fatalf("expected ArchiveName populated on search results")
	}

	// Multi-archive query.
	selectedArchives, multiOrders, err := archiveSvc.GetMultiArchiveOrders([]int64{batch1.ID, batch2.ID})
	if err != nil {
		t.Fatalf("GetMultiArchiveOrders: %v", err)
	}
	if len(selectedArchives) != 2 || len(multiOrders) != 2 {
		t.Fatalf("expected 2 archives and 2 orders, got %d / %d", len(selectedArchives), len(multiOrders))
	}

	// Add an active non-GPU order and verify StatsService across scopes.
	_, err = ordersSvc.CreateOrder(model.SaveOrderReq{
		OrderDate:   "2026-12-03",
		Salesperson: "张泽松",
		Customer:    "丙云",
		MachineQty:  4,
		UnitAmount:  30,
		HardwareItems: []model.HardwareItemInput{
			{Category: "CPU", ModelName: "9654", Quantity: 2},
		},
	})
	if err != nil {
		t.Fatalf("CreateOrder 3: %v", err)
	}

	allStats, err := statsSvc.GetAnalytics("all")
	if err != nil {
		t.Fatalf("GetAnalytics(all): %v", err)
	}
	if allStats.Summary.TotalMachines != 9 || allStats.GpuMachines != 5 || allStats.Summary.TotalAmount != 350 {
		t.Fatalf("unexpected allStats: %+v", allStats)
	}
	if len(allStats.Trends) != 2 || allStats.Trends[0].GpuMachines != 2 || allStats.Trends[1].GpuMachines != 3 {
		t.Fatalf("unexpected trends: %+v", allStats.Trends)
	}

	activeStats, err := statsSvc.GetAnalytics("active")
	if err != nil {
		t.Fatalf("GetAnalytics(active): %v", err)
	}
	if activeStats.Summary.TotalMachines != 4 || activeStats.GpuMachines != 0 {
		t.Fatalf("unexpected activeStats: %+v", activeStats)
	}
}

func TestPartialArchiveBatchDeleteAndHistoricalDuplicate(t *testing.T) {
	_, orderSvc, archiveSvc, _, _, _ := setupTestServices(t)

	o1, err := orderSvc.CreateOrder(model.SaveOrderReq{
		OrderDate:   "2026-12-01",
		Salesperson: "张三",
		Customer:    "甲公司",
		MachineQty:  2,
		UnitAmount:  30,
		HardwareItems: []model.HardwareItemInput{
			{Category: "CPU", ModelName: "4314", Quantity: 2},
		},
	})
	if err != nil {
		t.Fatalf("CreateOrder 1: %v", err)
	}
	o2, err := orderSvc.CreateOrder(model.SaveOrderReq{
		OrderDate:   "2026-12-05",
		Salesperson: "李四",
		Customer:    "乙公司",
		MachineQty:  3,
		UnitAmount:  50,
		HardwareItems: []model.HardwareItemInput{
			{Category: "GPU", ModelName: "RTX 4090", Quantity: 2},
		},
	})
	if err != nil {
		t.Fatalf("CreateOrder 2: %v", err)
	}
	o3, err := orderSvc.CreateOrder(model.SaveOrderReq{
		OrderDate:   "2026-12-10",
		Salesperson: "王五",
		Customer:    "丙公司",
		MachineQty:  4,
		UnitAmount:  40,
		HardwareItems: []model.HardwareItemInput{
			{Category: "CPU", ModelName: "8480+", Quantity: 2},
		},
	})
	if err != nil {
		t.Fatalf("CreateOrder 3: %v", err)
	}

	// Suggested name for selected subset
	suggested, err := archiveSvc.GetSuggestedArchiveNameForOrders([]int64{o1.ID, o2.ID})
	if err != nil {
		t.Fatalf("GetSuggestedArchiveNameForOrders: %v", err)
	}
	if suggested != "2026-12-01 至 2026-12-05 装机统计" {
		t.Fatalf("unexpected suggested partial name: %q", suggested)
	}

	// Export subset check
	exportSubset, err := orderSvc.ListActiveOrdersByIDsForExport([]int64{o2.ID, o1.ID})
	if err != nil {
		t.Fatalf("ListActiveOrdersByIDsForExport: %v", err)
	}
	if len(exportSubset) != 2 || exportSubset[0].ID != o1.ID || exportSubset[1].ID != o2.ID {
		t.Fatalf("expected chronological subset [o1, o2], got %+v", exportSubset)
	}

	// Partial archive of o1 and o2, leaving o3 active
	batch, err := archiveSvc.ArchiveSelectedOrders("上半月结算", []int64{o1.ID, o2.ID})
	if err != nil {
		t.Fatalf("ArchiveSelectedOrders: %v", err)
	}
	if batch.OrderCount != 2 || batch.TotalMachines != 5 || batch.TotalAmount != 210 {
		t.Fatalf("unexpected partial archive summary: %+v", batch)
	}
	if batch.StartDate != "2026-12-01" || batch.EndDate != "2026-12-05" {
		t.Fatalf("unexpected partial archive date span: %+v", batch)
	}

	activeAfter, err := orderSvc.ListActiveOrders(model.OrderFilter{})
	if err != nil {
		t.Fatalf("ListActiveOrders after partial archive: %v", err)
	}
	if len(activeAfter.Orders) != 1 || activeAfter.Orders[0].ID != o3.ID {
		t.Fatalf("expected only o3 active, got %+v", activeAfter.Orders)
	}

	// Historical order duplicate (reuse archived o2)
	dup, err := orderSvc.DuplicateOrder(o2.ID)
	if err != nil {
		t.Fatalf("DuplicateOrder archived: %v", err)
	}
	if dup.ID != 0 || dup.ArchiveID != nil || dup.Salesperson != "李四" || len(dup.HardwareItems) != 1 {
		t.Fatalf("unexpected duplicate of archived order: %+v", dup)
	}

	// Unarchive batch returns o1 & o2 alongside o3
	if err := archiveSvc.UnarchiveBatch(batch.ID); err != nil {
		t.Fatalf("UnarchiveBatch: %v", err)
	}
	activeRestored, err := orderSvc.ListActiveOrders(model.OrderFilter{})
	if err != nil {
		t.Fatalf("ListActiveOrders after unarchive: %v", err)
	}
	if len(activeRestored.Orders) != 3 {
		t.Fatalf("expected 3 active orders after unarchive, got %d", len(activeRestored.Orders))
	}

	// Batch delete o1 and o3
	deletedCount, err := orderSvc.DeleteOrdersBatch([]int64{o1.ID, o3.ID})
	if err != nil {
		t.Fatalf("DeleteOrdersBatch: %v", err)
	}
	if deletedCount != 2 {
		t.Fatalf("expected 2 deleted, got %d", deletedCount)
	}
	activeFinal, err := orderSvc.ListActiveOrders(model.OrderFilter{})
	if err != nil {
		t.Fatalf("ListActiveOrders after batch delete: %v", err)
	}
	if len(activeFinal.Orders) != 1 || activeFinal.Orders[0].ID != o2.ID {
		t.Fatalf("expected only o2 remaining, got %+v", activeFinal.Orders)
	}
}

func TestOperatorAndSystemCRUDFilterDictSyncAndStats(t *testing.T) {
	store, ordersSvc, _, dictSvc, _, _ := setupTestServices(t)
	statsSvc := NewStatsService(store)

	_, err := ordersSvc.CreateOrder(model.SaveOrderReq{
		OrderDate:   "2026-12-10",
		Salesperson: "张三",
		Customer:    "甲科技",
		Operator:    "小陈",
		System:      "Ubtunu 22.04",
		MachineQty:  2,
		UnitAmount:  50,
	})
	if err != nil {
		t.Fatalf("CreateOrder 1: %v", err)
	}
	_, err = ordersSvc.CreateOrder(model.SaveOrderReq{
		OrderDate:   "2026-12-11",
		Salesperson: "李四",
		Customer:    "乙数据",
		Operator:    "小周",
		System:      "ESXi 8.0",
		MachineQty:  3,
		UnitAmount:  40,
	})
	if err != nil {
		t.Fatalf("CreateOrder 2: %v", err)
	}

	// Filter by operator and system
	byOp, err := ordersSvc.ListActiveOrders(model.OrderFilter{Operator: "小陈"})
	if err != nil || len(byOp.Orders) != 1 || byOp.Orders[0].Operator != "小陈" {
		t.Fatalf("filter by operator failed: %+v err=%v", byOp, err)
	}
	bySys, err := ordersSvc.ListActiveOrders(model.OrderFilter{System: "esxi"})
	if err != nil || len(bySys.Orders) != 1 || bySys.Orders[0].System != "ESXi 8.0" {
		t.Fatalf("filter by system failed: %+v err=%v", bySys, err)
	}
	byKw, err := ordersSvc.ListActiveOrders(model.OrderFilter{Keyword: "小周"})
	if err != nil || len(byKw.Orders) != 1 || byKw.Orders[0].Operator != "小周" {
		t.Fatalf("keyword search for operator failed: %+v err=%v", byKw, err)
	}

	// Dict sync for operator & system
	opItems, err := dictSvc.ListDictItems(model.DictTypeOperator)
	if err != nil || len(opItems) != 2 {
		t.Fatalf("expected 2 operator dict items, got %+v err=%v", opItems, err)
	}
	for _, it := range opItems {
		if it.Value == "小陈" {
			if err := dictSvc.UpdateDictItemWithSync(it.ID, "陈工", true); err != nil {
				t.Fatalf("sync operator dict failed: %v", err)
			}
		}
	}
	sysItems, err := dictSvc.ListDictItems(model.DictTypeSystem)
	if err != nil || len(sysItems) != 2 {
		t.Fatalf("expected 2 system dict items, got %+v err=%v", sysItems, err)
	}
	for _, it := range sysItems {
		if it.Value == "Ubtunu 22.04" {
			if err := dictSvc.UpdateDictItemWithSync(it.ID, "Ubuntu 22.04", true); err != nil {
				t.Fatalf("sync system dict failed: %v", err)
			}
		}
	}

	synced, err := ordersSvc.ListActiveOrders(model.OrderFilter{Operator: "陈工", System: "Ubuntu 22.04"})
	if err != nil || len(synced.Orders) != 1 {
		t.Fatalf("expected synced order for 陈工 / Ubuntu 22.04, got %+v err=%v", synced, err)
	}

	// Stats breakdown by operator
	analytics, err := statsSvc.GetAnalytics("active")
	if err != nil {
		t.Fatalf("GetAnalytics failed: %v", err)
	}
	if len(analytics.ByOperator) != 2 || analytics.ByOperator[0].Name != "小周" || analytics.ByOperator[1].Name != "陈工" {
		t.Fatalf("unexpected ByOperator stats: %+v", analytics.ByOperator)
	}
}
