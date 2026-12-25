package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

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
	tabCurrent   navTab = "current"
	tabStats     navTab = "stats"
	tabArchives  navTab = "archives"
	tabTemplates navTab = "templates"
	tabSettings  navTab = "settings"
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

type settingsTab string

const (
	settingsDict   settingsTab = "dict"
	settingsWebDAV settingsTab = "webdav"
	settingsBackup settingsTab = "backup"
)

type uiPrefs struct {
	ThemeMode         themeMode `json:"themeMode"`
	UnitAmountPresets []float64 `json:"unitAmountPresets"`
	DefaultOperator   string    `json:"defaultOperator,omitempty"`
	OperatorPresets   []string  `json:"operatorPresets,omitempty"`
	SystemPresets     *[]string `json:"systemPresets,omitempty"`
}

const uiPrefsFileName = "ui_prefs.json"

var defaultUnitAmountPresets = []float64{30, 50, 80, 100}
var defaultSystemPresets = []string{
	"Ubuntu 22.04",
	"Ubuntu 24.04",
	"CentOS 7.9",
	"Rocky Linux 9",
	"Windows Server 2022",
	"ESXi 8.0",
	"无系统",
}

type hardwareRow struct {
	modelName string
	qtyText   string
	combo     SmartComboboxState
}

// --- Table sources ---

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
	case 3:
		if v := strings.TrimSpace(o.Operator); v != "" {
			return v
		}
		return "-"
	case 4:
		if v := strings.TrimSpace(o.System); v != "" {
			return v
		}
		return "-"
	}
	hwIdx := col - 5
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

type archivedSearchTableSource struct {
	orders []model.ArchivedOrderDTO
}

func (s *archivedSearchTableSource) Len() int { return len(s.orders) }

func (s *archivedSearchTableSource) Cell(row, col int) string {
	if row < 0 || row >= len(s.orders) {
		return ""
	}
	o := s.orders[row]
	switch col {
	case 0:
		return o.ArchiveName
	case 1:
		return o.OrderDate
	case 2:
		return o.Salesperson
	case 3:
		return o.Customer
	case 4:
		if v := strings.TrimSpace(o.Operator); v != "" {
			return v
		}
		return "-"
	case 5:
		if v := strings.TrimSpace(o.System); v != "" {
			return v
		}
		return "-"
	}
	hwIdx := col - 6
	cats := model.HardwareCategories
	if hwIdx >= 0 && hwIdx < len(cats) {
		if v := strings.TrimSpace(o.HardwareSummary[cats[hwIdx]]); v != "" {
			return v
		}
		return "-"
	}
	tail := hwIdx - len(cats)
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
		return a.StartDate + " 至 " + a.EndDate
	case 2:
		return strconv.Itoa(a.OrderCount)
	case 3:
		return strconv.Itoa(a.TotalMachines)
	case 4:
		return "¥ " + formatMoney(a.TotalAmount)
	case 5:
		return a.ArchivedAt
	}
	return ""
}

type dictTableSource struct {
	rows []model.DictItemDTO
}

func (s *dictTableSource) Len() int { return len(s.rows) }

func (s *dictTableSource) Cell(row, col int) string {
	if row < 0 || row >= len(s.rows) {
		return ""
	}
	it := s.rows[row]
	switch col {
	case 0:
		return dictTypeDisplayName(it.DictType)
	case 1:
		return it.Value
	case 2:
		return strconv.Itoa(it.UseCount)
	case 3:
		return it.LastUsedAt
	}
	return ""
}

type backupsTableSource struct {
	rows []model.BackupFileDTO
}

func (s *backupsTableSource) Len() int { return len(s.rows) }

func (s *backupsTableSource) Cell(row, col int) string {
	if row < 0 || row >= len(s.rows) {
		return ""
	}
	bk := s.rows[row]
	switch col {
	case 0:
		return bk.Name
	case 1:
		return formatFileSize(bk.SizeBytes)
	case 2:
		return bk.ModTime
	}
	return ""
}

type importPreviewTableSource struct {
	rows []model.ExcelImportRowDTO
}

func (s *importPreviewTableSource) Len() int { return len(s.rows) }

func (s *importPreviewTableSource) Cell(row, col int) string {
	if row < 0 || row >= len(s.rows) {
		return ""
	}
	r := s.rows[row]
	switch col {
	case 0:
		return fmt.Sprintf("#%d", r.RowNumber)
	case 1:
		if r.OrderDate == "" {
			return "-"
		}
		return r.OrderDate
	case 2:
		if r.Salesperson == "" {
			return "-"
		}
		return r.Salesperson
	case 3:
		if r.Customer == "" {
			return "-"
		}
		return r.Customer
	case 4:
		if r.Operator == "" {
			return "-"
		}
		return r.Operator
	case 5:
		if r.System == "" {
			return "-"
		}
		return r.System
	case 6:
		var parts []string
		for _, cat := range model.HardwareCategories {
			if v := strings.TrimSpace(r.HardwareSummary[cat]); v != "" {
				parts = append(parts, cat+": "+v)
			}
		}
		if len(parts) == 0 {
			return "-"
		}
		return strings.Join(parts, " | ")
	case 7:
		return strconv.Itoa(r.MachineQty)
	case 8:
		return formatMoney(r.UnitAmount)
	case 9:
		return "¥ " + formatMoney(r.TotalAmount)
	case 10:
		if !r.Valid {
			return "异常: " + strings.Join(r.Errors, "；")
		}
		if len(r.Warnings) > 0 {
			return "提示: " + strings.Join(r.Warnings, "；")
		}
		return "正常"
	}
	return ""
}

func dictTypeDisplayName(dictType string) string {
	switch dictType {
	case model.DictTypeSalesperson:
		return "业务"
	case model.DictTypeCustomer:
		return "客户"
	case model.DictTypeOperator:
		return "操作员"
	case model.DictTypeSystem:
		return "系统"
	default:
		if strings.HasPrefix(dictType, "hw:") {
			return strings.TrimPrefix(dictType, "hw:")
		}
		return dictType
	}
}

// --- Root application model ---

type buildBookApp struct {
	store       *db.Store
	orderSvc    *service.OrderService
	archiveSvc  *service.ArchiveService
	dictSvc     *service.DictService
	templateSvc *service.TemplateService
	exportSvc   *service.ExportService
	importSvc   *service.ImportService
	statsSvc    *service.StatsService
	webdavSvc   *service.WebDAVService
	demoMode    bool
	dbPath      string
	dataDir     string
	invalidator app.Invalidator

	activeTab navTab
	themeMode themeMode
	theme     gfx.Theme
	toaster   ui.Toaster

	autoUploadMu    sync.Mutex
	autoUploadTimer *time.Timer

	// Current orders state
	orders            []model.OrderDTO
	sortedOrders      []model.OrderDTO
	orderSummary      model.SummaryDTO
	totalActiveCount  int
	filterKeyword     string
	filterSalesperson string
	filterCustomer    string
	filterOperator    string
	filterSystem      string
	filterStartDate   string
	filterEndDate     string
	lastFilterKey     string
	hideEmptyCols     bool
	showQuickSummary  bool

	orderSelection ui.Selection
	ordersTable    ui.TableState
	ordersSource   ordersTableSource

	// Dictionary cache for SmartCombobox & text parser
	dictMap map[string][]model.DictItemDTO

	// Order drawer state
	drawerOpen             bool
	drawerMode             drawerMode
	editingOrderID         int64
	formOrderDate          string
	formSalesperson        string
	formCustomer           string
	formOperator           string
	formSystem             string
	formMachineQty         string
	formUnitAmount         string
	formError              string
	salespersonCombo       SmartComboboxState
	customerCombo          SmartComboboxState
	operatorCombo          SmartComboboxState
	systemCombo            SmartComboboxState
	defaultOperator        string
	operatorPresets        []string
	editingOperators       bool
	newOperatorInput       string
	systemPresets          []string
	editingSystems         bool
	newSystemInput         string
	hardwareRows           map[string][]*hardwareRow
	unitAmountPresets      []float64
	editingPresets         bool
	newPresetInput         string
	selectedTemplateIdx    int
	lastTemplateIdx        int
	showSaveTemplateBox    bool
	newTemplateName        string
	keepBasicOnContinue    bool
	showTextParser         bool
	rawPasteText           string
	matchDictOnParse       bool
	replaceHardwareOnParse bool

	// Delete order modal
	deleteModalOpen  bool
	deleteBatchMode  bool
	pendingDeleteID  int64
	pendingDeleteMsg string

	// Archive dialog modal
	archiveDialogOpen           bool
	archiveDialogOrders         []model.OrderDTO
	archiveDialogPreselectedIDs []int64
	archiveScopeMode            string // "all" | "cutoff"
	archiveCutoffDate           string
	archiveName                 string
	archiveUserEditedName       bool
	archiveLastAutoKey          string

	// Finance report modal
	reportModalOpen     bool
	reportTitle         string
	reportText          string
	reportTotalMachines int
	reportGpuMachines   int
	reportTotalAmount   float64
	reportCopied        bool

	// Excel import preview modal
	importModalOpen   bool
	importPreview     *model.ExcelImportPreviewDTO
	importTargetMode  string // "active" | "archive"
	importArchiveName string
	importSelection   ui.Selection
	importTable       ui.TableState
	importSource      importPreviewTableSource

	// Stats view state
	statsScope       string
	analytics        model.AnalyticsResponse
	salesChart       chart.BarChartView
	trendChart       chart.BarChartView
	salesTable       ui.TableState
	salesSource      groupStatTableSource
	customerTable    ui.TableState
	customerSource   groupStatTableSource
	operatorTable    ui.TableState
	operatorSource   groupStatTableSource
	chartVersionSeed uint32

	// Archives view state
	archives               []model.ArchiveDTO
	archiveSummary         model.SummaryDTO
	archiveSelection       ui.Selection
	archivesTable          ui.TableState
	archivesSource         archivesTableSource
	selectedArchiveID      int64
	archiveDetail          model.ArchiveDetailResponse
	archiveOrdersTable     ui.TableState
	archiveOrdersSource    ordersTableSource
	archiveSearchKeyword   string
	archiveSearchStartDate string
	archiveSearchEndDate   string
	archiveSearchActive    bool
	archiveSearchOrders    []model.ArchivedOrderDTO
	archiveSearchSummary   model.SummaryDTO
	archiveSearchTable     ui.TableState
	archiveSearchSource    archivedSearchTableSource

	// Rename & Unarchive modals
	renameArchiveModalOpen  bool
	renameArchiveID         int64
	renameArchiveName       string
	unarchiveModalOpen      bool
	pendingUnarchiveArchive model.ArchiveDTO

	// Templates view state
	templates               []model.TemplateDTO
	templateDrawerOpen      bool
	editingTemplateID       int64
	tplFormName             string
	tplFormDefaultUnit      string
	tplFormError            string
	tplHardwareRows         map[string][]*hardwareRow
	templateDeleteModalOpen bool
	pendingDeleteTemplate   model.TemplateDTO

	// Settings view state
	settingsSubTab   settingsTab
	dictFilterType   string
	dictSearchQuery  string
	lastDictKey      string
	dictItems        []model.DictItemDTO
	dictTable        ui.TableState
	dictSource       dictTableSource
	dictEditOpen     bool
	dictEditingItem  model.DictItemDTO
	dictEditingValue string
	dictSyncHistory  bool
	dictDeleteOpen   bool
	pendingDeleteDic model.DictItemDTO

	// WebDAV state
	webdavConfig            model.WebDAVConfigDTO
	webdavFormEnabled       bool
	webdavFormEndpoint      string
	webdavFormUsername      string
	webdavFormPassword      string
	webdavFormRemoteDir     string
	webdavFormAutoSync      bool
	webdavShowPassword      bool
	webdavPresetHint        string
	webdavSyncing           bool
	webdavTesting           bool
	webdavCheckingRemote    bool
	webdavRemoteStatus      *model.WebDAVStatusDTO
	webdavConflictModalOpen bool
	webdavConflictMessage   string
	webdavConflictMeta      *model.WebDAVRemoteMeta
	webdavPullModalOpen     bool

	// Local backup state
	autoBackups           []model.BackupFileDTO
	backupsTable          ui.TableState
	backupsSource         backupsTableSource
	restoreConfirmOpen    bool
	autoRestoreModalOpen  bool
	pendingAutoRestoreBk  model.BackupFileDTO
}

func newBuildBookApp(
	store *db.Store,
	dbPath string,
	demoMode bool,
	initialTheme themeMode,
	themeExplicit bool,
) (*buildBookApp, error) {
	a := &buildBookApp{
		store:             store,
		orderSvc:          service.NewOrderService(store),
		archiveSvc:        service.NewArchiveService(store),
		dictSvc:           service.NewDictService(store),
		templateSvc:       service.NewTemplateService(store),
		exportSvc:         service.NewExportService(),
		importSvc:         service.NewImportService(store),
		statsSvc:          service.NewStatsService(store),
		webdavSvc:         service.NewWebDAVService(store),
		demoMode:          demoMode,
		dbPath:            dbPath,
		dataDir:           store.DataDir(),
		activeTab:         tabCurrent,
		themeMode:         initialTheme,
		statsScope:        "active",
		settingsSubTab:    settingsDict,
		dictFilterType:    "all",
		dictSyncHistory:   true,
		matchDictOnParse:  true,
		keepBasicOnContinue: true,
		archiveScopeMode:  "all",
		archiveCutoffDate: todayString(),
		importTargetMode:  "active",
		unitAmountPresets: append([]float64(nil), defaultUnitAmountPresets...),
		systemPresets:     append([]string(nil), defaultSystemPresets...),
		hardwareRows:      make(map[string][]*hardwareRow, len(model.HardwareCategories)),
		tplHardwareRows:   make(map[string][]*hardwareRow, len(model.HardwareCategories)),
	}
	a.toaster.Position = ui.ToastTopRight

	if !demoMode {
		a.loadUIPrefs(themeExplicit)
	}
	a.applyTheme()

	a.ordersTable.Selection = &a.orderSelection
	a.archivesTable.Selection = &a.archiveSelection
	a.importTable.Selection = &a.importSelection

	a.resetHardwareRows()
	a.resetTplHardwareRows()

	if err := a.reloadAll(); err != nil {
		return nil, err
	}
	a.loadWebDAVConfig()
	return a, nil
}

func (a *buildBookApp) uiPrefsPath() string {
	return filepath.Join(a.dataDir, uiPrefsFileName)
}

func (a *buildBookApp) loadUIPrefs(themeExplicit bool) {
	raw, err := os.ReadFile(a.uiPrefsPath())
	if err != nil {
		return
	}
	var prefs uiPrefs
	if err := json.Unmarshal(raw, &prefs); err != nil {
		return
	}
	if !themeExplicit {
		switch prefs.ThemeMode {
		case themeLight, themeDark, themeSystem:
			a.themeMode = prefs.ThemeMode
		}
	}
	if len(prefs.UnitAmountPresets) > 0 {
		a.unitAmountPresets = normalizePresets(prefs.UnitAmountPresets)
	}
	a.defaultOperator = strings.TrimSpace(prefs.DefaultOperator)
	a.operatorPresets = normalizeStringPresets(prefs.OperatorPresets)
	if a.defaultOperator != "" {
		a.operatorPresets = ensureStringInList(a.operatorPresets, a.defaultOperator)
	}
	if prefs.SystemPresets != nil {
		a.systemPresets = normalizeStringPresets(*prefs.SystemPresets)
	}
}

func (a *buildBookApp) saveUIPrefs() {
	if a.demoMode {
		return
	}
	sysCopy := append([]string(nil), a.systemPresets...)
	prefs := uiPrefs{
		ThemeMode:         a.themeMode,
		UnitAmountPresets: a.unitAmountPresets,
		DefaultOperator:   strings.TrimSpace(a.defaultOperator),
		OperatorPresets:   normalizeStringPresets(a.operatorPresets),
		SystemPresets:     &sysCopy,
	}
	data, err := json.MarshalIndent(prefs, "", "  ")
	if err != nil {
		return
	}
	_ = os.MkdirAll(a.dataDir, 0o755)
	_ = os.WriteFile(a.uiPrefsPath(), data, 0o600)
}

func normalizeStringPresets(list []string) []string {
	seen := make(map[string]struct{}, len(list))
	out := make([]string, 0, len(list))
	for _, raw := range list {
		s := strings.TrimSpace(raw)
		if s == "" {
			continue
		}
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
	}
	return out
}

func ensureStringInList(list []string, item string) []string {
	s := strings.TrimSpace(item)
	if s == "" {
		return list
	}
	for _, existing := range list {
		if existing == s {
			return list
		}
	}
	return append(list, s)
}

func (a *buildBookApp) mergedDictOptions(dictType string, presets []string, preferred string) []model.DictItemDTO {
	seen := make(map[string]model.DictItemDTO)
	order := make([]string, 0, len(presets)+len(a.dictMap[dictType])+1)

	addOrKeep := func(item model.DictItemDTO) {
		val := strings.TrimSpace(item.Value)
		if val == "" {
			return
		}
		item.Value = val
		if existing, ok := seen[val]; ok {
			if item.UseCount > existing.UseCount {
				seen[val] = item
			}
			return
		}
		seen[val] = item
		order = append(order, val)
	}

	if pref := strings.TrimSpace(preferred); pref != "" {
		addOrKeep(model.DictItemDTO{DictType: dictType, Value: pref, UseCount: 0, LastUsedAt: "默认"})
	}
	for _, item := range a.dictMap[dictType] {
		addOrKeep(item)
	}
	for _, p := range presets {
		addOrKeep(model.DictItemDTO{DictType: dictType, Value: p, UseCount: 0})
	}

	out := make([]model.DictItemDTO, 0, len(order))
	for _, val := range order {
		out = append(out, seen[val])
	}
	return out
}

func (a *buildBookApp) mergedOperatorOptions() []model.DictItemDTO {
	return a.mergedDictOptions(model.DictTypeOperator, a.operatorPresets, a.defaultOperator)
}

func (a *buildBookApp) mergedSystemOptions() []model.DictItemDTO {
	return a.mergedDictOptions(model.DictTypeSystem, a.systemPresets, "")
}

func (a *buildBookApp) addOperatorPreset(name string, makeDefault bool) bool {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return false
	}
	a.operatorPresets = normalizeStringPresets(append(a.operatorPresets, trimmed))
	if makeDefault {
		a.defaultOperator = trimmed
	}
	a.saveUIPrefs()
	return true
}

func (a *buildBookApp) removeOperatorPreset(idx int) {
	if idx < 0 || idx >= len(a.operatorPresets) {
		return
	}
	removed := a.operatorPresets[idx]
	next := append([]string(nil), a.operatorPresets[:idx]...)
	next = append(next, a.operatorPresets[idx+1:]...)
	a.operatorPresets = next
	if a.defaultOperator == removed {
		if len(a.operatorPresets) > 0 {
			a.defaultOperator = a.operatorPresets[0]
		} else {
			a.defaultOperator = ""
		}
	}
	a.saveUIPrefs()
}

func (a *buildBookApp) setDefaultOperator(name string) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return
	}
	a.operatorPresets = normalizeStringPresets(ensureStringInList(a.operatorPresets, trimmed))
	a.defaultOperator = trimmed
	a.saveUIPrefs()
}

func (a *buildBookApp) addSystemPreset(name string) bool {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return false
	}
	a.systemPresets = normalizeStringPresets(append(a.systemPresets, trimmed))
	a.saveUIPrefs()
	return true
}

func (a *buildBookApp) removeSystemPreset(idx int) {
	if idx < 0 || idx >= len(a.systemPresets) {
		return
	}
	next := append([]string(nil), a.systemPresets[:idx]...)
	next = append(next, a.systemPresets[idx+1:]...)
	a.systemPresets = next
	a.saveUIPrefs()
}

func normalizePresets(list []float64) []float64 {
	seen := make(map[float64]struct{}, len(list))
	out := make([]float64, 0, len(list))
	for _, v := range list {
		r := model.RoundMoney(v)
		if r <= 0 {
			continue
		}
		if _, ok := seen[r]; ok {
			continue
		}
		seen[r] = struct{}{}
		out = append(out, r)
	}
	if len(out) == 0 {
		return append([]float64(nil), defaultUnitAmountPresets...)
	}
	sort.Float64s(out)
	return out
}

func (a *buildBookApp) postUI(fn func()) {
	if !a.invalidator.Post(fn) {
		fn()
	}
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
	if err := a.refreshTemplates(); err != nil {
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
	if err := a.refreshSettingsData(); err != nil {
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

func (a *buildBookApp) refreshTemplates() error {
	list, err := a.templateSvc.ListTemplates()
	if err != nil {
		return err
	}
	a.templates = list
	return nil
}

func (a *buildBookApp) refreshSettingsData() error {
	if err := a.refreshDictList(); err != nil {
		return err
	}
	a.refreshAutoBackups()
	return nil
}

func (a *buildBookApp) refreshDictList() error {
	items, err := a.dictSvc.ListDictItems(a.dictFilterType)
	if err != nil {
		return err
	}
	q := strings.ToLower(strings.TrimSpace(a.dictSearchQuery))
	if q == "" {
		a.dictItems = items
	} else {
		filtered := make([]model.DictItemDTO, 0, len(items))
		for _, it := range items {
			label := strings.ToLower(dictTypeDisplayName(it.DictType))
			if strings.Contains(strings.ToLower(it.Value), q) || strings.Contains(label, q) {
				filtered = append(filtered, it)
			}
		}
		a.dictItems = filtered
	}
	a.dictSource.rows = a.dictItems
	a.lastDictKey = a.currentDictKey()
	return nil
}

func (a *buildBookApp) currentDictKey() string {
	return a.dictFilterType + "\x00" + strings.TrimSpace(a.dictSearchQuery)
}

func (a *buildBookApp) refreshAutoBackups() {
	list, err := a.store.ListAutoBackups()
	if err != nil {
		a.autoBackups = nil
		a.backupsSource.rows = nil
		return
	}
	a.autoBackups = list
	a.backupsSource.rows = list
}

func (a *buildBookApp) hasActiveFilter() bool {
	return strings.TrimSpace(a.filterKeyword) != "" ||
		strings.TrimSpace(a.filterSalesperson) != "" ||
		strings.TrimSpace(a.filterCustomer) != "" ||
		strings.TrimSpace(a.filterOperator) != "" ||
		strings.TrimSpace(a.filterSystem) != "" ||
		strings.TrimSpace(a.filterStartDate) != "" ||
		strings.TrimSpace(a.filterEndDate) != ""
}

func (a *buildBookApp) currentFilterKey() string {
	return strings.Join([]string{
		strings.TrimSpace(a.filterKeyword),
		strings.TrimSpace(a.filterSalesperson),
		strings.TrimSpace(a.filterCustomer),
		strings.TrimSpace(a.filterOperator),
		strings.TrimSpace(a.filterSystem),
		strings.TrimSpace(a.filterStartDate),
		strings.TrimSpace(a.filterEndDate),
	}, "\x00")
}

func (a *buildBookApp) currentOrderFilter() model.OrderFilter {
	return model.OrderFilter{
		Keyword:     strings.TrimSpace(a.filterKeyword),
		Salesperson: strings.TrimSpace(a.filterSalesperson),
		Customer:    strings.TrimSpace(a.filterCustomer),
		Operator:    strings.TrimSpace(a.filterOperator),
		System:      strings.TrimSpace(a.filterSystem),
		StartDate:   strings.TrimSpace(a.filterStartDate),
		EndDate:     strings.TrimSpace(a.filterEndDate),
	}
}

func (a *buildBookApp) refreshOrders() error {
	res, err := a.orderSvc.ListActiveOrders(a.currentOrderFilter())
	if err != nil {
		return err
	}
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
	} else {
		if allRes, err := a.orderSvc.ListActiveOrders(model.OrderFilter{}); err == nil {
			a.totalActiveCount = allRes.Summary.OrderCount
		}
	}

	a.rebuildOrderTableData()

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
	cols := make([]ui.TableColumn, 0, 8+len(cats))
	cols = append(cols,
		ui.TableColumn{Title: "日期", Width: 108, Sortable: true},
		ui.TableColumn{Title: "业务", Width: 76},
		ui.TableColumn{Title: "客户", Width: 112},
		ui.TableColumn{Title: "操作员", Width: 76},
		ui.TableColumn{Title: "系统", Width: 126},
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
		tailStart := 5 + len(cats)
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
	a.operatorSource.rows = res.ByOperator
	a.syncCharts()
	return nil
}

func (a *buildBookApp) syncCharts() {
	a.chartVersionSeed++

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
	checkedIDs := make(map[int64]struct{}, a.archiveSelection.Len())
	for idx := range a.archiveSelection.All() {
		if idx >= 0 && idx < len(a.archives) {
			checkedIDs[a.archives[idx].ID] = struct{}{}
		}
	}

	res, err := a.archiveSvc.ListArchives()
	if err != nil {
		return err
	}
	a.archives = res.Archives
	a.archiveSummary = res.Summary
	a.archivesSource.rows = res.Archives

	a.archiveSelection.Clear()
	for i, item := range a.archives {
		if _, ok := checkedIDs[item.ID]; ok {
			a.archiveSelection.Add(i)
		}
	}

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

	if a.archiveSearchActive {
		_ = a.runArchiveGlobalSearch()
	}
	return nil
}

func (a *buildBookApp) resetHardwareRows() {
	for _, cat := range model.HardwareCategories {
		a.hardwareRows[cat] = []*hardwareRow{{qtyText: "1"}}
	}
}

func (a *buildBookApp) resetTplHardwareRows() {
	for _, cat := range model.HardwareCategories {
		a.tplHardwareRows[cat] = []*hardwareRow{{qtyText: "1"}}
	}
}

func (a *buildBookApp) exportOrdersToExcel(title string, orders []model.OrderDTO) {
	if len(orders) == 0 {
		a.toaster.Show("无可导出记录", "当前列表为空", ui.ToastInfo)
		return
	}
	defaultName := sanitizeFileName(title) + ".xlsx"
	savePath, err := app.SaveFile(app.SaveFileOptions{
		Title:            "导出装机统计 Excel",
		SuggestedName:    defaultName,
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
	if strings.TrimSpace(savePath) == "" {
		return
	}
	savePath = ensureXLSXExt(savePath)
	if err := a.exportSvc.ExportOrdersToFile(title, orders, savePath); err != nil {
		a.toaster.Show("导出 Excel 失败", err.Error(), ui.ToastError)
		return
	}
	a.toaster.Show("Excel 导出成功", savePath, ui.ToastSuccess)
}

func (a *buildBookApp) openFinanceReportModal(title string, orders []ReportOrderLike) {
	if len(orders) == 0 {
		a.toaster.Show("无可汇报记录", "当前范围没有装机单", ui.ToastInfo)
		return
	}
	agg := aggregateFinanceSummary(orders)
	a.reportTitle = title
	a.reportText = formatFinanceReportFromStats(agg.Rows, agg.TotalMachines, agg.GpuMachines, agg.TotalAmount)
	a.reportTotalMachines = agg.TotalMachines
	a.reportGpuMachines = agg.GpuMachines
	a.reportTotalAmount = agg.TotalAmount
	a.reportCopied = false
	a.reportModalOpen = true
}

func (a *buildBookApp) openFinanceReportFromStats(title string, rows []SalespersonReportRow, totalMachines, gpuMachines int, totalAmount float64) {
	if len(rows) == 0 {
		a.toaster.Show("无可汇报记录", "当前统计范围暂无装机数据", ui.ToastInfo)
		return
	}
	a.reportTitle = title
	a.reportText = formatFinanceReportFromStats(rows, totalMachines, gpuMachines, totalAmount)
	a.reportTotalMachines = totalMachines
	a.reportGpuMachines = gpuMachines
	a.reportTotalAmount = totalAmount
	a.reportCopied = false
	a.reportModalOpen = true
}

func (a *buildBookApp) openExcelImportPicker(defaultTargetMode string) {
	paths, err := app.OpenFiles(app.OpenFileOptions{
		Title: "选择要导入的 Excel 装机统计 (.xlsx)",
		Filters: []app.FileFilter{
			{Name: "Excel 工作簿 (*.xlsx)", Pattern: "*.xlsx"},
		},
	})
	if err != nil {
		if errors.Is(err, app.ErrCanceled) {
			return
		}
		a.toaster.Show("打开文件选择框失败", err.Error(), ui.ToastError)
		return
	}
	if len(paths) == 0 || strings.TrimSpace(paths[0]) == "" {
		return
	}
	prev, err := a.importSvc.PreviewExcelFile(paths[0])
	if err != nil {
		a.toaster.Show("解析 Excel 失败", err.Error(), ui.ToastError)
		return
	}
	a.importPreview = &prev
	a.importSource.rows = prev.Rows
	a.importTargetMode = defaultTargetMode
	if a.importTargetMode != "archive" {
		a.importTargetMode = "active"
	}
	a.importArchiveName = prev.SuggestedArchiveName
	a.importSelection.Clear()
	for i, r := range prev.Rows {
		if r.Valid {
			a.importSelection.Add(i)
		}
	}
	a.importModalOpen = true
}

func openDirInOS(dir string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", dir)
	case "windows":
		cmd = exec.Command("explorer", dir)
	default:
		cmd = exec.Command("xdg-open", dir)
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("打开目录失败: %w", err)
	}
	return nil
}

// --- WebDAV helpers ---

func (a *buildBookApp) loadWebDAVConfig() {
	cfg, err := a.webdavSvc.GetConfig()
	if err != nil {
		return
	}
	a.webdavConfig = cfg
	a.webdavFormEnabled = cfg.Enabled
	a.webdavFormEndpoint = cfg.Endpoint
	a.webdavFormUsername = cfg.Username
	a.webdavFormPassword = cfg.Password
	a.webdavFormRemoteDir = cfg.RemoteDir
	if strings.TrimSpace(a.webdavFormRemoteDir) == "" {
		a.webdavFormRemoteDir = "BuildBook"
	}
	a.webdavFormAutoSync = cfg.AutoSync
}

func (a *buildBookApp) buildWebDAVFormDTO() model.WebDAVConfigDTO {
	dir := strings.TrimSpace(a.webdavFormRemoteDir)
	if dir == "" {
		dir = "BuildBook"
	}
	return model.WebDAVConfigDTO{
		Enabled:   a.webdavFormEnabled,
		Endpoint:  strings.TrimSpace(a.webdavFormEndpoint),
		Username:  strings.TrimSpace(a.webdavFormUsername),
		Password:  a.webdavFormPassword,
		RemoteDir: dir,
		AutoSync:  a.webdavFormAutoSync,
	}
}

func (a *buildBookApp) saveWebDAVForm(silent bool) bool {
	saved, err := a.webdavSvc.SaveConfig(a.buildWebDAVFormDTO())
	if err != nil {
		a.toaster.Show("保存 WebDAV 配置失败", err.Error(), ui.ToastError)
		return false
	}
	a.webdavConfig = saved
	a.webdavFormEndpoint = saved.Endpoint
	a.webdavFormRemoteDir = saved.RemoteDir
	if !silent {
		a.toaster.Show("WebDAV 配置已保存", "本地独立存储在 webdav.json，拉取云端不会被覆盖", ui.ToastSuccess)
	}
	return true
}

func (a *buildBookApp) scheduleWebDAVAutoUpload() {
	if !a.webdavConfig.Enabled || !a.webdavConfig.AutoSync || strings.TrimSpace(a.webdavConfig.Endpoint) == "" {
		return
	}
	a.autoUploadMu.Lock()
	defer a.autoUploadMu.Unlock()
	if a.autoUploadTimer != nil {
		a.autoUploadTimer.Stop()
	}
	a.autoUploadTimer = time.AfterFunc(1500*time.Millisecond, func() {
		a.postUI(func() {
			a.webdavUploadAsync(false, true)
		})
	})
}

func (a *buildBookApp) webdavUploadAsync(force, silent bool) {
	if a.webdavSyncing {
		return
	}
	a.webdavSyncing = true
	go func() {
		res, err := a.webdavSvc.Upload(force)
		a.postUI(func() {
			a.webdavSyncing = false
			if err != nil {
				title := "上传到 WebDAV 失败"
				if silent {
					title = "WebDAV 自动同步失败"
				}
				a.toaster.Show(title, err.Error(), ui.ToastError)
				return
			}
			if res.Conflict {
				a.webdavConflictMeta = res.RemoteMeta
				a.webdavConflictMessage = res.Message
				a.webdavConflictModalOpen = true
				if silent {
					a.toaster.Show("检测到云端冲突", "请在对话框中确认覆盖或改用拉取", ui.ToastInfo)
				}
				return
			}
			a.webdavConflictModalOpen = false
			a.webdavConflictMeta = nil
			a.webdavConflictMessage = ""
			a.loadWebDAVConfig()
			if res.RemoteMeta != nil {
				a.webdavRemoteStatus = &model.WebDAVStatusDTO{
					Connected:         true,
					Message:           res.Message,
					RemoteExists:      true,
					RemoteMeta:        res.RemoteMeta,
					LocalOrderCount:   res.RemoteMeta.OrderCount,
					LocalArchiveCount: res.RemoteMeta.ArchiveCount,
				}
			}
			if !silent {
				a.toaster.Show("WebDAV 上传成功", res.Message, ui.ToastSuccess)
			}
		})
	}()
}

func (a *buildBookApp) webdavDownloadAsync() {
	if a.webdavSyncing {
		return
	}
	a.webdavPullModalOpen = false
	a.webdavConflictModalOpen = false
	a.webdavConflictMeta = nil
	a.webdavConflictMessage = ""
	a.webdavSyncing = true
	go func() {
		res, err := a.webdavSvc.Download()
		a.postUI(func() {
			a.webdavSyncing = false
			if err != nil {
				a.toaster.Show("从 WebDAV 拉取失败", err.Error(), ui.ToastError)
				return
			}
			a.loadWebDAVConfig()
			_ = a.reloadAll()
			a.toaster.Show("云端同步完成", res.Message, ui.ToastSuccess)
		})
	}()
}

// --- Root Page & Sidebar ---

func (a *buildBookApp) page(c ui.C) {
	if !a.drawerOpen && !a.templateDrawerOpen && ui.Shortcut(c, ui.Primary, "n") {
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
			case tabTemplates:
				a.viewTemplates(c)
			case tabSettings:
				a.viewSettings(c)
			}
		})
	})

	a.viewOrderDrawer(c)
	a.viewDeleteModal(c)
	a.viewArchiveDialog(c)
	a.viewFinanceReportModal(c)
	a.viewExcelImportModal(c)
	a.viewTemplateDrawer(c)
	a.viewTemplateDeleteModal(c)
	a.viewArchiveRenameModal(c)
	a.viewUnarchiveModal(c)
	a.viewDictEditModal(c)
	a.viewDictDeleteModal(c)
	a.viewRestoreConfirmModal(c)
	a.viewAutoRestoreModal(c)
	a.viewWebDAVConflictModal(c)
	a.viewWebDAVPullModal(c)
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
					sub := "服务器装机簿"
					if a.demoMode {
						sub = "服务器装机簿 · 演示"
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
					{tabTemplates, "配置模板", len(a.templates)},
					{tabSettings, "词库与备份", 0},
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
						switch item.key {
						case tabStats:
							_ = a.refreshStats()
						case tabArchives:
							_ = a.refreshArchives()
						case tabTemplates:
							_ = a.refreshTemplates()
						case tabSettings:
							_ = a.refreshSettingsData()
						}
					}
				}
			})

			ui.Divider(c).FillWidth()

			// Footer: Quick WebDAV Sync + theme switcher & shortcuts
			ui.Column(c).FillWidth().Pad(12).Gap(10).Children(func() {
				if a.webdavConfig.Enabled {
					ui.Column(c).
						FillWidth().
						Pad(8).
						Gap(6).
						Radius(8).
						Background(theme.Selection).
						Border(1, theme.Border).
						Children(func() {
							ui.Row(c).FillWidth().Items(ui.Center).Children(func() {
								ui.Text(c, "WebDAV 云同步").FontSize(11).Bold().Color(theme.Primary)
								ui.Spacer(c)
								if a.webdavConfig.AutoSync {
									ui.Badge(c, "自动")
								}
							})
							ui.Row(c).FillWidth().Gap(6).Children(func() {
								if ui.Button(c, "上传").Grow(1).Disabled(a.webdavSyncing).Clicked() {
									a.webdavUploadAsync(false, false)
								}
								if ui.Button(c, "拉取").Outline().Grow(1).Disabled(a.webdavSyncing).Clicked() {
									a.webdavPullModalOpen = true
								}
							})
							if a.webdavConfig.LastSyncAt != "" {
								actionText := "已拉取"
								if a.webdavConfig.LastSyncAction == "upload" {
									actionText = "已上传"
								}
								ts := a.webdavConfig.LastSyncAt
								if len(ts) >= 16 {
									ts = ts[5:16]
								}
								ui.Text(c, ts+" · "+actionText).FontSize(10).Muted().Ellipsis()
							}
						})
				}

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
					a.saveUIPrefs()
				}
				ui.Column(c).Gap(2).Children(func() {
					ui.Text(c, "⌘/Ctrl + N 快速新建单据").FontSize(11).Muted()
					ui.Text(c, "⌘/Ctrl + Enter 保存表单").FontSize(11).Muted()
					ui.Text(c, "Shift + 滚轮 / 拖动滚动条横向浏览").FontSize(11).Muted()
				})
			})
		})
}

func newAppConfig(m *buildBookApp) app.Config {
	title := "BuildBook 装机簿"
	if m.demoMode {
		title = "BuildBook 装机簿 (演示数据)"
	}
	page := ui.NewPage(ui.PageConfig{
		View:          m.page,
		Theme:         &m.theme,
		ScrollbarSize: 10,
	})
	return ui.Configure(page, app.Config{
		Title:       title,
		Width:       1380,
		Height:      840,
		MinWidth:    1080,
		MinHeight:   680,
		Invalidator: &m.invalidator,
	})
}
