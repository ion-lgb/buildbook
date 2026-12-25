package service

import (
	"database/sql"
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"buildbook/internal/db"
	"buildbook/internal/model"
	"github.com/xuri/excelize/v2"
)

// ImportService parses and commits Excel assembly order workbooks into BuildBook.
type ImportService struct {
	store *db.Store
}

// NewImportService creates a new ImportService backed by store.
func NewImportService(store *db.Store) *ImportService {
	return &ImportService{store: store}
}

type columnMap struct {
	orderDate   int
	salesperson int
	customer    int
	operator    int
	systemName  int
	machineQty  int
	unitAmount  int
	totalAmount int
	hardware    map[string]int
}

func newColumnMap() columnMap {
	return columnMap{
		orderDate:   -1,
		salesperson: -1,
		customer:    -1,
		operator:    -1,
		systemName:  -1,
		machineQty:  -1,
		unitAmount:  -1,
		totalAmount: -1,
		hardware:    make(map[string]int, len(model.HardwareCategories)),
	}
}

func (c columnMap) recognizedCount() int {
	n := len(c.hardware)
	for _, idx := range []int{c.orderDate, c.salesperson, c.customer, c.operator, c.systemName, c.machineQty, c.unitAmount, c.totalAmount} {
		if idx >= 0 {
			n++
		}
	}
	return n
}

func (c columnMap) coreCount() int {
	n := 0
	for _, idx := range []int{c.orderDate, c.salesperson, c.customer} {
		if idx >= 0 {
			n++
		}
	}
	return n
}

var (
	reMultiSep       = regexp.MustCompile(`\s+/\s+|\r?\n|[;；]|\s+\+\s+`)
	reTrailSymbolQty = regexp.MustCompile(`^(.*?)\s*[×*]\s*(\d+)\s*(?:个|条|块|张|颗|片|根)?$`)
	reTrailXQty      = regexp.MustCompile(`^(.*?)\s+[xX]\s*(\d+)\s*(?:个|条|块|张|颗|片|根)?$`)
	reLeadQty        = regexp.MustCompile(`^(\d+)\s*[×*]\s*(.+)$`)
	reDateDigits     = regexp.MustCompile(`^\d{8}$`)
	reDateCN         = regexp.MustCompile(`^(\d{4})年(\d{1,2})月(\d{1,2})日?$`)
)

// ParseHardwareCell splits a formatted or multi-line Excel hardware cell into normalized HardwareItemInput rows.
func ParseHardwareCell(category, raw string) []model.HardwareItemInput {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || trimmed == "-" || trimmed == "无" {
		return nil
	}

	parts := reMultiSep.Split(trimmed, -1)
	items := make([]model.HardwareItemInput, 0, len(parts))
	for _, part := range parts {
		seg := strings.TrimSpace(part)
		if seg == "" || seg == "-" || seg == "无" {
			continue
		}
		name, qty := extractHardwareQty(seg)
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		if qty < 1 {
			qty = 1
		}
		items = append(items, model.HardwareItemInput{
			Category:  category,
			ModelName: name,
			Quantity:  qty,
		})
	}
	return items
}

func extractHardwareQty(segment string) (string, int) {
	if m := reTrailSymbolQty.FindStringSubmatch(segment); len(m) == 3 {
		name := strings.TrimSpace(m[1])
		qty, err := strconv.Atoi(m[2])
		if err == nil && name != "" && qty >= 1 {
			return name, qty
		}
	}

	if m := reTrailXQty.FindStringSubmatch(segment); len(m) == 3 {
		name := strings.TrimSpace(m[1])
		qty, err := strconv.Atoi(m[2])
		if err == nil && name != "" && qty >= 1 && qty <= 256 && !isPCIeLanePrefix(name) {
			return name, qty
		}
	}

	if m := reLeadQty.FindStringSubmatch(segment); len(m) == 3 {
		qty, err := strconv.Atoi(m[1])
		name := strings.TrimSpace(m[2])
		if err == nil && name != "" && qty >= 1 {
			return name, qty
		}
	}

	return segment, 1
}

func isPCIeLanePrefix(name string) bool {
	fields := strings.Fields(strings.ToLower(name))
	if len(fields) == 0 {
		return false
	}
	last := strings.TrimRight(fields[len(fields)-1], ":-_/")
	switch last {
	case "pcie", "pci-e", "gen3", "gen4", "gen5":
		return true
	}
	return false
}

// PreviewExcelFile reads an .xlsx workbook and returns parsed preview rows, warnings, and validation errors.
func (s *ImportService) PreviewExcelFile(filePath string) (model.ExcelImportPreviewDTO, error) {
	preview := model.ExcelImportPreviewDTO{
		FilePath: filePath,
		FileName: filepath.Base(filePath),
		Rows:     make([]model.ExcelImportRowDTO, 0),
	}

	f, err := excelize.OpenFile(filePath)
	if err != nil {
		return preview, fmt.Errorf("打开 Excel 文件失败: %w", err)
	}
	defer func() { _ = f.Close() }()

	sheets := f.GetSheetList()
	if len(sheets) == 0 {
		return preview, fmt.Errorf("Excel 文件不包含任何工作表")
	}

	sheetName, headerIdx, cols, rows, err := pickSheetAndHeader(f, sheets)
	if err != nil {
		return preview, err
	}
	preview.SheetName = sheetName

	var minValidDate, maxValidDate string
	for rIdx := headerIdx + 1; rIdx < len(rows); rIdx++ {
		row := rows[rIdx]
		if isRowCompletelyEmpty(row) || isSummaryRow(row, cols) {
			continue
		}

		excelRowNum := rIdx + 1
		parsed := parseImportDataRow(f, sheetName, excelRowNum, row, cols)
		preview.Rows = append(preview.Rows, parsed)
		preview.TotalRows++

		if parsed.Valid {
			preview.ValidCount++
			preview.TotalMachines += parsed.MachineQty
			preview.TotalAmount = model.RoundMoney(preview.TotalAmount + parsed.TotalAmount)
			if minValidDate == "" || parsed.OrderDate < minValidDate {
				minValidDate = parsed.OrderDate
			}
			if maxValidDate == "" || parsed.OrderDate > maxValidDate {
				maxValidDate = parsed.OrderDate
			}
		} else {
			preview.ErrorCount++
		}
	}

	if preview.TotalRows == 0 {
		return preview, fmt.Errorf("工作表「%s」表头下方没有可导入的数据行", sheetName)
	}

	if minValidDate != "" && maxValidDate != "" {
		preview.SuggestedArchiveName = fmt.Sprintf("%s 至 %s 装机统计", minValidDate, maxValidDate)
	} else {
		base := strings.TrimSuffix(preview.FileName, filepath.Ext(preview.FileName))
		preview.SuggestedArchiveName = strings.TrimSpace(base)
	}

	return preview, nil
}

func pickSheetAndHeader(f *excelize.File, sheets []string) (string, int, columnMap, [][]string, error) {
	// Prefer exact "装机统计" sheet when present.
	ordered := make([]string, 0, len(sheets))
	for _, s := range sheets {
		if strings.TrimSpace(s) == sheetMain {
			ordered = append(ordered, s)
		}
	}
	for _, s := range sheets {
		if strings.TrimSpace(s) != sheetMain {
			ordered = append(ordered, s)
		}
	}

	for _, s := range ordered {
		rows, err := f.GetRows(s)
		if err != nil {
			continue
		}
		if headerIdx, cols, ok := detectHeaderRow(rows); ok {
			return s, headerIdx, cols, rows, nil
		}
	}

	return "", -1, columnMap{}, nil, fmt.Errorf(
		"未识别到装机统计表头（请确保前 10 行包含：日期、业务、客户、硬件分类、台数、单台金额/金额 等列名）",
	)
}

func detectHeaderRow(rows [][]string) (int, columnMap, bool) {
	limit := len(rows)
	if limit > 10 {
		limit = 10
	}

	bestIdx := -1
	bestScore := -1
	var bestCols columnMap

	for i := 0; i < limit; i++ {
		cols := mapHeaderColumns(rows[i])
		if cols.coreCount() >= 2 || cols.recognizedCount() >= 3 {
			score := cols.coreCount()*10 + cols.recognizedCount()
			if score > bestScore {
				bestScore = score
				bestIdx = i
				bestCols = cols
			}
		}
	}

	if bestIdx >= 0 {
		return bestIdx, bestCols, true
	}
	return -1, columnMap{}, false
}

func mapHeaderColumns(headerRow []string) columnMap {
	cols := newColumnMap()
	hwExact := make(map[string]string, len(model.HardwareCategories))
	for _, cat := range model.HardwareCategories {
		hwExact[strings.ToLower(cat)] = cat
	}

	var remarkCol = -1

	for idx, raw := range headerRow {
		norm := strings.ToLower(strings.TrimSpace(raw))
		norm = strings.ReplaceAll(norm, " ", "")
		if norm == "" {
			continue
		}

		switch norm {
		case "日期", "装机日期", "时间":
			if cols.orderDate < 0 {
				cols.orderDate = idx
			}
		case "业务", "业务员", "销售":
			if cols.salesperson < 0 {
				cols.salesperson = idx
			}
		case "客户", "客户名称", "单位":
			if cols.customer < 0 {
				cols.customer = idx
			}
		case "操作员", "装机员", "装机人", "经手人", "安装人员":
			if cols.operator < 0 {
				cols.operator = idx
			}
		case "系统", "操作系统", "os", "安装系统":
			if cols.systemName < 0 {
				cols.systemName = idx
			}
		case "台数", "数量", "机器台数":
			if cols.machineQty < 0 {
				cols.machineQty = idx
			}
		case "单台金额", "单价", "单台提成", "单台":
			if cols.unitAmount < 0 {
				cols.unitAmount = idx
			}
		case "金额", "总金额", "提成金额", "小计":
			if cols.totalAmount < 0 {
				cols.totalAmount = idx
			}
		default:
			if cat, ok := hwExact[norm]; ok {
				if _, exists := cols.hardware[cat]; !exists {
					cols.hardware[cat] = idx
				}
				continue
			}
			switch norm {
			case "显卡":
				if _, exists := cols.hardware["GPU"]; !exists {
					cols.hardware["GPU"] = idx
				}
			case "raid", "raid卡", "hba", "hba卡":
				if _, exists := cols.hardware["阵列卡"]; !exists {
					cols.hardware["阵列卡"] = idx
				}
			case "备注":
				if remarkCol < 0 {
					remarkCol = idx
				}
			}
		}
	}

	if _, exists := cols.hardware["其他"]; !exists && remarkCol >= 0 {
		cols.hardware["其他"] = remarkCol
	}
	return cols
}

func cellAt(row []string, idx int) string {
	if idx < 0 || idx >= len(row) {
		return ""
	}
	return strings.TrimSpace(row[idx])
}

func isRowCompletelyEmpty(row []string) bool {
	for _, cell := range row {
		if strings.TrimSpace(cell) != "" {
			return false
		}
	}
	return true
}

func isSummaryRow(row []string, cols columnMap) bool {
	checkStartsSummary := func(v string) bool {
		t := strings.TrimSpace(v)
		for _, prefix := range []string{"合计", "总计", "小计", "共计"} {
			if strings.HasPrefix(t, prefix) {
				return true
			}
		}
		return false
	}

	for _, cell := range row {
		if strings.TrimSpace(cell) != "" {
			if checkStartsSummary(cell) {
				return true
			}
			break
		}
	}
	if checkStartsSummary(cellAt(row, cols.orderDate)) || checkStartsSummary(cellAt(row, cols.salesperson)) {
		return true
	}
	return false
}

func parseImportDataRow(
	f *excelize.File,
	sheetName string,
	excelRowNum int,
	row []string,
	cols columnMap,
) model.ExcelImportRowDTO {
	dto := model.ExcelImportRowDTO{
		RowNumber:     excelRowNum,
		HardwareItems: make([]model.HardwareItemInput, 0),
		Warnings:      make([]string, 0),
		Errors:        make([]string, 0),
	}

	// Date
	dateText := cellAt(row, cols.orderDate)
	if parsedDate, ok := parseExcelDateString(dateText); ok {
		dto.OrderDate = parsedDate
	} else if cols.orderDate >= 0 {
		if cellName, err := excelize.CoordinatesToCellName(cols.orderDate+1, excelRowNum); err == nil {
			if rawVal, rawErr := f.GetCellValue(sheetName, cellName, excelize.Options{RawCellValue: true}); rawErr == nil {
				if parsedDate, ok := parseExcelDateWithRaw(rawVal); ok {
					dto.OrderDate = parsedDate
				}
			}
		}
	}

	dto.Salesperson = cellAt(row, cols.salesperson)
	dto.Customer = cellAt(row, cols.customer)
	dto.Operator = cellAt(row, cols.operator)
	dto.System = cellAt(row, cols.systemName)

	// MachineQty
	qtyRaw := cellAt(row, cols.machineQty)
	if qtyRaw == "" {
		dto.MachineQty = 1
		dto.Warnings = append(dto.Warnings, "台数为空，已默认按 1 台处理")
	} else if q, ok := parseNumericInt(qtyRaw); ok {
		dto.MachineQty = q
	} else {
		dto.Errors = append(dto.Errors, fmt.Sprintf("台数格式无效(%q)", qtyRaw))
	}

	// UnitAmount & TotalAmount
	unitRaw := cellAt(row, cols.unitAmount)
	totalRaw := cellAt(row, cols.totalAmount)

	var parsedUnit float64
	var hasUnit bool
	if unitRaw != "" {
		if v, ok := parseMoneyFloat(unitRaw); ok {
			parsedUnit = model.RoundMoney(v)
			hasUnit = true
		} else {
			dto.Errors = append(dto.Errors, fmt.Sprintf("单台金额格式无效(%q)", unitRaw))
		}
	}

	var parsedTotal float64
	var hasTotal bool
	if totalRaw != "" {
		if v, ok := parseMoneyFloat(totalRaw); ok {
			parsedTotal = model.RoundMoney(v)
			hasTotal = true
		}
	}

	if (!hasUnit || parsedUnit == 0) && hasTotal && parsedTotal > 0 && dto.MachineQty > 0 {
		parsedUnit = model.RoundMoney(parsedTotal / float64(dto.MachineQty))
		dto.Warnings = append(dto.Warnings, "已按金额÷台数反推单台金额")
	}

	dto.UnitAmount = parsedUnit
	if dto.MachineQty > 0 && dto.UnitAmount >= 0 {
		dto.TotalAmount = model.RoundMoney(float64(dto.MachineQty) * dto.UnitAmount)
	}

	// Hardware categories
	for _, cat := range model.HardwareCategories {
		colIdx, exists := cols.hardware[cat]
		if !exists {
			continue
		}
		cellVal := cellAt(row, colIdx)
		if cellVal == "" {
			continue
		}
		dto.HardwareItems = append(dto.HardwareItems, ParseHardwareCell(cat, cellVal)...)
	}

	summaryItems := make([]model.HardwareItemDTO, 0, len(dto.HardwareItems))
	for i, it := range dto.HardwareItems {
		summaryItems = append(summaryItems, model.HardwareItemDTO{
			Category:  it.Category,
			ModelName: it.ModelName,
			Quantity:  it.Quantity,
			SortOrder: i,
		})
	}
	dto.HardwareSummary = model.BuildHardwareSummary(summaryItems)

	// Validate required business fields
	if dto.OrderDate == "" {
		if dateText != "" {
			dto.Errors = append(dto.Errors, fmt.Sprintf("装机日期格式无效(%q)", dateText))
		} else {
			dto.Errors = append(dto.Errors, "缺少装机日期")
		}
	}
	if dto.Salesperson == "" {
		dto.Errors = append(dto.Errors, "缺少业务员")
	}
	if dto.Customer == "" {
		dto.Errors = append(dto.Errors, "缺少客户名称")
	}
	if dto.MachineQty < 1 && qtyRaw != "" && len(dto.Errors) == 0 {
		dto.Errors = append(dto.Errors, "台数必须大于或等于 1")
	}
	if dto.UnitAmount < 0 {
		dto.Errors = append(dto.Errors, "单台金额不能为负数")
	}

	dto.Valid = len(dto.Errors) == 0
	return dto
}

func parseExcelDateWithRaw(raw string) (string, bool) {
	if s, ok := parseExcelDateString(raw); ok {
		return s, true
	}
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", false
	}
	if serial, err := strconv.ParseFloat(trimmed, 64); err == nil && serial > 1 && serial < 200000 {
		if t, err := excelize.ExcelDateToTime(serial, false); err == nil {
			return t.Format("2006-01-02"), true
		}
	}
	return "", false
}

func parseExcelDateString(raw string) (string, bool) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", false
	}
	// Strip time suffix if present (e.g. "2026-12-01 00:00:00")
	if idx := strings.IndexAny(trimmed, " T"); idx > 0 {
		trimmed = strings.TrimSpace(trimmed[:idx])
	}

	if reDateDigits.MatchString(trimmed) {
		if t, err := time.Parse("20060102", trimmed); err == nil {
			return t.Format("2006-01-02"), true
		}
	}
	if m := reDateCN.FindStringSubmatch(trimmed); len(m) == 4 {
		y, _ := strconv.Atoi(m[1])
		mo, _ := strconv.Atoi(m[2])
		d, _ := strconv.Atoi(m[3])
		candidate := fmt.Sprintf("%04d-%02d-%02d", y, mo, d)
		if t, err := time.Parse("2006-01-02", candidate); err == nil {
			return t.Format("2006-01-02"), true
		}
	}

	layouts := []string{
		"2006-01-02",
		"2006-1-2",
		"2006/01/02",
		"2006/1/2",
		"2006.01.02",
		"2006.1.2",
		"01-02-06",
		"1-2-06",
		"01/02/06",
		"1/2/06",
		"01/02/2006",
		"1/2/2006",
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, trimmed); err == nil {
			return t.Format("2006-01-02"), true
		}
	}
	return "", false
}

func cleanNumberText(raw string) string {
	r := strings.NewReplacer(
		"¥", "",
		"￥", "",
		",", "",
		"，", "",
		"元", "",
		"台", "",
		" ", "",
		"\t", "",
	)
	return strings.TrimSpace(r.Replace(raw))
}

func parseNumericInt(raw string) (int, bool) {
	cleaned := cleanNumberText(raw)
	if cleaned == "" {
		return 0, false
	}
	if v, err := strconv.Atoi(cleaned); err == nil {
		return v, true
	}
	if f, err := strconv.ParseFloat(cleaned, 64); err == nil {
		return int(f), true
	}
	return 0, false
}

func parseMoneyFloat(raw string) (float64, bool) {
	cleaned := cleanNumberText(raw)
	if cleaned == "" {
		return 0, false
	}
	v, err := strconv.ParseFloat(cleaned, 64)
	if err != nil {
		return 0, false
	}
	return v, true
}

// CommitExcelImport persists validated imported orders into active orders or a new historical archive batch.
func (s *ImportService) CommitExcelImport(req model.ExcelImportReq) (model.ExcelImportResultDTO, error) {
	result := model.ExcelImportResultDTO{}
	if len(req.Orders) == 0 {
		return result, fmt.Errorf("请至少选择一条可导入的装机单")
	}

	mode := strings.ToLower(strings.TrimSpace(req.TargetMode))
	if mode == "" {
		mode = "active"
	}
	if mode != "active" && mode != "archive" {
		return result, fmt.Errorf("不支持的导入目标模式: %s", req.TargetMode)
	}

	type normalizedOrder struct {
		req   model.SaveOrderReq
		items []model.HardwareItemInput
		total float64
	}

	normalized := make([]normalizedOrder, 0, len(req.Orders))
	var minDate, maxDate string
	var totalMachines int
	var totalAmount float64

	for i, rawReq := range req.Orders {
		cleaned, items, err := validateAndNormalizeOrder(rawReq)
		if err != nil {
			return result, fmt.Errorf("第 %d 条待导入记录校验失败: %w", i+1, err)
		}
		rowTotal := model.RoundMoney(float64(cleaned.MachineQty) * cleaned.UnitAmount)
		normalized = append(normalized, normalizedOrder{
			req:   cleaned,
			items: items,
			total: rowTotal,
		})
		totalMachines += cleaned.MachineQty
		totalAmount = model.RoundMoney(totalAmount + rowTotal)
		if minDate == "" || cleaned.OrderDate < minDate {
			minDate = cleaned.OrderDate
		}
		if maxDate == "" || cleaned.OrderDate > maxDate {
			maxDate = cleaned.OrderDate
		}
	}

	err := s.store.WithWrite(func(tx *sql.Tx) error {
		var archiveID sql.NullInt64
		var createdArchive *model.ArchiveDTO

		if mode == "archive" {
			archiveName := strings.TrimSpace(req.ArchiveName)
			if archiveName == "" {
				archiveName = fmt.Sprintf("%s 至 %s 装机统计", minDate, maxDate)
			}
			res, execErr := tx.Exec(
				`INSERT INTO archives (name, start_date, end_date, order_count, total_machines, total_amount)
				 VALUES (?, ?, ?, ?, ?, ?)`,
				archiveName, minDate, maxDate, len(normalized), totalMachines, totalAmount,
			)
			if execErr != nil {
				return fmt.Errorf("insert import archive: %w", execErr)
			}
			aid, idErr := res.LastInsertId()
			if idErr != nil {
				return fmt.Errorf("read import archive id: %w", idErr)
			}
			archiveID = sql.NullInt64{Int64: aid, Valid: true}

			var arch model.ArchiveDTO
			if scanErr := tx.QueryRow(
				`SELECT id, name, start_date, end_date, order_count, total_machines, total_amount, archived_at
				 FROM archives WHERE id = ?`,
				aid,
			).Scan(
				&arch.ID, &arch.Name, &arch.StartDate, &arch.EndDate,
				&arch.OrderCount, &arch.TotalMachines, &arch.TotalAmount, &arch.ArchivedAt,
			); scanErr != nil {
				return fmt.Errorf("load created import archive: %w", scanErr)
			}
			createdArchive = &arch
		}

		for _, entry := range normalized {
			res, execErr := tx.Exec(
				`INSERT INTO assembly_orders (archive_id, order_date, salesperson, customer, operator, system_name, machine_qty, unit_amount, total_amount)
				 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				archiveID, entry.req.OrderDate, entry.req.Salesperson, entry.req.Customer, entry.req.Operator, entry.req.System,
				entry.req.MachineQty, entry.req.UnitAmount, entry.total,
			)
			if execErr != nil {
				return fmt.Errorf("insert imported order: %w", execErr)
			}
			orderID, idErr := res.LastInsertId()
			if idErr != nil {
				return fmt.Errorf("read imported order id: %w", idErr)
			}
			if err := insertHardwareItemsTx(tx, orderID, entry.items); err != nil {
				return err
			}
			if err := seedOrderDictTx(tx, entry.req.Salesperson, entry.req.Customer, entry.req.Operator, entry.req.System, entry.items); err != nil {
				return err
			}
		}

		result.ImportedCount = len(normalized)
		result.TotalMachines = totalMachines
		result.TotalAmount = totalAmount
		result.Archive = createdArchive
		return nil
	})
	if err != nil {
		return model.ExcelImportResultDTO{}, err
	}
	return result, nil
}
