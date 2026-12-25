package model

import (
	"fmt"
	"math"
	"strings"
)

// HardwareCategories defines the fixed 10 hardware categories in exact display & Excel column order.
var HardwareCategories = []string{
	"CPU",
	"主板",
	"内存",
	"硬盘",
	"电源",
	"机箱",
	"GPU",
	"网卡",
	"阵列卡",
	"其他",
}

// DictTypeSalesperson, DictTypeCustomer, DictTypeOperator, and DictTypeSystem identify non-hardware autocomplete dictionary types.
const (
	DictTypeSalesperson = "salesperson"
	DictTypeCustomer    = "customer"
	DictTypeOperator    = "operator"
	DictTypeSystem      = "system"
)

// HardwareDictType returns the dictionary type key for a given hardware category.
func HardwareDictType(category string) string {
	return "hw:" + category
}

// IsValidCategory reports whether category is one of the 10 supported hardware categories.
func IsValidCategory(category string) bool {
	for _, c := range HardwareCategories {
		if c == category {
			return true
		}
	}
	return false
}

// RoundMoney rounds monetary values to 2 decimal places to avoid floating-point drift.
func RoundMoney(v float64) float64 {
	return math.Round(v*100) / 100
}

// FormatHardwareList joins hardware items with " / ", omitting "×1" when quantity <= 1.
func FormatHardwareList(items []HardwareItemDTO) string {
	if len(items) == 0 {
		return ""
	}
	parts := make([]string, 0, len(items))
	for _, item := range items {
		name := strings.TrimSpace(item.ModelName)
		if name == "" {
			continue
		}
		if item.Quantity > 1 {
			parts = append(parts, fmt.Sprintf("%s ×%d", name, item.Quantity))
		} else {
			parts = append(parts, name)
		}
	}
	return strings.Join(parts, " / ")
}

// BuildHardwareSummary maps each of the 10 hardware categories to its formatted " / " display string.
func BuildHardwareSummary(items []HardwareItemDTO) map[string]string {
	grouped := make(map[string][]HardwareItemDTO, len(HardwareCategories))
	for _, item := range items {
		grouped[item.Category] = append(grouped[item.Category], item)
	}
	summary := make(map[string]string, len(HardwareCategories))
	for _, cat := range HardwareCategories {
		summary[cat] = FormatHardwareList(grouped[cat])
	}
	return summary
}

// HardwareItemDTO represents a persisted hardware line item inside an assembly order.
type HardwareItemDTO struct {
	ID        int64  `json:"id"`
	Category  string `json:"category"`
	ModelName string `json:"modelName"`
	Quantity  int    `json:"quantity"`
	SortOrder int    `json:"sortOrder"`
}

// HardwareItemInput represents a hardware line item submitted from the UI or template.
type HardwareItemInput struct {
	Category  string `json:"category"`
	ModelName string `json:"modelName"`
	Quantity  int    `json:"quantity"`
}

// OrderDTO represents a full assembly order with its line items and per-category formatted summary.
type OrderDTO struct {
	ID              int64             `json:"id"`
	ArchiveID       *int64            `json:"archiveId"`
	OrderDate       string            `json:"orderDate"`
	Salesperson     string            `json:"salesperson"`
	Customer        string            `json:"customer"`
	Operator        string            `json:"operator"`
	System          string            `json:"system"`
	MachineQty      int               `json:"machineQty"`
	UnitAmount      float64           `json:"unitAmount"`
	TotalAmount     float64           `json:"totalAmount"`
	HardwareItems   []HardwareItemDTO `json:"hardwareItems"`
	HardwareSummary map[string]string `json:"hardwareSummary"`
	CreatedAt       string            `json:"createdAt"`
	UpdatedAt       string            `json:"updatedAt"`
}

// SaveOrderReq is the payload to create or update an assembly order.
type SaveOrderReq struct {
	OrderDate     string              `json:"orderDate"`
	Salesperson   string              `json:"salesperson"`
	Customer      string              `json:"customer"`
	Operator      string              `json:"operator"`
	System        string              `json:"system"`
	MachineQty    int                 `json:"machineQty"`
	UnitAmount    float64             `json:"unitAmount"`
	HardwareItems []HardwareItemInput `json:"hardwareItems"`
}

// OrderFilter defines optional filters when querying active assembly orders.
type OrderFilter struct {
	Keyword     string `json:"keyword"`
	Salesperson string `json:"salesperson"`
	Customer    string `json:"customer"`
	Operator    string `json:"operator"`
	System      string `json:"system"`
	StartDate   string `json:"startDate"`
	EndDate     string `json:"endDate"`
}

// SummaryDTO holds aggregate totals for orders or archives.
type SummaryDTO struct {
	OrderCount    int     `json:"orderCount"`
	TotalMachines int     `json:"totalMachines"`
	TotalAmount   float64 `json:"totalAmount"`
}

// OrderListResponse wraps active orders and their live summary for Wails bindings.
type OrderListResponse struct {
	Orders  []OrderDTO `json:"orders"`
	Summary SummaryDTO `json:"summary"`
}

// ArchiveDTO represents a manually archived settlement batch.
type ArchiveDTO struct {
	ID            int64   `json:"id"`
	Name          string  `json:"name"`
	StartDate     string  `json:"startDate"`
	EndDate       string  `json:"endDate"`
	OrderCount    int     `json:"orderCount"`
	TotalMachines int     `json:"totalMachines"`
	TotalAmount   float64 `json:"totalAmount"`
	ArchivedAt    string  `json:"archivedAt"`
}

// ArchiveListResponse wraps all archive batches and cumulative historical totals.
type ArchiveListResponse struct {
	Archives []ArchiveDTO `json:"archives"`
	Summary  SummaryDTO   `json:"summary"`
}

// ArchiveDetailResponse wraps an archive batch and all its contained orders.
type ArchiveDetailResponse struct {
	Archive ArchiveDTO `json:"archive"`
	Orders  []OrderDTO `json:"orders"`
}

// ArchiveExportResponse reports the result of archiving and exporting to Excel.
type ArchiveExportResponse struct {
	Archive   ArchiveDTO `json:"archive"`
	FilePath  string     `json:"filePath"`
	Cancelled bool       `json:"cancelled"`
}

// DictItemDTO represents a single entry in the autocomplete dictionary.
type DictItemDTO struct {
	ID         int64  `json:"id"`
	DictType   string `json:"dictType"`
	Value      string `json:"value"`
	UseCount   int    `json:"useCount"`
	LastUsedAt string `json:"lastUsedAt"`
}

// TemplateDTO represents a saved server configuration template.
type TemplateDTO struct {
	ID                int64               `json:"id"`
	Name              string              `json:"name"`
	Items             []HardwareItemInput `json:"items"`
	DefaultUnitAmount float64             `json:"defaultUnitAmount"`
	CreatedAt         string              `json:"createdAt"`
}

// SaveTemplateReq is the payload to create or update a configuration template.
type SaveTemplateReq struct {
	ID                int64               `json:"id"`
	Name              string              `json:"name"`
	Items             []HardwareItemInput `json:"items"`
	DefaultUnitAmount float64             `json:"defaultUnitAmount"`
}

// BackupFileDTO describes a local SQLite backup snapshot in the backups directory.
type BackupFileDTO struct {
	Name      string `json:"name"`
	Path      string `json:"path"`
	SizeBytes int64  `json:"sizeBytes"`
	ModTime   string `json:"modTime"`
}

// ArchivedOrderDTO represents an order returned by cross-archive global search.
type ArchivedOrderDTO struct {
	ID              int64             `json:"id"`
	ArchiveID       int64             `json:"archiveId"`
	ArchiveName     string            `json:"archiveName"`
	OrderDate       string            `json:"orderDate"`
	Salesperson     string            `json:"salesperson"`
	Customer        string            `json:"customer"`
	Operator        string            `json:"operator"`
	System          string            `json:"system"`
	MachineQty      int               `json:"machineQty"`
	UnitAmount      float64           `json:"unitAmount"`
	TotalAmount     float64           `json:"totalAmount"`
	HardwareItems   []HardwareItemDTO `json:"hardwareItems"`
	HardwareSummary map[string]string `json:"hardwareSummary"`
	CreatedAt       string            `json:"createdAt"`
	UpdatedAt       string            `json:"updatedAt"`
}

// ArchivedSearchResponse wraps cross-archive search results and their summary totals.
type ArchivedSearchResponse struct {
	Orders  []ArchivedOrderDTO `json:"orders"`
	Summary SummaryDTO         `json:"summary"`
}

// GroupStatDTO holds aggregated counts and amounts for a salesperson or customer.
type GroupStatDTO struct {
	Name          string  `json:"name"`
	OrderCount    int     `json:"orderCount"`
	TotalMachines int     `json:"totalMachines"`
	GpuMachines   int     `json:"gpuMachines"`
	TotalAmount   float64 `json:"totalAmount"`
}

// ArchiveTrendDTO summarizes a historical archive batch for trend visualization.
type ArchiveTrendDTO struct {
	ArchiveID     int64   `json:"archiveId"`
	Name          string  `json:"name"`
	StartDate     string  `json:"startDate"`
	EndDate       string  `json:"endDate"`
	OrderCount    int     `json:"orderCount"`
	TotalMachines int     `json:"totalMachines"`
	GpuMachines   int     `json:"gpuMachines"`
	TotalAmount   float64 `json:"totalAmount"`
}

// AnalyticsResponse holds grouped statistics and historical archive trends.
type AnalyticsResponse struct {
	Scope         string            `json:"scope"`
	Summary       SummaryDTO        `json:"summary"`
	GpuMachines   int               `json:"gpuMachines"`
	BySalesperson []GroupStatDTO    `json:"bySalesperson"`
	ByCustomer    []GroupStatDTO    `json:"byCustomer"`
	ByOperator    []GroupStatDTO    `json:"byOperator"`
	Trends        []ArchiveTrendDTO `json:"trends"`
}

// WebDAVConfigDTO stores WebDAV sync configuration and recent sync state outside buildbook.db.
type WebDAVConfigDTO struct {
	Enabled         bool   `json:"enabled"`
	Endpoint        string `json:"endpoint"`
	Username        string `json:"username"`
	Password        string `json:"password"`
	RemoteDir       string `json:"remoteDir"`
	AutoSync        bool   `json:"autoSync"`
	LastSyncAt      string `json:"lastSyncAt"`
	LastSyncAction  string `json:"lastSyncAction"`
	LastSyncMessage string `json:"lastSyncMessage"`
	LastRemoteHash  string `json:"lastRemoteHash"`
}

// WebDAVRemoteMeta describes the remote database snapshot stored alongside buildbook.db on WebDAV.
type WebDAVRemoteMeta struct {
	Version      int    `json:"version"`
	UpdatedAt    string `json:"updatedAt"`
	SHA256       string `json:"sha256"`
	SizeBytes    int64  `json:"sizeBytes"`
	Hostname     string `json:"hostname"`
	OS           string `json:"os"`
	OrderCount   int    `json:"orderCount"`
	ArchiveCount int    `json:"archiveCount"`
}

// WebDAVStatusDTO summarizes connectivity and local vs. remote snapshot counts.
type WebDAVStatusDTO struct {
	Connected         bool              `json:"connected"`
	Message           string            `json:"message"`
	RemoteExists      bool              `json:"remoteExists"`
	RemoteMeta        *WebDAVRemoteMeta `json:"remoteMeta,omitempty"`
	LocalOrderCount   int               `json:"localOrderCount"`
	LocalArchiveCount int               `json:"localArchiveCount"`
}

// WebDAVSyncResultDTO reports the outcome of a WebDAV upload or download operation.
type WebDAVSyncResultDTO struct {
	Success    bool              `json:"success"`
	Action     string            `json:"action"`
	Conflict   bool              `json:"conflict"`
	Message    string            `json:"message"`
	SyncedAt   string            `json:"syncedAt"`
	RemoteMeta *WebDAVRemoteMeta `json:"remoteMeta,omitempty"`
}

// ExcelImportRowDTO represents one parsed row from an imported Excel worksheet.
type ExcelImportRowDTO struct {
	RowNumber       int                 `json:"rowNumber"`
	OrderDate       string              `json:"orderDate"`
	Salesperson     string              `json:"salesperson"`
	Customer        string              `json:"customer"`
	Operator        string              `json:"operator"`
	System          string              `json:"system"`
	MachineQty      int                 `json:"machineQty"`
	UnitAmount      float64             `json:"unitAmount"`
	TotalAmount     float64             `json:"totalAmount"`
	HardwareItems   []HardwareItemInput `json:"hardwareItems"`
	HardwareSummary map[string]string   `json:"hardwareSummary"`
	Warnings        []string            `json:"warnings"`
	Errors          []string            `json:"errors"`
	Valid           bool                `json:"valid"`
}

// ExcelImportPreviewDTO holds the parsed preview rows and aggregate counts for an Excel file.
type ExcelImportPreviewDTO struct {
	Cancelled            bool                `json:"cancelled"`
	FilePath             string              `json:"filePath"`
	FileName             string              `json:"fileName"`
	SheetName            string              `json:"sheetName"`
	SuggestedArchiveName string              `json:"suggestedArchiveName"`
	TotalRows            int                 `json:"totalRows"`
	ValidCount           int                 `json:"validCount"`
	ErrorCount           int                 `json:"errorCount"`
	TotalMachines        int                 `json:"totalMachines"`
	TotalAmount          float64             `json:"totalAmount"`
	Rows                 []ExcelImportRowDTO `json:"rows"`
}

// ExcelImportReq submits validated rows to be persisted into active orders or a new archive batch.
type ExcelImportReq struct {
	Orders      []SaveOrderReq `json:"orders"`
	TargetMode  string         `json:"targetMode"`
	ArchiveName string         `json:"archiveName"`
}

// ExcelImportResultDTO reports the outcome of committing an Excel import.
type ExcelImportResultDTO struct {
	ImportedCount int         `json:"importedCount"`
	TotalMachines int         `json:"totalMachines"`
	TotalAmount   float64     `json:"totalAmount"`
	Archive       *ArchiveDTO `json:"archive,omitempty"`
}
