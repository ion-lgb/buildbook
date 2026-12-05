package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"buildbook/internal/db"
	"buildbook/internal/model"
	"buildbook/internal/service"
	wailsRuntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// App exposes all BuildBook backend services to the Wails frontend.
type App struct {
	ctx             context.Context
	store           *db.Store
	orderService    *service.OrderService
	archiveService  *service.ArchiveService
	dictService     *service.DictService
	templateService *service.TemplateService
	exportService   *service.ExportService
	importService   *service.ImportService
	statsService    *service.StatsService
	webdavService   *service.WebDAVService
	initErr         error
}

// NewApp creates a new App instance.
func NewApp() *App {
	return &App{}
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	dataDir, err := db.DefaultDataDir()
	if err != nil {
		a.initErr = err
		return
	}
	store, err := db.Open(filepath.Join(dataDir, "buildbook.db"))
	if err != nil {
		a.initErr = err
		return
	}
	a.store = store
	a.orderService = service.NewOrderService(store)
	a.archiveService = service.NewArchiveService(store)
	a.dictService = service.NewDictService(store)
	a.templateService = service.NewTemplateService(store)
	a.exportService = service.NewExportService()
	a.importService = service.NewImportService(store)
	a.statsService = service.NewStatsService(store)
	a.webdavService = service.NewWebDAVService(store)
}

func (a *App) shutdown(ctx context.Context) {
	if a.store != nil {
		_ = a.store.Close()
	}
}

func (a *App) ensureReady() error {
	if a.initErr != nil {
		return a.initErr
	}
	if a.store == nil {
		return fmt.Errorf("应用数据库尚未初始化")
	}
	return nil
}

// --- OrderService bindings ---

// ListActiveOrders returns active (unarchived) orders and their aggregate summary.
func (a *App) ListActiveOrders(filter model.OrderFilter) (model.OrderListResponse, error) {
	if err := a.ensureReady(); err != nil {
		return model.OrderListResponse{}, err
	}
	return a.orderService.ListActiveOrders(filter)
}

// CreateOrder creates a new assembly order and updates the autocomplete dictionary.
func (a *App) CreateOrder(req model.SaveOrderReq) (model.OrderDTO, error) {
	if err := a.ensureReady(); err != nil {
		return model.OrderDTO{}, err
	}
	return a.orderService.CreateOrder(req)
}

// UpdateOrder updates an existing assembly order and refreshes dictionary entries.
func (a *App) UpdateOrder(id int64, req model.SaveOrderReq) (model.OrderDTO, error) {
	if err := a.ensureReady(); err != nil {
		return model.OrderDTO{}, err
	}
	return a.orderService.UpdateOrder(id, req)
}

// DeleteOrder deletes an assembly order by ID.
func (a *App) DeleteOrder(id int64) error {
	if err := a.ensureReady(); err != nil {
		return err
	}
	return a.orderService.DeleteOrder(id)
}

// DeleteOrdersBatch deletes multiple active assembly orders by ID.
func (a *App) DeleteOrdersBatch(orderIDs []int64) (int, error) {
	if err := a.ensureReady(); err != nil {
		return 0, err
	}
	return a.orderService.DeleteOrdersBatch(orderIDs)
}

// DuplicateOrder returns a preset copy of an order with today's date for quick editing.
func (a *App) DuplicateOrder(id int64) (model.OrderDTO, error) {
	if err := a.ensureReady(); err != nil {
		return model.OrderDTO{}, err
	}
	return a.orderService.DuplicateOrder(id)
}

// --- ArchiveService bindings ---

// GetSuggestedArchiveName generates the default archive name from active orders' date range.
func (a *App) GetSuggestedArchiveName() (string, error) {
	if err := a.ensureReady(); err != nil {
		return "", err
	}
	return a.archiveService.GetSuggestedArchiveName()
}

// ArchiveActiveOrders archives all currently active orders under name after creating an automatic backup.
func (a *App) ArchiveActiveOrders(name string) (model.ArchiveDTO, error) {
	if err := a.ensureReady(); err != nil {
		return model.ArchiveDTO{}, err
	}
	_, _ = a.store.AutoBackup("before-archive", 15)
	return a.archiveService.ArchiveActiveOrders(name)
}

// ListArchives returns all historical archive batches and cumulative totals.
func (a *App) ListArchives() (model.ArchiveListResponse, error) {
	if err := a.ensureReady(); err != nil {
		return model.ArchiveListResponse{}, err
	}
	return a.archiveService.ListArchives()
}

// GetArchiveOrders returns a historical archive batch and all its contained orders.
func (a *App) GetArchiveOrders(archiveID int64) (model.ArchiveDetailResponse, error) {
	if err := a.ensureReady(); err != nil {
		return model.ArchiveDetailResponse{}, err
	}
	return a.archiveService.GetArchiveOrders(archiveID)
}

// UnarchiveBatch returns all orders in an archive batch back to active statistics.
func (a *App) UnarchiveBatch(archiveID int64) error {
	if err := a.ensureReady(); err != nil {
		return err
	}
	return a.archiveService.UnarchiveBatch(archiveID)
}

// RenameArchive updates the display name of an existing archive batch.
func (a *App) RenameArchive(archiveID int64, newName string) (model.ArchiveDTO, error) {
	if err := a.ensureReady(); err != nil {
		return model.ArchiveDTO{}, err
	}
	return a.archiveService.RenameArchive(archiveID, newName)
}

// SearchArchivedOrders searches orders across all historical archive batches.
func (a *App) SearchArchivedOrders(filter model.OrderFilter) (model.ArchivedSearchResponse, error) {
	if err := a.ensureReady(); err != nil {
		return model.ArchivedSearchResponse{}, err
	}
	return a.archiveService.SearchArchivedOrders(filter)
}

// GetMultiArchiveOrders returns chronological orders across multiple selected archive batches.
func (a *App) GetMultiArchiveOrders(archiveIDs []int64) ([]model.OrderDTO, error) {
	if err := a.ensureReady(); err != nil {
		return nil, err
	}
	_, orders, err := a.archiveService.GetMultiArchiveOrders(archiveIDs)
	return orders, err
}

// --- DictService bindings ---

// ListDictItems returns dictionary entries for a specific dictType (or all when empty).
func (a *App) ListDictItems(dictType string) ([]model.DictItemDTO, error) {
	if err := a.ensureReady(); err != nil {
		return nil, err
	}
	return a.dictService.ListDictItems(dictType)
}

// ListAllDictMap returns all dictionary entries grouped by dictType for fast frontend caching.
func (a *App) ListAllDictMap() (map[string][]model.DictItemDTO, error) {
	if err := a.ensureReady(); err != nil {
		return nil, err
	}
	return a.dictService.ListAllDictMap()
}

// UpdateDictItem renames or merges a dictionary entry.
func (a *App) UpdateDictItem(id int64, newValue string) error {
	if err := a.ensureReady(); err != nil {
		return err
	}
	return a.dictService.UpdateDictItem(id, newValue)
}

// UpdateDictItemWithSync renames or merges a dictionary entry and optionally syncs historical orders.
func (a *App) UpdateDictItemWithSync(id int64, newValue string, syncOrders bool) error {
	if err := a.ensureReady(); err != nil {
		return err
	}
	return a.dictService.UpdateDictItemWithSync(id, newValue, syncOrders)
}

// --- StatsService bindings ---

// GetAnalytics returns grouped salesperson/customer breakdowns and archive batch trends.
func (a *App) GetAnalytics(scope string) (model.AnalyticsResponse, error) {
	if err := a.ensureReady(); err != nil {
		return model.AnalyticsResponse{}, err
	}
	return a.statsService.GetAnalytics(scope)
}

// DeleteDictItem deletes a dictionary entry.
func (a *App) DeleteDictItem(id int64) error {
	if err := a.ensureReady(); err != nil {
		return err
	}
	return a.dictService.DeleteDictItem(id)
}

// --- TemplateService bindings ---

// ListTemplates returns all saved configuration templates.
func (a *App) ListTemplates() ([]model.TemplateDTO, error) {
	if err := a.ensureReady(); err != nil {
		return nil, err
	}
	return a.templateService.ListTemplates()
}

// SaveTemplate creates or updates a configuration template.
func (a *App) SaveTemplate(req model.SaveTemplateReq) (model.TemplateDTO, error) {
	if err := a.ensureReady(); err != nil {
		return model.TemplateDTO{}, err
	}
	return a.templateService.SaveTemplate(req)
}

// DeleteTemplate deletes a configuration template.
func (a *App) DeleteTemplate(id int64) error {
	if err := a.ensureReady(); err != nil {
		return err
	}
	return a.templateService.DeleteTemplate(id)
}

// --- ExportService & BackupService bindings ---

// ExportActiveToExcel prompts for a save path and exports current active orders without archiving.
func (a *App) ExportActiveToExcel(filter model.OrderFilter) (string, error) {
	if err := a.ensureReady(); err != nil {
		return "", err
	}
	orders, err := a.orderService.ListActiveOrdersForExport(filter)
	if err != nil {
		return "", err
	}
	if len(orders) == 0 {
		return "", fmt.Errorf("当前筛选结果为空，没有可导出的装机单")
	}

	title := fmt.Sprintf("装机统计（%s 至 %s）", orders[0].OrderDate, orders[len(orders)-1].OrderDate)
	defaultName := sanitizeFileName(title) + ".xlsx"

	savePath, err := wailsRuntime.SaveFileDialog(a.ctx, wailsRuntime.SaveDialogOptions{
		Title:           "导出装机统计 Excel",
		DefaultFilename: defaultName,
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: "Excel 工作簿 (*.xlsx)", Pattern: "*.xlsx"},
		},
	})
	if err != nil {
		return "", fmt.Errorf("打开保存对话框失败: %w", err)
	}
	if savePath == "" {
		return "", nil
	}
	savePath = ensureXLSXExt(savePath)

	if err := a.exportService.ExportOrdersToFile(title, orders, savePath); err != nil {
		return "", err
	}
	return savePath, nil
}

// ExportArchiveToExcel prompts for a save path and exports a historical archive batch.
func (a *App) ExportArchiveToExcel(archiveID int64) (string, error) {
	if err := a.ensureReady(); err != nil {
		return "", err
	}
	detail, err := a.archiveService.GetArchiveOrders(archiveID)
	if err != nil {
		return "", err
	}

	title := detail.Archive.Name
	if strings.TrimSpace(title) == "" {
		title = fmt.Sprintf("装机统计（%s 至 %s）", detail.Archive.StartDate, detail.Archive.EndDate)
	}
	defaultName := sanitizeFileName(title) + ".xlsx"

	savePath, err := wailsRuntime.SaveFileDialog(a.ctx, wailsRuntime.SaveDialogOptions{
		Title:           "重新导出归档 Excel",
		DefaultFilename: defaultName,
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: "Excel 工作簿 (*.xlsx)", Pattern: "*.xlsx"},
		},
	})
	if err != nil {
		return "", fmt.Errorf("打开保存对话框失败: %w", err)
	}
	if savePath == "" {
		return "", nil
	}
	savePath = ensureXLSXExt(savePath)

	if err := a.exportService.ExportOrdersToFile(title, detail.Orders, savePath); err != nil {
		return "", err
	}
	return savePath, nil
}

// ArchiveAndExportExcel confirms the export file path first, writes the Excel report, then seals active orders into an archive.
func (a *App) ArchiveAndExportExcel(name string) (model.ArchiveExportResponse, error) {
	if err := a.ensureReady(); err != nil {
		return model.ArchiveExportResponse{}, err
	}
	orders, err := a.orderService.ListActiveOrdersForExport(model.OrderFilter{})
	if err != nil {
		return model.ArchiveExportResponse{}, err
	}
	if len(orders) == 0 {
		return model.ArchiveExportResponse{}, fmt.Errorf("当前统计中没有可归档的装机单")
	}

	archiveName := strings.TrimSpace(name)
	if archiveName == "" {
		archiveName = fmt.Sprintf("%s 至 %s 装机统计", orders[0].OrderDate, orders[len(orders)-1].OrderDate)
	}
	defaultName := sanitizeFileName(archiveName) + ".xlsx"

	savePath, err := wailsRuntime.SaveFileDialog(a.ctx, wailsRuntime.SaveDialogOptions{
		Title:           "归档并导出 Excel",
		DefaultFilename: defaultName,
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: "Excel 工作簿 (*.xlsx)", Pattern: "*.xlsx"},
		},
	})
	if err != nil {
		return model.ArchiveExportResponse{}, fmt.Errorf("打开保存对话框失败: %w", err)
	}
	if savePath == "" {
		return model.ArchiveExportResponse{Cancelled: true}, nil
	}
	savePath = ensureXLSXExt(savePath)

	if err := a.exportService.ExportOrdersToFile(archiveName, orders, savePath); err != nil {
		return model.ArchiveExportResponse{}, err
	}

	_, _ = a.store.AutoBackup("before-archive", 15)

	archive, err := a.archiveService.ArchiveActiveOrders(archiveName)
	if err != nil {
		return model.ArchiveExportResponse{}, err
	}
	return model.ArchiveExportResponse{
		Archive:  archive,
		FilePath: savePath,
	}, nil
}

// ArchiveSelectedAndExportExcel exports and archives only the selected active orders (or all active orders when orderIDs is empty).
func (a *App) ArchiveSelectedAndExportExcel(name string, orderIDs []int64) (model.ArchiveExportResponse, error) {
	if err := a.ensureReady(); err != nil {
		return model.ArchiveExportResponse{}, err
	}
	if len(orderIDs) == 0 {
		return a.ArchiveAndExportExcel(name)
	}

	orders, err := a.orderService.ListActiveOrdersByIDsForExport(orderIDs)
	if err != nil {
		return model.ArchiveExportResponse{}, err
	}

	archiveName := strings.TrimSpace(name)
	if archiveName == "" {
		archiveName = fmt.Sprintf("%s 至 %s 装机统计", orders[0].OrderDate, orders[len(orders)-1].OrderDate)
	}
	defaultName := sanitizeFileName(archiveName) + ".xlsx"

	savePath, err := wailsRuntime.SaveFileDialog(a.ctx, wailsRuntime.SaveDialogOptions{
		Title:           "部分归档并导出 Excel",
		DefaultFilename: defaultName,
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: "Excel 工作簿 (*.xlsx)", Pattern: "*.xlsx"},
		},
	})
	if err != nil {
		return model.ArchiveExportResponse{}, fmt.Errorf("打开保存对话框失败: %w", err)
	}
	if savePath == "" {
		return model.ArchiveExportResponse{Cancelled: true}, nil
	}
	savePath = ensureXLSXExt(savePath)

	if err := a.exportService.ExportOrdersToFile(archiveName, orders, savePath); err != nil {
		return model.ArchiveExportResponse{}, err
	}

	_, _ = a.store.AutoBackup("before-archive", 15)

	archive, err := a.archiveService.ArchiveSelectedOrders(archiveName, orderIDs)
	if err != nil {
		return model.ArchiveExportResponse{}, err
	}
	return model.ArchiveExportResponse{
		Archive:  archive,
		FilePath: savePath,
	}, nil
}

// ExportSelectedActiveToExcel prompts for a save path and exports only the selected active orders without archiving.
func (a *App) ExportSelectedActiveToExcel(orderIDs []int64) (string, error) {
	if err := a.ensureReady(); err != nil {
		return "", err
	}
	orders, err := a.orderService.ListActiveOrdersByIDsForExport(orderIDs)
	if err != nil {
		return "", err
	}

	title := fmt.Sprintf("装机统计（%s 至 %s，共 %d 单）", orders[0].OrderDate, orders[len(orders)-1].OrderDate, len(orders))
	defaultName := sanitizeFileName(title) + ".xlsx"

	savePath, err := wailsRuntime.SaveFileDialog(a.ctx, wailsRuntime.SaveDialogOptions{
		Title:           "导出已选装机单 Excel",
		DefaultFilename: defaultName,
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: "Excel 工作簿 (*.xlsx)", Pattern: "*.xlsx"},
		},
	})
	if err != nil {
		return "", fmt.Errorf("打开保存对话框失败: %w", err)
	}
	if savePath == "" {
		return "", nil
	}
	savePath = ensureXLSXExt(savePath)

	if err := a.exportService.ExportOrdersToFile(title, orders, savePath); err != nil {
		return "", err
	}
	return savePath, nil
}

// PickAndPreviewExcelImport prompts for an .xlsx file and returns parsed preview rows.
func (a *App) PickAndPreviewExcelImport() (model.ExcelImportPreviewDTO, error) {
	if err := a.ensureReady(); err != nil {
		return model.ExcelImportPreviewDTO{}, err
	}
	openPath, err := wailsRuntime.OpenFileDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title: "选择要导入的 Excel 装机统计 (.xlsx)",
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: "Excel 工作簿 (*.xlsx)", Pattern: "*.xlsx"},
		},
	})
	if err != nil {
		return model.ExcelImportPreviewDTO{}, fmt.Errorf("打开文件选择框失败: %w", err)
	}
	if openPath == "" {
		return model.ExcelImportPreviewDTO{Cancelled: true}, nil
	}
	return a.importService.PreviewExcelFile(openPath)
}

// CommitExcelImport creates an automatic backup and imports validated Excel rows into BuildBook.
func (a *App) CommitExcelImport(req model.ExcelImportReq) (model.ExcelImportResultDTO, error) {
	if err := a.ensureReady(); err != nil {
		return model.ExcelImportResultDTO{}, err
	}
	_, _ = a.store.AutoBackup("before-import", 15)
	return a.importService.CommitExcelImport(req)
}

// ExportMultipleArchivesToExcel merges selected archive batches into one Excel workbook.
func (a *App) ExportMultipleArchivesToExcel(archiveIDs []int64) (string, error) {
	if err := a.ensureReady(); err != nil {
		return "", err
	}
	archives, orders, err := a.archiveService.GetMultiArchiveOrders(archiveIDs)
	if err != nil {
		return "", err
	}
	if len(orders) == 0 {
		return "", fmt.Errorf("选中的归档批次中没有装机记录")
	}

	title := fmt.Sprintf("装机合并统计（%s 至 %s，共 %d 批）", orders[0].OrderDate, orders[len(orders)-1].OrderDate, len(archives))
	if len(archives) == 1 && strings.TrimSpace(archives[0].Name) != "" {
		title = archives[0].Name
	}
	defaultName := sanitizeFileName(title) + ".xlsx"

	savePath, err := wailsRuntime.SaveFileDialog(a.ctx, wailsRuntime.SaveDialogOptions{
		Title:           "合并导出归档 Excel",
		DefaultFilename: defaultName,
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: "Excel 工作簿 (*.xlsx)", Pattern: "*.xlsx"},
		},
	})
	if err != nil {
		return "", fmt.Errorf("打开保存对话框失败: %w", err)
	}
	if savePath == "" {
		return "", nil
	}
	savePath = ensureXLSXExt(savePath)

	if err := a.exportService.ExportOrdersToFile(title, orders, savePath); err != nil {
		return "", err
	}
	return savePath, nil
}

// GetDataDir returns the directory path holding buildbook.db.
func (a *App) GetDataDir() (string, error) {
	if err := a.ensureReady(); err != nil {
		return "", err
	}
	return a.store.DataDir(), nil
}

// OpenDataDir opens the application data directory in the OS file manager.
func (a *App) OpenDataDir() error {
	if err := a.ensureReady(); err != nil {
		return err
	}
	return openDirInOS(a.store.DataDir())
}

// OpenBackupsDir ensures the automatic backups directory exists and opens it in the OS file manager.
func (a *App) OpenBackupsDir() error {
	if err := a.ensureReady(); err != nil {
		return err
	}
	dir := a.store.BackupsDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("创建备份目录失败: %w", err)
	}
	return openDirInOS(dir)
}

// ListAutoBackups lists automatic and snapshot .db files in the backups directory.
func (a *App) ListAutoBackups() ([]model.BackupFileDTO, error) {
	if err := a.ensureReady(); err != nil {
		return nil, err
	}
	return a.store.ListAutoBackups()
}

// RestoreFromBackupPath restores the active database from a snapshot inside the backups directory.
func (a *App) RestoreFromBackupPath(path string) error {
	if err := a.ensureReady(); err != nil {
		return err
	}
	cleanTarget := filepath.Clean(path)
	cleanDir := filepath.Clean(a.store.BackupsDir())
	rel, err := filepath.Rel(cleanDir, cleanTarget)
	if err != nil || rel == "." || strings.HasPrefix(rel, "..") {
		return fmt.Errorf("只能从自动备份目录恢复快照文件")
	}
	return a.store.RestoreFrom(cleanTarget)
}

// --- WebDAVService bindings ---

// GetWebDAVConfig returns the saved WebDAV synchronization configuration.
func (a *App) GetWebDAVConfig() (model.WebDAVConfigDTO, error) {
	if err := a.ensureReady(); err != nil {
		return model.WebDAVConfigDTO{}, err
	}
	return a.webdavService.GetConfig()
}

// SaveWebDAVConfig validates and persists the WebDAV configuration.
func (a *App) SaveWebDAVConfig(cfg model.WebDAVConfigDTO) (model.WebDAVConfigDTO, error) {
	if err := a.ensureReady(); err != nil {
		return model.WebDAVConfigDTO{}, err
	}
	return a.webdavService.SaveConfig(cfg)
}

// TestWebDAVConnection tests connectivity and checks whether a remote snapshot exists.
func (a *App) TestWebDAVConnection(cfg model.WebDAVConfigDTO) (model.WebDAVStatusDTO, error) {
	if err := a.ensureReady(); err != nil {
		return model.WebDAVStatusDTO{}, err
	}
	return a.webdavService.TestConnection(cfg)
}

// GetWebDAVRemoteStatus inspects the remote WebDAV directory using saved credentials.
func (a *App) GetWebDAVRemoteStatus() (model.WebDAVStatusDTO, error) {
	if err := a.ensureReady(); err != nil {
		return model.WebDAVStatusDTO{}, err
	}
	return a.webdavService.GetRemoteStatus()
}

// WebDAVUpload uploads a consistent local database snapshot to WebDAV.
func (a *App) WebDAVUpload(force bool) (model.WebDAVSyncResultDTO, error) {
	if err := a.ensureReady(); err != nil {
		return model.WebDAVSyncResultDTO{}, err
	}
	return a.webdavService.Upload(force)
}

// WebDAVDownload downloads and restores the database snapshot from WebDAV after auto-backing up locally.
func (a *App) WebDAVDownload() (model.WebDAVSyncResultDTO, error) {
	if err := a.ensureReady(); err != nil {
		return model.WebDAVSyncResultDTO{}, err
	}
	return a.webdavService.Download()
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

// BackupDatabase prompts for a destination file and writes a consistent SQLite snapshot using VACUUM INTO.
func (a *App) BackupDatabase() (string, error) {
	if err := a.ensureReady(); err != nil {
		return "", err
	}
	defaultName := fmt.Sprintf("buildbook-backup-%s.db", time.Now().Format("20060102-150405"))
	savePath, err := wailsRuntime.SaveFileDialog(a.ctx, wailsRuntime.SaveDialogOptions{
		Title:           "备份数据库文件",
		DefaultFilename: defaultName,
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: "SQLite 数据库 (*.db)", Pattern: "*.db"},
		},
	})
	if err != nil {
		return "", fmt.Errorf("打开保存对话框失败: %w", err)
	}
	if savePath == "" {
		return "", nil
	}
	if !strings.HasSuffix(strings.ToLower(savePath), ".db") {
		savePath += ".db"
	}

	if err := a.store.BackupTo(savePath); err != nil {
		return "", err
	}
	return savePath, nil
}

// RestoreDatabase prompts for a backup .db file, validates it, and restores it as the active database.
func (a *App) RestoreDatabase() (string, error) {
	if err := a.ensureReady(); err != nil {
		return "", err
	}
	openPath, err := wailsRuntime.OpenFileDialog(a.ctx, wailsRuntime.OpenDialogOptions{
		Title: "选择要恢复的数据库备份文件",
		Filters: []wailsRuntime.FileFilter{
			{DisplayName: "SQLite 数据库 (*.db)", Pattern: "*.db;*.sqlite;*.sqlite3"},
		},
	})
	if err != nil {
		return "", fmt.Errorf("打开文件选择框失败: %w", err)
	}
	if openPath == "" {
		return "", nil
	}
	if err := a.store.RestoreFrom(openPath); err != nil {
		return "", err
	}
	return openPath, nil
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
