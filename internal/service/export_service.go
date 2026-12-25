package service

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"unicode/utf8"

	"buildbook/internal/model"
	"github.com/xuri/excelize/v2"
)

const (
	sheetMain    = "装机统计"
	sheetSummary = "业务与客户汇总"
)

// ExportService generates formatted multi-sheet Excel workbooks using excelize/v2.
type ExportService struct{}

// NewExportService creates a new ExportService.
func NewExportService() *ExportService {
	return &ExportService{}
}

type groupSummaryRow struct {
	Name          string
	OrderCount    int
	TotalMachines int
	TotalAmount   float64
}

// ExportOrdersToFile writes orders to filePath with Sheet 1 ("装机统计") and Sheet 2 ("业务与客户汇总").
func (s *ExportService) ExportOrdersToFile(title string, orders []model.OrderDTO, filePath string) error {
	f := excelize.NewFile()
	defer func() { _ = f.Close() }()

	if err := f.SetSheetName("Sheet1", sheetMain); err != nil {
		return fmt.Errorf("rename default sheet: %w", err)
	}
	if _, err := f.NewSheet(sheetSummary); err != nil {
		return fmt.Errorf("create summary sheet: %w", err)
	}

	if err := writeMainSheet(f, title, orders); err != nil {
		return err
	}
	if err := writeSummarySheet(f, orders); err != nil {
		return err
	}

	if err := f.SaveAs(filePath); err != nil {
		return fmt.Errorf("save excel workbook: %w", err)
	}
	return nil
}

func thinBorders() []excelize.Border {
	return []excelize.Border{
		{Type: "left", Color: "CBD5E1", Style: 1},
		{Type: "top", Color: "CBD5E1", Style: 1},
		{Type: "bottom", Color: "CBD5E1", Style: 1},
		{Type: "right", Color: "CBD5E1", Style: 1},
	}
}

func writeMainSheet(f *excelize.File, title string, orders []model.OrderDTO) error {
	sheet := sheetMain
	cleanTitle := strings.TrimSpace(title)
	if cleanTitle == "" {
		cleanTitle = "装机统计"
	}

	borders := thinBorders()

	titleStyle, err := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 14, Color: "1E293B"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"D9E1F2"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
		Border:    borders,
	})
	if err != nil {
		return fmt.Errorf("create title style: %w", err)
	}

	headerStyle, err := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 11, Color: "1E293B"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"EEF2F7"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
		Border:    borders,
	})
	if err != nil {
		return fmt.Errorf("create header style: %w", err)
	}

	centerStyle, err := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Size: 10, Color: "0F172A"},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
		Border:    borders,
	})
	if err != nil {
		return fmt.Errorf("create center style: %w", err)
	}

	hwStyle, err := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Size: 10, Color: "0F172A"},
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center", WrapText: true},
		Border:    borders,
	})
	if err != nil {
		return fmt.Errorf("create hw style: %w", err)
	}

	intStyle, err := f.NewStyle(&excelize.Style{
		Font:         &excelize.Font{Size: 10, Color: "0F172A"},
		Alignment:    &excelize.Alignment{Horizontal: "right", Vertical: "center"},
		Border:       borders,
		CustomNumFmt: strPtr("#,##0"),
	})
	if err != nil {
		return fmt.Errorf("create int style: %w", err)
	}

	moneyStyle, err := f.NewStyle(&excelize.Style{
		Font:         &excelize.Font{Size: 10, Color: "0F172A"},
		Alignment:    &excelize.Alignment{Horizontal: "right", Vertical: "center"},
		Border:       borders,
		CustomNumFmt: strPtr("#,##0.##"),
	})
	if err != nil {
		return fmt.Errorf("create money style: %w", err)
	}

	totalLabelStyle, err := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 11, Color: "0F172A"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"F3F4F6"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
		Border:    borders,
	})
	if err != nil {
		return fmt.Errorf("create total label style: %w", err)
	}

	totalIntStyle, err := f.NewStyle(&excelize.Style{
		Font:         &excelize.Font{Bold: true, Size: 11, Color: "0F172A"},
		Fill:         excelize.Fill{Type: "pattern", Color: []string{"F3F4F6"}, Pattern: 1},
		Alignment:    &excelize.Alignment{Horizontal: "right", Vertical: "center"},
		Border:       borders,
		CustomNumFmt: strPtr("#,##0"),
	})
	if err != nil {
		return fmt.Errorf("create total int style: %w", err)
	}

	totalMoneyStyle, err := f.NewStyle(&excelize.Style{
		Font:         &excelize.Font{Bold: true, Size: 11, Color: "0F172A"},
		Fill:         excelize.Fill{Type: "pattern", Color: []string{"F3F4F6"}, Pattern: 1},
		Alignment:    &excelize.Alignment{Horizontal: "right", Vertical: "center"},
		Border:       borders,
		CustomNumFmt: strPtr("#,##0.##"),
	})
	if err != nil {
		return fmt.Errorf("create total money style: %w", err)
	}

	// Row 1: merged title A1:R1.
	if err := f.MergeCell(sheet, "A1", "R1"); err != nil {
		return err
	}
	if err := f.SetCellValue(sheet, "A1", cleanTitle); err != nil {
		return err
	}
	if err := f.SetCellStyle(sheet, "A1", "R1", titleStyle); err != nil {
		return err
	}
	_ = f.SetRowHeight(sheet, 1, 30)

	// Row 2: exact 18 column headers.
	headers := make([]string, 0, 18)
	headers = append(headers, "日期", "业务", "客户", "操作员", "系统")
	headers = append(headers, model.HardwareCategories...)
	headers = append(headers, "台数", "单台金额", "金额")

	colWidths := make([]float64, 18)
	for i, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 2)
		if err := f.SetCellValue(sheet, cell, h); err != nil {
			return err
		}
		colWidths[i] = math.Max(displayWidth(h)+4, 8)
	}
	if err := f.SetCellStyle(sheet, "A2", "R2", headerStyle); err != nil {
		return err
	}
	_ = f.SetRowHeight(sheet, 2, 24)

	// Rows 3..N: assembly orders.
	startRow := 3
	for idx, o := range orders {
		row := startRow + idx
		summary := o.HardwareSummary
		if len(summary) == 0 {
			summary = model.BuildHardwareSummary(o.HardwareItems)
		}

		_ = f.SetCellValue(sheet, fmt.Sprintf("A%d", row), o.OrderDate)
		_ = f.SetCellValue(sheet, fmt.Sprintf("B%d", row), o.Salesperson)
		_ = f.SetCellValue(sheet, fmt.Sprintf("C%d", row), o.Customer)
		_ = f.SetCellValue(sheet, fmt.Sprintf("D%d", row), o.Operator)
		_ = f.SetCellValue(sheet, fmt.Sprintf("E%d", row), o.System)

		colWidths[0] = math.Max(colWidths[0], displayWidth(o.OrderDate)+3)
		colWidths[1] = math.Max(colWidths[1], displayWidth(o.Salesperson)+4)
		colWidths[2] = math.Max(colWidths[2], displayWidth(o.Customer)+4)
		colWidths[3] = math.Max(colWidths[3], displayWidth(o.Operator)+4)
		colWidths[4] = math.Max(colWidths[4], displayWidth(o.System)+4)

		maxLines := 1
		for catIdx, cat := range model.HardwareCategories {
			colIdx := 6 + catIdx // F=6 .. O=15
			cell, _ := excelize.CoordinatesToCellName(colIdx, row)
			val := summary[cat]
			_ = f.SetCellValue(sheet, cell, val)
			if val != "" {
				w := displayWidth(val) + 3
				colWidths[colIdx-1] = math.Max(colWidths[colIdx-1], w)
				lines := int(math.Ceil(displayWidth(val) / 30.0))
				if lines > maxLines {
					maxLines = lines
				}
			}
		}

		_ = f.SetCellValue(sheet, fmt.Sprintf("P%d", row), o.MachineQty)
		_ = f.SetCellValue(sheet, fmt.Sprintf("Q%d", row), o.UnitAmount)
		_ = f.SetCellFormula(sheet, fmt.Sprintf("R%d", row), fmt.Sprintf("P%d*Q%d", row, row))

		_ = f.SetCellStyle(sheet, fmt.Sprintf("A%d", row), fmt.Sprintf("E%d", row), centerStyle)
		_ = f.SetCellStyle(sheet, fmt.Sprintf("F%d", row), fmt.Sprintf("O%d", row), hwStyle)
		_ = f.SetCellStyle(sheet, fmt.Sprintf("P%d", row), fmt.Sprintf("P%d", row), intStyle)
		_ = f.SetCellStyle(sheet, fmt.Sprintf("Q%d", row), fmt.Sprintf("R%d", row), moneyStyle)

		rowHeight := float64(maxLines)*16 + 8
		if rowHeight < 22 {
			rowHeight = 22
		}
		_ = f.SetRowHeight(sheet, row, rowHeight)
	}

	// Last row: 合计.
	totalRow := startRow + len(orders)
	_ = f.SetCellValue(sheet, fmt.Sprintf("A%d", totalRow), "合计")
	if len(orders) > 0 {
		endDataRow := startRow + len(orders) - 1
		_ = f.SetCellFormula(sheet, fmt.Sprintf("P%d", totalRow), fmt.Sprintf("SUM(P%d:P%d)", startRow, endDataRow))
		_ = f.SetCellFormula(sheet, fmt.Sprintf("R%d", totalRow), fmt.Sprintf("SUM(R%d:R%d)", startRow, endDataRow))
	} else {
		_ = f.SetCellValue(sheet, fmt.Sprintf("P%d", totalRow), 0)
		_ = f.SetCellValue(sheet, fmt.Sprintf("R%d", totalRow), 0)
	}

	_ = f.SetCellStyle(sheet, fmt.Sprintf("A%d", totalRow), fmt.Sprintf("O%d", totalRow), totalLabelStyle)
	_ = f.SetCellStyle(sheet, fmt.Sprintf("P%d", totalRow), fmt.Sprintf("P%d", totalRow), totalIntStyle)
	_ = f.SetCellStyle(sheet, fmt.Sprintf("Q%d", totalRow), fmt.Sprintf("Q%d", totalRow), totalLabelStyle)
	_ = f.SetCellStyle(sheet, fmt.Sprintf("R%d", totalRow), fmt.Sprintf("R%d", totalRow), totalMoneyStyle)
	_ = f.SetRowHeight(sheet, totalRow, 24)

	// Apply bounded column widths.
	for i, w := range colWidths {
		colName, _ := excelize.ColumnNumberToName(i + 1)
		minW, maxW := 9.0, 34.0
		if i == 0 {
			minW, maxW = 12.0, 14.0
		} else if i >= 1 && i <= 4 {
			minW, maxW = 10.0, 22.0
		} else if i >= 15 {
			minW, maxW = 10.0, 16.0
		}
		if w < minW {
			w = minW
		}
		if w > maxW {
			w = maxW
		}
		_ = f.SetColWidth(sheet, colName, colName, w)
	}

	// Freeze top 2 header rows.
	if err := f.SetPanes(sheet, &excelize.Panes{
		Freeze:      true,
		Split:       false,
		XSplit:      0,
		YSplit:      2,
		TopLeftCell: "A3",
		ActivePane:  "bottomLeft",
	}); err != nil {
		return fmt.Errorf("freeze header panes: %w", err)
	}

	return nil
}

func writeSummarySheet(f *excelize.File, orders []model.OrderDTO) error {
	sheet := sheetSummary
	borders := thinBorders()

	titleStyle, err := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 12, Color: "1E293B"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"D9E1F2"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
		Border:    borders,
	})
	if err != nil {
		return err
	}
	headerStyle, err := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 10, Color: "1E293B"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"EEF2F7"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
		Border:    borders,
	})
	if err != nil {
		return err
	}
	textStyle, err := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Size: 10, Color: "0F172A"},
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center"},
		Border:    borders,
	})
	if err != nil {
		return err
	}
	intStyle, err := f.NewStyle(&excelize.Style{
		Font:         &excelize.Font{Size: 10, Color: "0F172A"},
		Alignment:    &excelize.Alignment{Horizontal: "right", Vertical: "center"},
		Border:       borders,
		CustomNumFmt: strPtr("#,##0"),
	})
	if err != nil {
		return err
	}
	moneyStyle, err := f.NewStyle(&excelize.Style{
		Font:         &excelize.Font{Size: 10, Color: "0F172A"},
		Alignment:    &excelize.Alignment{Horizontal: "right", Vertical: "center"},
		Border:       borders,
		CustomNumFmt: strPtr("#,##0.##"),
	})
	if err != nil {
		return err
	}
	totalLabelStyle, err := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 10, Color: "0F172A"},
		Fill:      excelize.Fill{Type: "pattern", Color: []string{"F3F4F6"}, Pattern: 1},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
		Border:    borders,
	})
	if err != nil {
		return err
	}
	totalIntStyle, err := f.NewStyle(&excelize.Style{
		Font:         &excelize.Font{Bold: true, Size: 10, Color: "0F172A"},
		Fill:         excelize.Fill{Type: "pattern", Color: []string{"F3F4F6"}, Pattern: 1},
		Alignment:    &excelize.Alignment{Horizontal: "right", Vertical: "center"},
		Border:       borders,
		CustomNumFmt: strPtr("#,##0"),
	})
	if err != nil {
		return err
	}
	totalMoneyStyle, err := f.NewStyle(&excelize.Style{
		Font:         &excelize.Font{Bold: true, Size: 10, Color: "0F172A"},
		Fill:         excelize.Fill{Type: "pattern", Color: []string{"F3F4F6"}, Pattern: 1},
		Alignment:    &excelize.Alignment{Horizontal: "right", Vertical: "center"},
		Border:       borders,
		CustomNumFmt: strPtr("#,##0.##"),
	})
	if err != nil {
		return err
	}

	bySales := aggregateOrders(orders, func(o model.OrderDTO) string { return o.Salesperson })
	byCust := aggregateOrders(orders, func(o model.OrderDTO) string { return o.Customer })
	byOp := aggregateOrders(orders, func(o model.OrderDTO) string { return o.Operator })

	writeBlock := func(startCol int, blockTitle, nameHeader string, rows []groupSummaryRow) error {
		c1, _ := excelize.ColumnNumberToName(startCol)
		c2, _ := excelize.ColumnNumberToName(startCol + 1)
		c3, _ := excelize.ColumnNumberToName(startCol + 2)
		c4, _ := excelize.ColumnNumberToName(startCol + 3)

		_ = f.MergeCell(sheet, c1+"1", c4+"1")
		_ = f.SetCellValue(sheet, c1+"1", blockTitle)
		_ = f.SetCellStyle(sheet, c1+"1", c4+"1", titleStyle)

		headers := []string{nameHeader, "单数", "总台数", "总金额"}
		for i, h := range headers {
			cell, _ := excelize.CoordinatesToCellName(startCol+i, 2)
			_ = f.SetCellValue(sheet, cell, h)
		}
		_ = f.SetCellStyle(sheet, c1+"2", c4+"2", headerStyle)

		maxNameW := math.Max(displayWidth(nameHeader)+4, 14)
		for idx, r := range rows {
			row := 3 + idx
			_ = f.SetCellValue(sheet, fmt.Sprintf("%s%d", c1, row), r.Name)
			_ = f.SetCellValue(sheet, fmt.Sprintf("%s%d", c2, row), r.OrderCount)
			_ = f.SetCellValue(sheet, fmt.Sprintf("%s%d", c3, row), r.TotalMachines)
			_ = f.SetCellValue(sheet, fmt.Sprintf("%s%d", c4, row), r.TotalAmount)

			_ = f.SetCellStyle(sheet, fmt.Sprintf("%s%d", c1, row), fmt.Sprintf("%s%d", c1, row), textStyle)
			_ = f.SetCellStyle(sheet, fmt.Sprintf("%s%d", c2, row), fmt.Sprintf("%s%d", c3, row), intStyle)
			_ = f.SetCellStyle(sheet, fmt.Sprintf("%s%d", c4, row), fmt.Sprintf("%s%d", c4, row), moneyStyle)

			maxNameW = math.Max(maxNameW, displayWidth(r.Name)+4)
		}

		totalRow := 3 + len(rows)
		_ = f.SetCellValue(sheet, fmt.Sprintf("%s%d", c1, totalRow), "合计")
		if len(rows) > 0 {
			endRow := 3 + len(rows) - 1
			_ = f.SetCellFormula(sheet, fmt.Sprintf("%s%d", c2, totalRow), fmt.Sprintf("SUM(%s3:%s%d)", c2, c2, endRow))
			_ = f.SetCellFormula(sheet, fmt.Sprintf("%s%d", c3, totalRow), fmt.Sprintf("SUM(%s3:%s%d)", c3, c3, endRow))
			_ = f.SetCellFormula(sheet, fmt.Sprintf("%s%d", c4, totalRow), fmt.Sprintf("SUM(%s3:%s%d)", c4, c4, endRow))
		} else {
			_ = f.SetCellValue(sheet, fmt.Sprintf("%s%d", c2, totalRow), 0)
			_ = f.SetCellValue(sheet, fmt.Sprintf("%s%d", c3, totalRow), 0)
			_ = f.SetCellValue(sheet, fmt.Sprintf("%s%d", c4, totalRow), 0)
		}
		_ = f.SetCellStyle(sheet, fmt.Sprintf("%s%d", c1, totalRow), fmt.Sprintf("%s%d", c1, totalRow), totalLabelStyle)
		_ = f.SetCellStyle(sheet, fmt.Sprintf("%s%d", c2, totalRow), fmt.Sprintf("%s%d", c3, totalRow), totalIntStyle)
		_ = f.SetCellStyle(sheet, fmt.Sprintf("%s%d", c4, totalRow), fmt.Sprintf("%s%d", c4, totalRow), totalMoneyStyle)

		if maxNameW > 32 {
			maxNameW = 32
		}
		_ = f.SetColWidth(sheet, c1, c1, maxNameW)
		_ = f.SetColWidth(sheet, c2, c3, 12)
		_ = f.SetColWidth(sheet, c4, c4, 15)
		return nil
	}

	if err := writeBlock(1, "按业务员汇总", "业务员", bySales); err != nil {
		return err
	}
	_ = f.SetColWidth(sheet, "E", "E", 4)
	if err := writeBlock(6, "按客户汇总", "客户", byCust); err != nil {
		return err
	}
	_ = f.SetColWidth(sheet, "J", "J", 4)
	if err := writeBlock(11, "按操作员汇总", "操作员", byOp); err != nil {
		return err
	}

	_ = f.SetRowHeight(sheet, 1, 26)
	_ = f.SetRowHeight(sheet, 2, 22)
	return nil
}

func aggregateOrders(orders []model.OrderDTO, keyFn func(model.OrderDTO) string) []groupSummaryRow {
	buckets := make(map[string]*groupSummaryRow)
	for _, o := range orders {
		key := strings.TrimSpace(keyFn(o))
		if key == "" {
			key = "(未填写)"
		}
		row, ok := buckets[key]
		if !ok {
			row = &groupSummaryRow{Name: key}
			buckets[key] = row
		}
		row.OrderCount++
		row.TotalMachines += o.MachineQty
		row.TotalAmount = model.RoundMoney(row.TotalAmount + o.TotalAmount)
	}
	res := make([]groupSummaryRow, 0, len(buckets))
	for _, r := range buckets {
		res = append(res, *r)
	}
	sort.Slice(res, func(i, j int) bool {
		if res[i].TotalAmount != res[j].TotalAmount {
			return res[i].TotalAmount > res[j].TotalAmount
		}
		if res[i].TotalMachines != res[j].TotalMachines {
			return res[i].TotalMachines > res[j].TotalMachines
		}
		return res[i].Name < res[j].Name
	})
	return res
}

func displayWidth(s string) float64 {
	var width float64
	for _, r := range s {
		if utf8.RuneLen(r) > 1 {
			width += 2
		} else {
			width += 1
		}
	}
	return width
}

func strPtr(s string) *string {
	return &s
}
