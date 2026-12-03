package service

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"buildbook/internal/db"
	"buildbook/internal/model"
)

const (
	webdavConfigFileName = "webdav.json"
	webdavMetaFileName   = "sync-meta.json"
	webdavDBFileName     = "buildbook.db"
	defaultRemoteDir     = "BuildBook"
	propfindBody         = `<?xml version="1.0" encoding="utf-8" ?><D:propfind xmlns:D="DAV:"><D:prop><D:resourcetype/></D:prop></D:propfind>`
)

var errWebDAVNotFound = errors.New("webdav resource not found")

// WebDAVService synchronizes the SQLite database snapshot with a remote WebDAV server.
type WebDAVService struct {
	store      *db.Store
	httpClient *http.Client
	cfgMu      sync.Mutex
	syncMu     sync.Mutex
}

// NewWebDAVService creates a WebDAVService backed by store.
func NewWebDAVService(store *db.Store) *WebDAVService {
	return &WebDAVService{
		store: store,
		httpClient: &http.Client{
			Timeout: 60 * time.Second,
		},
	}
}

func (s *WebDAVService) configPath() string {
	return filepath.Join(s.store.DataDir(), webdavConfigFileName)
}

// GetConfig loads the persisted WebDAV configuration from webdav.json.
func (s *WebDAVService) GetConfig() (model.WebDAVConfigDTO, error) {
	s.cfgMu.Lock()
	defer s.cfgMu.Unlock()
	return s.readConfigLocked()
}

func (s *WebDAVService) readConfigLocked() (model.WebDAVConfigDTO, error) {
	cfg := model.WebDAVConfigDTO{
		RemoteDir: defaultRemoteDir,
	}
	raw, err := os.ReadFile(s.configPath())
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return cfg, fmt.Errorf("读取 WebDAV 配置失败: %w", err)
	}
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return cfg, fmt.Errorf("解析 WebDAV 配置失败: %w", err)
	}
	if strings.TrimSpace(cfg.RemoteDir) == "" {
		cfg.RemoteDir = defaultRemoteDir
	}
	return cfg, nil
}

func (s *WebDAVService) writeConfigLocked(cfg model.WebDAVConfigDTO) error {
	if err := os.MkdirAll(s.store.DataDir(), 0o755); err != nil {
		return fmt.Errorf("创建配置目录失败: %w", err)
	}
	encoded, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return fmt.Errorf("序列化 WebDAV 配置失败: %w", err)
	}
	if err := os.WriteFile(s.configPath(), encoded, 0o600); err != nil {
		return fmt.Errorf("保存 WebDAV 配置失败: %w", err)
	}
	return nil
}

// SaveConfig validates and persists WebDAV settings to webdav.json (outside buildbook.db).
func (s *WebDAVService) SaveConfig(input model.WebDAVConfigDTO) (model.WebDAVConfigDTO, error) {
	s.cfgMu.Lock()
	defer s.cfgMu.Unlock()

	prev, err := s.readConfigLocked()
	if err != nil {
		prev = model.WebDAVConfigDTO{}
	}

	endpoint, err := normalizeEndpoint(input.Endpoint, input.Enabled)
	if err != nil {
		return model.WebDAVConfigDTO{}, err
	}
	remoteDir := normalizeRemoteDir(input.RemoteDir)

	next := model.WebDAVConfigDTO{
		Enabled:   input.Enabled,
		Endpoint:  endpoint,
		Username:  strings.TrimSpace(input.Username),
		Password:  input.Password,
		RemoteDir: remoteDir,
		AutoSync:  input.AutoSync,
	}

	// Preserve sync metadata if endpoint and remoteDir stayed the same.
	if prev.Endpoint == next.Endpoint && prev.RemoteDir == next.RemoteDir {
		next.LastSyncAt = prev.LastSyncAt
		next.LastSyncAction = prev.LastSyncAction
		next.LastSyncMessage = prev.LastSyncMessage
		next.LastRemoteHash = prev.LastRemoteHash
	}

	if err := s.writeConfigLocked(next); err != nil {
		return model.WebDAVConfigDTO{}, err
	}
	return next, nil
}

// TestConnection verifies WebDAV credentials and inspects any existing remote snapshot.
func (s *WebDAVService) TestConnection(input model.WebDAVConfigDTO) (model.WebDAVStatusDTO, error) {
	endpoint, err := normalizeEndpoint(input.Endpoint, true)
	if err != nil {
		return model.WebDAVStatusDTO{}, err
	}
	cfg := model.WebDAVConfigDTO{
		Enabled:   true,
		Endpoint:  endpoint,
		Username:  strings.TrimSpace(input.Username),
		Password:  input.Password,
		RemoteDir: normalizeRemoteDir(input.RemoteDir),
	}
	return s.inspectRemote(cfg)
}

// GetRemoteStatus inspects the remote snapshot using the saved WebDAV configuration.
func (s *WebDAVService) GetRemoteStatus() (model.WebDAVStatusDTO, error) {
	cfg, err := s.GetConfig()
	if err != nil {
		return model.WebDAVStatusDTO{}, err
	}
	if strings.TrimSpace(cfg.Endpoint) == "" {
		return model.WebDAVStatusDTO{}, fmt.Errorf("请先配置 WebDAV 服务器地址")
	}
	return s.inspectRemote(cfg)
}

func (s *WebDAVService) inspectRemote(cfg model.WebDAVConfigDTO) (model.WebDAVStatusDTO, error) {
	status := model.WebDAVStatusDTO{}
	orders, archives, err := s.localCounts()
	if err == nil {
		status.LocalOrderCount = orders
		status.LocalArchiveCount = archives
	}

	if err := s.propfind(cfg, cfg.Endpoint); err != nil {
		return status, err
	}
	status.Connected = true

	dirURL := joinRemoteURL(cfg.Endpoint, cfg.RemoteDir)
	meta, metaErr := s.fetchRemoteMeta(cfg, dirURL)
	if metaErr == nil {
		status.RemoteExists = true
		status.RemoteMeta = meta
		status.Message = fmt.Sprintf("连接成功，云端已有备份（%d 单 / %d 归档）", meta.OrderCount, meta.ArchiveCount)
		return status, nil
	}
	if !errors.Is(metaErr, errWebDAVNotFound) {
		return status, metaErr
	}

	// Fallback check if buildbook.db exists without sync-meta.json.
	dbExists, headErr := s.headExists(cfg, joinRemoteURL(dirURL, webdavDBFileName))
	if headErr != nil {
		return status, headErr
	}
	if dbExists {
		status.RemoteExists = true
		status.Message = "连接成功，云端已有 buildbook.db 文件"
	} else {
		status.Message = "连接成功，云端暂无备份数据（首次上传时将自动创建目录）"
	}
	return status, nil
}

// Upload exports a consistent snapshot of the local database and uploads it to WebDAV.
func (s *WebDAVService) Upload(force bool) (model.WebDAVSyncResultDTO, error) {
	s.syncMu.Lock()
	defer s.syncMu.Unlock()

	cfg, err := s.GetConfig()
	if err != nil {
		return model.WebDAVSyncResultDTO{}, err
	}
	endpoint, err := normalizeEndpoint(cfg.Endpoint, true)
	if err != nil {
		return model.WebDAVSyncResultDTO{}, err
	}
	cfg.Endpoint = endpoint
	cfg.RemoteDir = normalizeRemoteDir(cfg.RemoteDir)

	if err := s.ensureRemoteDir(cfg); err != nil {
		return model.WebDAVSyncResultDTO{}, err
	}

	// Create local consistent snapshot first so we can compute exact hash & counts.
	tmpFile, err := os.CreateTemp("", "buildbook-webdav-up-*.db")
	if err != nil {
		return model.WebDAVSyncResultDTO{}, fmt.Errorf("创建临时快照失败: %w", err)
	}
	tmpPath := tmpFile.Name()
	_ = tmpFile.Close()
	_ = os.Remove(tmpPath)
	defer os.Remove(tmpPath)

	if err := s.store.BackupTo(tmpPath); err != nil {
		return model.WebDAVSyncResultDTO{}, fmt.Errorf("生成本地一致性快照失败: %w", err)
	}
	snapHash, snapSize, err := fileSHA256AndSize(tmpPath)
	if err != nil {
		return model.WebDAVSyncResultDTO{}, fmt.Errorf("计算快照校验和失败: %w", err)
	}
	orderCount, archiveCount, err := s.localCounts()
	if err != nil {
		return model.WebDAVSyncResultDTO{}, err
	}

	dirURL := joinRemoteURL(cfg.Endpoint, cfg.RemoteDir)
	remoteMeta, metaErr := s.fetchRemoteMeta(cfg, dirURL)
	if metaErr != nil && !errors.Is(metaErr, errWebDAVNotFound) {
		return model.WebDAVSyncResultDTO{}, metaErr
	}

	// Conflict detection: remote has a different snapshot not last seen by this device.
	if !force && remoteMeta != nil && remoteMeta.SHA256 != "" &&
		remoteMeta.SHA256 != cfg.LastRemoteHash && remoteMeta.SHA256 != snapHash {
		return model.WebDAVSyncResultDTO{
			Success:    false,
			Action:     "upload",
			Conflict:   true,
			Message:    fmt.Sprintf("检测到云端有其他设备上传的新数据（%s，%d 单），请确认是否覆盖或改用拉取", remoteMeta.UpdatedAt, remoteMeta.OrderCount),
			RemoteMeta: remoteMeta,
		}, nil
	}

	// Upload buildbook.db first, then sync-meta.json.
	dbURL := joinRemoteURL(dirURL, webdavDBFileName)
	if err := s.putFile(cfg, dbURL, tmpPath, "application/octet-stream"); err != nil {
		return model.WebDAVSyncResultDTO{}, err
	}

	hostname, _ := os.Hostname()
	nowStr := time.Now().Format("2006-01-02 15:04:05")
	newMeta := model.WebDAVRemoteMeta{
		Version:      1,
		UpdatedAt:    nowStr,
		SHA256:       snapHash,
		SizeBytes:    snapSize,
		Hostname:     hostname,
		OS:           runtime.GOOS,
		OrderCount:   orderCount,
		ArchiveCount: archiveCount,
	}
	metaBytes, err := json.MarshalIndent(newMeta, "", "  ")
	if err != nil {
		return model.WebDAVSyncResultDTO{}, fmt.Errorf("序列化云端元数据失败: %w", err)
	}
	metaURL := joinRemoteURL(dirURL, webdavMetaFileName)
	if err := s.putBytes(cfg, metaURL, metaBytes, "application/json; charset=utf-8"); err != nil {
		return model.WebDAVSyncResultDTO{}, err
	}

	msg := fmt.Sprintf("已上传至云端（%d 单 / %d 归档）", orderCount, archiveCount)
	s.recordSyncState(nowStr, "upload", msg, snapHash)

	return model.WebDAVSyncResultDTO{
		Success:    true,
		Action:     "upload",
		Conflict:   false,
		Message:    msg,
		SyncedAt:   nowStr,
		RemoteMeta: &newMeta,
	}, nil
}

// Download pulls buildbook.db from WebDAV, verifies integrity, auto-backups local DB, and restores.
func (s *WebDAVService) Download() (model.WebDAVSyncResultDTO, error) {
	s.syncMu.Lock()
	defer s.syncMu.Unlock()

	cfg, err := s.GetConfig()
	if err != nil {
		return model.WebDAVSyncResultDTO{}, err
	}
	endpoint, err := normalizeEndpoint(cfg.Endpoint, true)
	if err != nil {
		return model.WebDAVSyncResultDTO{}, err
	}
	cfg.Endpoint = endpoint
	cfg.RemoteDir = normalizeRemoteDir(cfg.RemoteDir)

	dirURL := joinRemoteURL(cfg.Endpoint, cfg.RemoteDir)
	remoteMeta, metaErr := s.fetchRemoteMeta(cfg, dirURL)
	if metaErr != nil && !errors.Is(metaErr, errWebDAVNotFound) {
		return model.WebDAVSyncResultDTO{}, metaErr
	}

	tmpFile, err := os.CreateTemp("", "buildbook-webdav-down-*.db")
	if err != nil {
		return model.WebDAVSyncResultDTO{}, fmt.Errorf("创建临时下载文件失败: %w", err)
	}
	tmpPath := tmpFile.Name()
	_ = tmpFile.Close()
	defer os.Remove(tmpPath)

	dbURL := joinRemoteURL(dirURL, webdavDBFileName)
	if err := s.downloadToFile(cfg, dbURL, tmpPath); err != nil {
		if errors.Is(err, errWebDAVNotFound) {
			return model.WebDAVSyncResultDTO{}, fmt.Errorf("云端暂无 buildbook.db 备份文件，请先从源设备上传")
		}
		return model.WebDAVSyncResultDTO{}, err
	}

	dlHash, _, err := fileSHA256AndSize(tmpPath)
	if err != nil {
		return model.WebDAVSyncResultDTO{}, fmt.Errorf("校验下载文件失败: %w", err)
	}
	if remoteMeta != nil && remoteMeta.SHA256 != "" && remoteMeta.SHA256 != dlHash {
		return model.WebDAVSyncResultDTO{}, fmt.Errorf("云端文件校验失败（SHA-256 不匹配），请重试")
	}

	// Safety snapshot before overwriting local database.
	_, _ = s.store.AutoBackup("before-webdav-pull", 15)

	if err := s.store.RestoreFrom(tmpPath); err != nil {
		return model.WebDAVSyncResultDTO{}, fmt.Errorf("恢复云端数据失败: %w", err)
	}

	orderCount, archiveCount, _ := s.localCounts()
	nowStr := time.Now().Format("2006-01-02 15:04:05")
	msg := fmt.Sprintf("已从云端拉取恢复（%d 单 / %d 归档）", orderCount, archiveCount)
	s.recordSyncState(nowStr, "download", msg, dlHash)

	return model.WebDAVSyncResultDTO{
		Success:    true,
		Action:     "download",
		Conflict:   false,
		Message:    msg,
		SyncedAt:   nowStr,
		RemoteMeta: remoteMeta,
	}, nil
}

func (s *WebDAVService) recordSyncState(syncAt, action, message, remoteHash string) {
	s.cfgMu.Lock()
	defer s.cfgMu.Unlock()
	cfg, err := s.readConfigLocked()
	if err != nil {
		return
	}
	cfg.LastSyncAt = syncAt
	cfg.LastSyncAction = action
	cfg.LastSyncMessage = message
	if remoteHash != "" {
		cfg.LastRemoteHash = remoteHash
	}
	_ = s.writeConfigLocked(cfg)
}

func (s *WebDAVService) localCounts() (int, int, error) {
	var orders, archives int
	err := s.store.WithRead(func(conn *sql.DB) error {
		if err := conn.QueryRow(`SELECT COUNT(*) FROM assembly_orders`).Scan(&orders); err != nil {
			return err
		}
		return conn.QueryRow(`SELECT COUNT(*) FROM archives`).Scan(&archives)
	})
	return orders, archives, err
}

func (s *WebDAVService) propfind(cfg model.WebDAVConfigDTO, targetURL string) error {
	req, err := http.NewRequest("PROPFIND", targetURL, strings.NewReader(propfindBody))
	if err != nil {
		return fmt.Errorf("构造 WebDAV 请求失败: %w", err)
	}
	req.Header.Set("Depth", "0")
	req.Header.Set("Content-Type", "application/xml; charset=utf-8")
	applyBasicAuth(req, cfg)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("连接 WebDAV 服务器失败: %w", err)
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)

	if resp.StatusCode == http.StatusOK || resp.StatusCode == http.StatusMultiStatus {
		return nil
	}
	return formatHTTPError(resp.StatusCode, "连接测试")
}

func (s *WebDAVService) ensureRemoteDir(cfg model.WebDAVConfigDTO) error {
	segments := splitRemoteDirSegments(cfg.RemoteDir)
	current := strings.TrimRight(cfg.Endpoint, "/")
	for _, seg := range segments {
		current = current + "/" + url.PathEscape(seg)
		req, err := http.NewRequest("MKCOL", current, nil)
		if err != nil {
			return fmt.Errorf("创建远程目录请求失败: %w", err)
		}
		applyBasicAuth(req, cfg)
		resp, err := s.httpClient.Do(req)
		if err != nil {
			return fmt.Errorf("创建远程目录失败: %w", err)
		}
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()

		switch resp.StatusCode {
		case http.StatusOK, http.StatusCreated, http.StatusNoContent,
			http.StatusMovedPermanently, http.StatusFound, http.StatusMethodNotAllowed:
			// Created or already exists.
		default:
			return formatHTTPError(resp.StatusCode, "创建远程目录")
		}
	}
	return nil
}

func (s *WebDAVService) fetchRemoteMeta(cfg model.WebDAVConfigDTO, dirURL string) (*model.WebDAVRemoteMeta, error) {
	metaURL := joinRemoteURL(dirURL, webdavMetaFileName)
	req, err := http.NewRequest(http.MethodGet, metaURL, nil)
	if err != nil {
		return nil, fmt.Errorf("读取云端元数据失败: %w", err)
	}
	applyBasicAuth(req, cfg)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("获取云端元数据失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		_, _ = io.Copy(io.Discard, resp.Body)
		return nil, errWebDAVNotFound
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		_, _ = io.Copy(io.Discard, resp.Body)
		return nil, formatHTTPError(resp.StatusCode, "读取云端元数据")
	}

	var meta model.WebDAVRemoteMeta
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&meta); err != nil {
		return nil, fmt.Errorf("解析云端元数据失败: %w", err)
	}
	return &meta, nil
}

func (s *WebDAVService) headExists(cfg model.WebDAVConfigDTO, targetURL string) (bool, error) {
	req, err := http.NewRequest(http.MethodHead, targetURL, nil)
	if err != nil {
		return false, err
	}
	applyBasicAuth(req, cfg)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return false, fmt.Errorf("检查云端文件失败: %w", err)
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)

	if resp.StatusCode == http.StatusNotFound {
		return false, nil
	}
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return true, nil
	}
	return false, formatHTTPError(resp.StatusCode, "检查云端文件")
}

func (s *WebDAVService) putFile(cfg model.WebDAVConfigDTO, targetURL, filePath, contentType string) error {
	f, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("打开本地快照失败: %w", err)
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return fmt.Errorf("读取快照大小失败: %w", err)
	}

	req, err := http.NewRequest(http.MethodPut, targetURL, f)
	if err != nil {
		return fmt.Errorf("构造上传请求失败: %w", err)
	}
	req.ContentLength = info.Size()
	req.Header.Set("Content-Type", contentType)
	applyBasicAuth(req, cfg)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("上传文件到 WebDAV 失败: %w", err)
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}
	return formatHTTPError(resp.StatusCode, "上传文件")
}

func (s *WebDAVService) putBytes(cfg model.WebDAVConfigDTO, targetURL string, data []byte, contentType string) error {
	req, err := http.NewRequest(http.MethodPut, targetURL, bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("构造上传请求失败: %w", err)
	}
	req.ContentLength = int64(len(data))
	req.Header.Set("Content-Type", contentType)
	applyBasicAuth(req, cfg)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("上传元数据失败: %w", err)
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}
	return formatHTTPError(resp.StatusCode, "上传元数据")
}

func (s *WebDAVService) downloadToFile(cfg model.WebDAVConfigDTO, targetURL, destPath string) error {
	req, err := http.NewRequest(http.MethodGet, targetURL, nil)
	if err != nil {
		return fmt.Errorf("构造下载请求失败: %w", err)
	}
	applyBasicAuth(req, cfg)

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("从 WebDAV 下载失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		_, _ = io.Copy(io.Discard, resp.Body)
		return errWebDAVNotFound
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		_, _ = io.Copy(io.Discard, resp.Body)
		return formatHTTPError(resp.StatusCode, "下载云端数据库")
	}

	out, err := os.Create(destPath)
	if err != nil {
		return fmt.Errorf("创建临时文件失败: %w", err)
	}
	_, copyErr := io.Copy(out, resp.Body)
	closeErr := out.Close()
	if copyErr != nil {
		return fmt.Errorf("写入下载数据失败: %w", copyErr)
	}
	if closeErr != nil {
		return fmt.Errorf("关闭下载文件失败: %w", closeErr)
	}
	return nil
}

func applyBasicAuth(req *http.Request, cfg model.WebDAVConfigDTO) {
	if cfg.Username != "" || cfg.Password != "" {
		req.SetBasicAuth(cfg.Username, cfg.Password)
	}
}

func formatHTTPError(status int, op string) error {
	switch status {
	case http.StatusUnauthorized:
		return fmt.Errorf("%s失败 (401)：WebDAV 用户名或应用密码错误", op)
	case http.StatusForbidden:
		return fmt.Errorf("%s失败 (403)：无权限访问该 WebDAV 目录", op)
	case http.StatusNotFound:
		return fmt.Errorf("%s失败 (404)：远程 WebDAV 地址或路径不存在", op)
	case http.StatusConflict:
		return fmt.Errorf("%s失败 (409)：父级目录不存在或路径冲突", op)
	default:
		return fmt.Errorf("%s失败：WebDAV 服务器返回状态码 %d", op, status)
	}
}

func normalizeEndpoint(raw string, required bool) (string, error) {
	trimmed := strings.TrimSpace(raw)
	trimmed = strings.TrimRight(trimmed, "/")
	if trimmed == "" {
		if required {
			return "", fmt.Errorf("请填写 WebDAV 服务器地址（如 https://dav.jianguoyun.com/dav/）")
		}
		return "", nil
	}
	u, err := url.Parse(trimmed)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", fmt.Errorf("WebDAV 地址格式无效，需以 http:// 或 https:// 开头")
	}
	return trimmed, nil
}

func normalizeRemoteDir(raw string) string {
	segments := splitRemoteDirSegments(raw)
	if len(segments) == 0 {
		return defaultRemoteDir
	}
	return strings.Join(segments, "/")
}

func splitRemoteDirSegments(raw string) []string {
	parts := strings.Split(strings.Trim(raw, "/ "), "/")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" && p != "." && p != ".." {
			out = append(out, p)
		}
	}
	return out
}

func joinRemoteURL(base string, pathOrFile string) string {
	trimmedBase := strings.TrimRight(base, "/")
	segments := splitRemoteDirSegments(pathOrFile)
	for _, seg := range segments {
		trimmedBase += "/" + url.PathEscape(seg)
	}
	return trimmedBase
}

func fileSHA256AndSize(path string) (string, int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()

	h := sha256.New()
	n, err := io.Copy(h, f)
	if err != nil {
		return "", 0, err
	}
	return hex.EncodeToString(h.Sum(nil)), n, nil
}
