package main

import (
	"fmt"
	"math"
	"strings"

	"buildbook/internal/model"
)

// ReportOrderLike mirrors frontend/src/utils/report.ts so both active orders
// and cross-archive search results can feed the finance report formatter.
type ReportOrderLike struct {
	OrderDate       string
	Salesperson     string
	Customer        string
	MachineQty      int
	UnitAmount      float64
	TotalAmount     float64
	HardwareItems   []model.HardwareItemDTO
	HardwareSummary map[string]string
}

type SalespersonReportRow struct {
	Name          string
	TotalMachines int
	GpuMachines   int
	TotalAmount   float64
}

type FinanceSummaryAgg struct {
	Rows          []SalespersonReportRow
	TotalMachines int
	GpuMachines   int
	TotalAmount   float64
}

func ordersToReportLikes(orders []model.OrderDTO) []ReportOrderLike {
	out := make([]ReportOrderLike, len(orders))
	for i, o := range orders {
		out[i] = ReportOrderLike{
			OrderDate:       o.OrderDate,
			Salesperson:     o.Salesperson,
			Customer:        o.Customer,
			MachineQty:      o.MachineQty,
			UnitAmount:      o.UnitAmount,
			TotalAmount:     o.TotalAmount,
			HardwareItems:   o.HardwareItems,
			HardwareSummary: o.HardwareSummary,
		}
	}
	return out
}

func archivedOrdersToReportLikes(orders []model.ArchivedOrderDTO) []ReportOrderLike {
	out := make([]ReportOrderLike, len(orders))
	for i, o := range orders {
		out[i] = ReportOrderLike{
			OrderDate:       o.OrderDate,
			Salesperson:     o.Salesperson,
			Customer:        o.Customer,
			MachineQty:      o.MachineQty,
			UnitAmount:      o.UnitAmount,
			TotalAmount:     o.TotalAmount,
			HardwareItems:   o.HardwareItems,
			HardwareSummary: o.HardwareSummary,
		}
	}
	return out
}

func orderHasGpu(order ReportOrderLike) bool {
	if strings.TrimSpace(order.HardwareSummary["GPU"]) != "" {
		return true
	}
	for _, item := range order.HardwareItems {
		if item.Category == "GPU" && strings.TrimSpace(item.ModelName) != "" {
			return true
		}
	}
	return false
}

func plainMoney(amount float64) string {
	rounded := math.Round(amount*100) / 100
	if math.Abs(rounded-math.Round(rounded)) < 1e-9 {
		return fmt.Sprintf("%.0f", rounded)
	}
	s := fmt.Sprintf("%.2f", rounded)
	s = strings.TrimRight(s, "0")
	s = strings.TrimRight(s, ".")
	return s
}

func aggregateFinanceSummary(orders []ReportOrderLike) FinanceSummaryAgg {
	idxMap := make(map[string]int, len(orders))
	rows := make([]SalespersonReportRow, 0, len(orders))
	var totalMachines, gpuMachines int
	var totalAmount float64

	for _, o := range orders {
		name := strings.TrimSpace(o.Salesperson)
		if name == "" {
			name = "未填写"
		}
		qty := o.MachineQty
		amt := o.TotalAmount
		gpuQty := 0
		if orderHasGpu(o) {
			gpuQty = qty
		}

		totalMachines += qty
		gpuMachines += gpuQty
		totalAmount = model.RoundMoney(totalAmount + amt)

		if idx, ok := idxMap[name]; ok {
			rows[idx].TotalMachines += qty
			rows[idx].GpuMachines += gpuQty
			rows[idx].TotalAmount = model.RoundMoney(rows[idx].TotalAmount + amt)
		} else {
			idxMap[name] = len(rows)
			rows = append(rows, SalespersonReportRow{
				Name:          name,
				TotalMachines: qty,
				GpuMachines:   gpuQty,
				TotalAmount:   model.RoundMoney(amt),
			})
		}
	}

	return FinanceSummaryAgg{
		Rows:          rows,
		TotalMachines: totalMachines,
		GpuMachines:   gpuMachines,
		TotalAmount:   totalAmount,
	}
}

func formatFinanceReportFromStats(rows []SalespersonReportRow, totalMachines, gpuMachines int, totalAmount float64) string {
	lines := []string{"装机数量：", ""}
	for _, r := range rows {
		switch {
		case r.GpuMachines <= 0:
			lines = append(lines, fmt.Sprintf("%s：%d台", r.Name, r.TotalMachines))
		case r.GpuMachines >= r.TotalMachines:
			lines = append(lines, fmt.Sprintf("%s：%d台（GPU）", r.Name, r.TotalMachines))
		default:
			lines = append(lines, fmt.Sprintf("%s：%d台（%d台GPU）", r.Name, r.TotalMachines, r.GpuMachines))
		}
	}
	lines = append(lines, "")
	if gpuMachines > 0 {
		lines = append(lines, fmt.Sprintf("共计：%d台（%d台GPU）", totalMachines, gpuMachines))
	} else {
		lines = append(lines, fmt.Sprintf("共计：%d台", totalMachines))
	}
	lines = append(lines, fmt.Sprintf("金额：%s元", plainMoney(totalAmount)))
	return strings.Join(lines, "\n")
}

func formatFinanceReport(orders []ReportOrderLike) string {
	agg := aggregateFinanceSummary(orders)
	return formatFinanceReportFromStats(agg.Rows, agg.TotalMachines, agg.GpuMachines, agg.TotalAmount)
}

// formatSingleOrderText matches frontend/src/utils/report.ts so copied orders
// round-trip cleanly through parseOrderConfigText.
func formatSingleOrderText(order ReportOrderLike) string {
	lines := []string{
		fmt.Sprintf("日期：%s", order.OrderDate),
		fmt.Sprintf("业务：%s ｜ 客户：%s", order.Salesperson, order.Customer),
	}
	for _, cat := range model.HardwareCategories {
		if val := strings.TrimSpace(order.HardwareSummary[cat]); val != "" {
			lines = append(lines, fmt.Sprintf("%s：%s", cat, val))
		}
	}
	lines = append(lines, fmt.Sprintf("台数：%d台 ｜ 单台：%s元 ｜ 金额：%s元",
		order.MachineQty, plainMoney(order.UnitAmount), plainMoney(order.TotalAmount)))
	return strings.Join(lines, "\n")
}

func ensureXLSXExt(path string) string {
	if !strings.HasSuffix(strings.ToLower(path), ".xlsx") {
		return path + ".xlsx"
	}
	return path
}

func sanitizeFileName(name string) string {
	replacer := strings.NewReplacer(
		"/", "-",
		"\\", "-",
		":", "-",
		"*", "",
		"?", "",
		"\"", "",
		"<", "",
		">", "",
		"|", "-",
	)
	cleaned := strings.TrimSpace(replacer.Replace(name))
	if cleaned == "" {
		return "装机统计"
	}
	return cleaned
}

func formatFileSize(bytes int64) string {
	if bytes < 1024 {
		return fmt.Sprintf("%d B", bytes)
	}
	if bytes < 1024*1024 {
		return fmt.Sprintf("%.1f KB", float64(bytes)/1024)
	}
	return fmt.Sprintf("%.2f MB", float64(bytes)/(1024*1024))
}
