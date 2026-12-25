package service

import (
	"path/filepath"
	"testing"

	"buildbook/internal/model"
	"github.com/xuri/excelize/v2"
)

func TestParseHardwareCellEdgeCases(t *testing.T) {
	// Multi-disk formatted string
	disks := ParseHardwareCell("硬盘", "三星 PM9A3 1T M.2 / 英特尔 P5520 NVMe U.2 ×2 / 希捷 16T 企业级 HDD ×4")
	if len(disks) != 3 {
		t.Fatalf("expected 3 disk items, got %d: %+v", len(disks), disks)
	}
	if disks[0].ModelName != "三星 PM9A3 1T M.2" || disks[0].Quantity != 1 {
		t.Fatalf("unexpected first disk: %+v", disks[0])
	}
	if disks[1].ModelName != "英特尔 P5520 NVMe U.2" || disks[1].Quantity != 2 {
		t.Fatalf("unexpected second disk: %+v", disks[1])
	}
	if disks[2].ModelName != "希捷 16T 企业级 HDD" || disks[2].Quantity != 4 {
		t.Fatalf("unexpected third disk: %+v", disks[2])
	}

	// CPU with '+' in model name must NOT split
	cpus := ParseHardwareCell("CPU", "8480+ ×2")
	if len(cpus) != 1 || cpus[0].ModelName != "8480+" || cpus[0].Quantity != 2 {
		t.Fatalf("CPU '+' should not split: %+v", cpus)
	}

	// Plus with spaces on both sides DOES split
	plusDisks := ParseHardwareCell("硬盘", "960G M.2 *1 + 16T HDD *4")
	if len(plusDisks) != 2 || plusDisks[0].ModelName != "960G M.2" || plusDisks[0].Quantity != 1 ||
		plusDisks[1].ModelName != "16T HDD" || plusDisks[1].Quantity != 4 {
		t.Fatalf("unexpected spaced plus split: %+v", plusDisks)
	}

	// PCIe x16 must NOT be misparsed as quantity 16
	nics := ParseHardwareCell("网卡", "Mellanox CX6 双口 100G PCIe x16")
	if len(nics) != 1 || nics[0].ModelName != "Mellanox CX6 双口 100G PCIe x16" || nics[0].Quantity != 1 {
		t.Fatalf("PCIe x16 misparsed: %+v", nics)
	}

	// Leading quantity
	mems := ParseHardwareCell("内存", "8*三星 64G DDR5")
	if len(mems) != 1 || mems[0].ModelName != "三星 64G DDR5" || mems[0].Quantity != 8 {
		t.Fatalf("unexpected leading qty parse: %+v", mems)
	}

	// Empty / dash / none
	if got := ParseHardwareCell("GPU", "-"); len(got) != 0 {
		t.Fatalf("expected nil for '-', got %+v", got)
	}
	if got := ParseHardwareCell("GPU", "无"); len(got) != 0 {
		t.Fatalf("expected nil for '无', got %+v", got)
	}
}

func TestExcelExportImportRoundTrip(t *testing.T) {
	store, orderSvc, archiveSvc, dictSvc, _, exportSvc := setupTestServices(t)
	importSvc := NewImportService(store)

	o1, err := orderSvc.CreateOrder(model.SaveOrderReq{
		OrderDate:   "2026-12-01",
		Salesperson: "张三",
		Customer:    "某科技",
		Operator:    "小陈",
		System:      "Ubuntu 22.04",
		MachineQty:  2,
		UnitAmount:  50,
		HardwareItems: []model.HardwareItemInput{
			{Category: "CPU", ModelName: "8480+", Quantity: 2},
			{Category: "硬盘", ModelName: "三星 PM9A3 1T M.2", Quantity: 1},
			{Category: "硬盘", ModelName: "希捷 16T HDD", Quantity: 4},
			{Category: "GPU", ModelName: "RTX 4090", Quantity: 4},
		},
	})
	if err != nil {
		t.Fatalf("CreateOrder 1: %v", err)
	}
	o2, err := orderSvc.CreateOrder(model.SaveOrderReq{
		OrderDate:   "2026-12-05",
		Salesperson: "李四",
		Customer:    "某高校",
		Operator:    "小周",
		System:      "Windows Server 2022",
		MachineQty:  3,
		UnitAmount:  30,
		HardwareItems: []model.HardwareItemInput{
			{Category: "CPU", ModelName: "4314", Quantity: 2},
			{Category: "网卡", ModelName: "Intel X710 PCIe x8", Quantity: 1},
		},
	})
	if err != nil {
		t.Fatalf("CreateOrder 2: %v", err)
	}

	xlsxPath := filepath.Join(t.TempDir(), "roundtrip.xlsx")
	if err := exportSvc.ExportOrdersToFile("2026-12 装机统计", []model.OrderDTO{o1, o2}, xlsxPath); err != nil {
		t.Fatalf("ExportOrdersToFile: %v", err)
	}

	preview, err := importSvc.PreviewExcelFile(xlsxPath)
	if err != nil {
		t.Fatalf("PreviewExcelFile: %v", err)
	}
	if preview.SheetName != sheetMain {
		t.Fatalf("expected sheet %q, got %q", sheetMain, preview.SheetName)
	}
	if preview.TotalRows != 2 || preview.ValidCount != 2 || preview.ErrorCount != 0 {
		t.Fatalf("unexpected preview counts (summary row should be skipped): %+v", preview)
	}
	if preview.TotalMachines != 5 || preview.TotalAmount != 190 {
		t.Fatalf("unexpected preview totals: %+v", preview)
	}
	if preview.SuggestedArchiveName != "2026-12-01 至 2026-12-05 装机统计" {
		t.Fatalf("unexpected suggested archive name: %q", preview.SuggestedArchiveName)
	}

	// Verify operator & system preserved on round-trip preview
	if preview.Rows[0].Operator != "小陈" || preview.Rows[0].System != "Ubuntu 22.04" {
		t.Fatalf("unexpected row1 operator/system: %+v", preview.Rows[0])
	}

	// Verify multi-disk row preserved cleanly
	if len(preview.Rows[0].HardwareItems) != 4 {
		t.Fatalf("expected 4 hardware items on row 1, got %+v", preview.Rows[0].HardwareItems)
	}

	// Test Commit in "active" mode on a fresh store
	store2, orderSvc2, archiveSvc2, dictSvc2, _, _ := setupTestServices(t)
	importSvc2 := NewImportService(store2)

	reqs := make([]model.SaveOrderReq, 0, len(preview.Rows))
	for _, r := range preview.Rows {
		reqs = append(reqs, model.SaveOrderReq{
			OrderDate:     r.OrderDate,
			Salesperson:   r.Salesperson,
			Customer:      r.Customer,
			Operator:      r.Operator,
			System:        r.System,
			MachineQty:    r.MachineQty,
			UnitAmount:    r.UnitAmount,
			HardwareItems: r.HardwareItems,
		})
	}

	resActive, err := importSvc2.CommitExcelImport(model.ExcelImportReq{
		Orders:     reqs,
		TargetMode: "active",
	})
	if err != nil {
		t.Fatalf("CommitExcelImport active: %v", err)
	}
	if resActive.ImportedCount != 2 || resActive.TotalMachines != 5 || resActive.TotalAmount != 190 || resActive.Archive != nil {
		t.Fatalf("unexpected active import result: %+v", resActive)
	}

	activeList, err := orderSvc2.ListActiveOrders(model.OrderFilter{})
	if err != nil {
		t.Fatalf("ListActiveOrders: %v", err)
	}
	if len(activeList.Orders) != 2 || activeList.Summary.TotalAmount != 190 {
		t.Fatalf("unexpected active list after import: %+v", activeList)
	}

	// Dictionary should have independent disk models
	diskDict, err := dictSvc2.ListDictItems(model.HardwareDictType("硬盘"))
	if err != nil {
		t.Fatalf("ListDictItems: %v", err)
	}
	if len(diskDict) != 2 {
		t.Fatalf("expected 2 independent disk dict entries, got %+v", diskDict)
	}

	// Test Commit in "archive" mode on the first store
	_ = dictSvc
	resArchive, err := importSvc.CommitExcelImport(model.ExcelImportReq{
		Orders:      reqs,
		TargetMode:  "archive",
		ArchiveName: "历史补录批次",
	})
	if err != nil {
		t.Fatalf("CommitExcelImport archive: %v", err)
	}
	if resArchive.Archive == nil || resArchive.Archive.Name != "历史补录批次" || resArchive.Archive.OrderCount != 2 {
		t.Fatalf("unexpected archive import result: %+v", resArchive)
	}

	archives, err := archiveSvc.ListArchives()
	if err != nil {
		t.Fatalf("ListArchives: %v", err)
	}
	if len(archives.Archives) != 1 || archives.Archives[0].TotalAmount != 190 {
		t.Fatalf("unexpected archives after archive import: %+v", archives)
	}
	_ = archiveSvc2
}

func TestMessyExcelImportPreview(t *testing.T) {
	store, _, _, _, _, _ := setupTestServices(t)
	importSvc := NewImportService(store)

	f := excelize.NewFile()
	defer func() { _ = f.Close() }()

	sheet := "Sheet1"
	// Custom header row at row 2 with aliases & different column order
	headers := []string{"客户名称", "装机日期", "业务员", "显卡", "RAID卡", "台数", "总金额"}
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 2)
		_ = f.SetCellValue(sheet, cell, h)
	}
	// Row 3: missing machineQty (defaults to 1 with warning), unitAmount inferred from 总金额
	_ = f.SetCellValue(sheet, "A3", "甲公司")
	_ = f.SetCellValue(sheet, "B3", "2026/12/2")
	_ = f.SetCellValue(sheet, "C3", "王五")
	_ = f.SetCellValue(sheet, "D3", "RTX 4090 *2")
	_ = f.SetCellValue(sheet, "E3", "9560-8i")
	_ = f.SetCellValue(sheet, "F3", "")
	_ = f.SetCellValue(sheet, "G3", "¥80")

	// Row 4: missing customer -> invalid row
	_ = f.SetCellValue(sheet, "A4", "")
	_ = f.SetCellValue(sheet, "B4", "2026年12月3日")
	_ = f.SetCellValue(sheet, "C4", "王五")
	_ = f.SetCellValue(sheet, "F4", "2")
	_ = f.SetCellValue(sheet, "G4", "100")

	// Row 5: summary row -> should be skipped
	_ = f.SetCellValue(sheet, "A5", "合计")
	_ = f.SetCellValue(sheet, "F5", "2")

	path := filepath.Join(t.TempDir(), "messy.xlsx")
	if err := f.SaveAs(path); err != nil {
		t.Fatalf("SaveAs: %v", err)
	}

	preview, err := importSvc.PreviewExcelFile(path)
	if err != nil {
		t.Fatalf("PreviewExcelFile: %v", err)
	}
	if preview.TotalRows != 2 || preview.ValidCount != 1 || preview.ErrorCount != 1 {
		t.Fatalf("unexpected messy preview counts: %+v", preview)
	}

	row1 := preview.Rows[0]
	if !row1.Valid || row1.OrderDate != "2026-12-02" || row1.MachineQty != 1 || row1.UnitAmount != 80 || row1.TotalAmount != 80 {
		t.Fatalf("unexpected row1: %+v", row1)
	}
	if len(row1.Warnings) < 2 {
		t.Fatalf("expected >=2 warnings (qty default + unit inferred), got %+v", row1.Warnings)
	}
	if row1.HardwareSummary["GPU"] != "RTX 4090 ×2" || row1.HardwareSummary["阵列卡"] != "9560-8i" {
		t.Fatalf("unexpected hardware summary on row1: %+v", row1.HardwareSummary)
	}

	row2 := preview.Rows[1]
	if row2.Valid || row2.OrderDate != "2026-12-03" || len(row2.Errors) == 0 {
		t.Fatalf("expected invalid row2 with errors, got %+v", row2)
	}
	// Legacy sheet without operator/system columns still imports with empty strings.
	if row1.Operator != "" || row1.System != "" {
		t.Fatalf("expected empty operator/system on legacy sheet, got op=%q sys=%q", row1.Operator, row1.System)
	}
}
