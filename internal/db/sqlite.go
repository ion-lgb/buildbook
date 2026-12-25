package db

import (
	"database/sql"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"buildbook/internal/model"
	_ "modernc.org/sqlite"
)

const schemaSQL = `
CREATE TABLE IF NOT EXISTS archives (
    id             INTEGER PRIMARY KEY AUTOINCREMENT,
    name           TEXT NOT NULL,
    start_date     TEXT NOT NULL,
    end_date       TEXT NOT NULL,
    order_count    INTEGER NOT NULL DEFAULT 0,
    total_machines INTEGER NOT NULL DEFAULT 0,
    total_amount   REAL NOT NULL DEFAULT 0,
    archived_at    DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS assembly_orders (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    archive_id   INTEGER REFERENCES archives(id) ON DELETE SET NULL,
    order_date   TEXT NOT NULL,
    salesperson  TEXT NOT NULL,
    customer     TEXT NOT NULL,
    operator     TEXT NOT NULL DEFAULT '',
    system_name  TEXT NOT NULL DEFAULT '',
    machine_qty  INTEGER NOT NULL DEFAULT 1,
    unit_amount  REAL NOT NULL DEFAULT 0,
    total_amount REAL NOT NULL DEFAULT 0,
    created_at   DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at   DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS order_hardware_items (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    order_id   INTEGER NOT NULL REFERENCES assembly_orders(id) ON DELETE CASCADE,
    category   TEXT NOT NULL,
    model_name TEXT NOT NULL,
    quantity   INTEGER NOT NULL DEFAULT 1,
    sort_order INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS autocomplete_dict (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    dict_type    TEXT NOT NULL,
    value        TEXT NOT NULL,
    use_count    INTEGER NOT NULL DEFAULT 1,
    last_used_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(dict_type, value)
);

CREATE TABLE IF NOT EXISTS build_templates (
    id                  INTEGER PRIMARY KEY AUTOINCREMENT,
    name                TEXT NOT NULL UNIQUE,
    items_json          TEXT NOT NULL,
    default_unit_amount REAL NOT NULL DEFAULT 0,
    created_at          DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_orders_archive_id ON assembly_orders(archive_id);
CREATE INDEX IF NOT EXISTS idx_orders_date       ON assembly_orders(order_date);
CREATE INDEX IF NOT EXISTS idx_hw_order_id       ON order_hardware_items(order_id);
CREATE INDEX IF NOT EXISTS idx_dict_type_count   ON autocomplete_dict(dict_type, use_count DESC, last_used_at DESC);
`

var requiredTables = []string{
	"archives",
	"assembly_orders",
	"order_hardware_items",
	"autocomplete_dict",
	"build_templates",
}

// Store wraps the SQLite database connection with thread-safe lifecycle, backup, and restore support.
type Store struct {
	mu     sync.RWMutex
	db     *sql.DB
	dbPath string
}

// DefaultDataDir returns the platform-specific application data directory for BuildBook.
func DefaultDataDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve user home dir: %w", err)
	}
	switch runtime.GOOS {
	case "darwin":
		return filepath.Join(home, "Library", "Application Support", "BuildBook"), nil
	case "windows":
		if appData := os.Getenv("APPDATA"); appData != "" {
			return filepath.Join(appData, "BuildBook"), nil
		}
		return filepath.Join(home, "AppData", "Roaming", "BuildBook"), nil
	default:
		if xdg := os.Getenv("XDG_DATA_HOME"); xdg != "" {
			return filepath.Join(xdg, "BuildBook"), nil
		}
		return filepath.Join(home, ".local", "share", "BuildBook"), nil
	}
}

// Open initializes the SQLite database at dbPath, configures WAL + foreign keys, and applies migrations.
func Open(dbPath string) (*Store, error) {
	cleanPath := filepath.Clean(dbPath)
	if err := os.MkdirAll(filepath.Dir(cleanPath), 0o755); err != nil {
		return nil, fmt.Errorf("create database directory: %w", err)
	}
	conn, err := openSQLiteConn(cleanPath)
	if err != nil {
		return nil, err
	}
	if err := applySchemaAndMigrations(conn); err != nil {
		_ = conn.Close()
		return nil, err
	}
	return &Store{
		db:     conn,
		dbPath: cleanPath,
	}, nil
}

func applySchemaAndMigrations(conn *sql.DB) error {
	if _, err := conn.Exec(schemaSQL); err != nil {
		return fmt.Errorf("apply database schema: %w", err)
	}
	rows, err := conn.Query(`PRAGMA table_info(assembly_orders)`)
	if err != nil {
		return fmt.Errorf("inspect assembly_orders columns: %w", err)
	}
	defer rows.Close()

	hasOperator := false
	hasSystem := false
	for rows.Next() {
		var cid int
		var name, colType string
		var notNull int
		var dfltValue sql.NullString
		var pk int
		if err := rows.Scan(&cid, &name, &colType, &notNull, &dfltValue, &pk); err != nil {
			return fmt.Errorf("scan assembly_orders column info: %w", err)
		}
		switch name {
		case "operator":
			hasOperator = true
		case "system_name":
			hasSystem = true
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterate assembly_orders column info: %w", err)
	}
	if !hasOperator {
		if _, err := conn.Exec(`ALTER TABLE assembly_orders ADD COLUMN operator TEXT NOT NULL DEFAULT ''`); err != nil {
			return fmt.Errorf("migrate assembly_orders.operator: %w", err)
		}
	}
	if !hasSystem {
		if _, err := conn.Exec(`ALTER TABLE assembly_orders ADD COLUMN system_name TEXT NOT NULL DEFAULT ''`); err != nil {
			return fmt.Errorf("migrate assembly_orders.system_name: %w", err)
		}
	}
	return nil
}

func openSQLiteConn(dbPath string) (*sql.DB, error) {
	conn, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite database: %w", err)
	}
	// Single open connection prevents SQLITE_BUSY across goroutines while WAL handles concurrency.
	conn.SetMaxOpenConns(1)

	pragmas := []string{
		"PRAGMA foreign_keys = ON;",
		"PRAGMA journal_mode = WAL;",
		"PRAGMA busy_timeout = 5000;",
	}
	for _, p := range pragmas {
		if _, err := conn.Exec(p); err != nil {
			_ = conn.Close()
			return nil, fmt.Errorf("execute %q: %w", p, err)
		}
	}
	return conn, nil
}

// Path returns the active SQLite database file path.
func (s *Store) Path() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.dbPath
}

// DataDir returns the directory containing the SQLite database file.
func (s *Store) DataDir() string {
	return filepath.Dir(s.Path())
}

// BackupsDir returns the directory used for automatic SQLite backup snapshots.
func (s *Store) BackupsDir() string {
	return filepath.Join(s.DataDir(), "backups")
}

// AutoBackup writes a timestamped snapshot to BackupsDir and prunes old auto-backups beyond maxKeep.
func (s *Store) AutoBackup(reason string, maxKeep int) (string, error) {
	dir := s.BackupsDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("create backups directory: %w", err)
	}

	tag := strings.TrimSpace(reason)
	if tag == "" {
		tag = "auto"
	}
	tag = strings.NewReplacer("/", "-", "\\", "-", " ", "-").Replace(tag)

	stamp := time.Now().Format("20060102-150405")
	base := fmt.Sprintf("buildbook-auto-%s-%s", stamp, tag)
	destPath := filepath.Join(dir, base+".db")
	for suffix := 2; ; suffix++ {
		if _, err := os.Stat(destPath); os.IsNotExist(err) {
			break
		}
		destPath = filepath.Join(dir, fmt.Sprintf("%s-%d.db", base, suffix))
	}

	if err := s.BackupTo(destPath); err != nil {
		return "", err
	}

	if maxKeep > 0 {
		if err := pruneAutoBackups(dir, maxKeep); err != nil {
			return destPath, err
		}
	}
	return destPath, nil
}

// ListAutoBackups returns backup snapshots in BackupsDir sorted newest first.
func (s *Store) ListAutoBackups() ([]model.BackupFileDTO, error) {
	dir := s.BackupsDir()
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return make([]model.BackupFileDTO, 0), nil
		}
		return nil, fmt.Errorf("read backups directory: %w", err)
	}

	files := make([]model.BackupFileDTO, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasSuffix(strings.ToLower(name), ".db") {
			continue
		}
		info, infoErr := entry.Info()
		if infoErr != nil {
			continue
		}
		files = append(files, model.BackupFileDTO{
			Name:      name,
			Path:      filepath.Join(dir, name),
			SizeBytes: info.Size(),
			ModTime:   info.ModTime().Format("2006-01-02 15:04:05"),
		})
	}

	sort.Slice(files, func(i, j int) bool {
		if files[i].ModTime != files[j].ModTime {
			return files[i].ModTime > files[j].ModTime
		}
		return files[i].Name > files[j].Name
	})
	return files, nil
}

func pruneAutoBackups(dir string, maxKeep int) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("read backups directory for pruning: %w", err)
	}
	type backupEntry struct {
		name    string
		modTime time.Time
	}
	var autoFiles []backupEntry
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if strings.HasPrefix(name, "buildbook-auto-") && strings.HasSuffix(strings.ToLower(name), ".db") {
			info, infoErr := e.Info()
			if infoErr != nil {
				continue
			}
			autoFiles = append(autoFiles, backupEntry{name: name, modTime: info.ModTime()})
		}
	}
	if len(autoFiles) <= maxKeep {
		return nil
	}
	sort.Slice(autoFiles, func(i, j int) bool {
		if !autoFiles[i].modTime.Equal(autoFiles[j].modTime) {
			return autoFiles[i].modTime.After(autoFiles[j].modTime)
		}
		return autoFiles[i].name > autoFiles[j].name
	})
	for _, stale := range autoFiles[maxKeep:] {
		_ = os.Remove(filepath.Join(dir, stale.name))
	}
	return nil
}

// Close closes the underlying database connection.
func (s *Store) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.db != nil {
		err := s.db.Close()
		s.db = nil
		return err
	}
	return nil
}

// WithRead executes fn while holding a read lock on the database handle.
func (s *Store) WithRead(fn func(db *sql.DB) error) error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.db == nil {
		return fmt.Errorf("database is closed")
	}
	return fn(s.db)
}

// WithWrite executes fn inside a transaction while holding a read lock (SQLite serializes writers via MaxOpenConns=1).
func (s *Store) WithWrite(fn func(tx *sql.Tx) error) error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.db == nil {
		return fmt.Errorf("database is closed")
	}
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}
	return nil
}

// BackupTo creates a consistent snapshot of the active SQLite database at destPath using VACUUM INTO.
func (s *Store) BackupTo(destPath string) error {
	cleanDest := filepath.Clean(destPath)
	if cleanDest == s.Path() {
		return fmt.Errorf("备份路径不能与当前数据库文件相同")
	}
	if err := os.MkdirAll(filepath.Dir(cleanDest), 0o755); err != nil {
		return fmt.Errorf("create backup directory: %w", err)
	}

	// VACUUM INTO fails if target exists, so write to a unique temp file in the same dir and rename.
	tmpFile, err := os.CreateTemp(filepath.Dir(cleanDest), ".buildbook-backup-*.db")
	if err != nil {
		return fmt.Errorf("create temp backup path: %w", err)
	}
	tmpPath := tmpFile.Name()
	_ = tmpFile.Close()
	_ = os.Remove(tmpPath)
	defer os.Remove(tmpPath)

	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.db == nil {
		return fmt.Errorf("database is closed")
	}

	if _, err := s.db.Exec("VACUUM INTO ?", tmpPath); err != nil {
		return fmt.Errorf("vacuum backup failed: %w", err)
	}
	if err := os.Rename(tmpPath, cleanDest); err != nil {
		return fmt.Errorf("finalize backup file: %w", err)
	}
	return nil
}

// RestoreFrom validates a backup file and atomically replaces the active SQLite database.
func (s *Store) RestoreFrom(srcPath string) error {
	cleanSrc := filepath.Clean(srcPath)
	if cleanSrc == s.Path() {
		return fmt.Errorf("恢复文件不能是当前正在使用的数据库")
	}
	if err := validateBackupFile(cleanSrc); err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.db != nil {
		if err := s.db.Close(); err != nil {
			return fmt.Errorf("close active database: %w", err)
		}
		s.db = nil
	}

	// Remove stale WAL/SHM files before replacing main database file.
	_ = os.Remove(s.dbPath + "-wal")
	_ = os.Remove(s.dbPath + "-shm")

	if err := copyFileAtomically(cleanSrc, s.dbPath); err != nil {
		// Attempt to reopen existing database so Store stays usable on copy failure.
		if reopened, reopenErr := openSQLiteConn(s.dbPath); reopenErr == nil {
			s.db = reopened
		}
		return err
	}

	reopened, err := openSQLiteConn(s.dbPath)
	if err != nil {
		return fmt.Errorf("reopen restored database: %w", err)
	}
	if err := applySchemaAndMigrations(reopened); err != nil {
		_ = reopened.Close()
		return fmt.Errorf("verify schema after restore: %w", err)
	}
	s.db = reopened
	return nil
}

func validateBackupFile(srcPath string) error {
	info, err := os.Stat(srcPath)
	if err != nil {
		return fmt.Errorf("无法读取备份文件: %w", err)
	}
	if info.IsDir() || info.Size() == 0 {
		return fmt.Errorf("备份文件无效或为空")
	}

	conn, err := sql.Open("sqlite", srcPath)
	if err != nil {
		return fmt.Errorf("无法打开备份数据库: %w", err)
	}
	defer conn.Close()

	var integrity string
	if err := conn.QueryRow("PRAGMA integrity_check;").Scan(&integrity); err != nil {
		return fmt.Errorf("备份文件损坏或非 SQLite 数据库: %w", err)
	}
	if strings.ToLower(strings.TrimSpace(integrity)) != "ok" {
		return fmt.Errorf("数据库完整性校验失败: %s", integrity)
	}

	rows, err := conn.Query(`SELECT name FROM sqlite_master WHERE type = 'table'`)
	if err != nil {
		return fmt.Errorf("读取备份表结构失败: %w", err)
	}
	defer rows.Close()

	found := make(map[string]bool)
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return fmt.Errorf("扫描表结构失败: %w", err)
		}
		found[name] = true
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("遍历表结构失败: %w", err)
	}

	for _, req := range requiredTables {
		if !found[req] {
			return fmt.Errorf("备份文件缺少必要数据表 %q，不是有效的 BuildBook 备份", req)
		}
	}
	return nil
}

func copyFileAtomically(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("open source backup: %w", err)
	}
	defer in.Close()

	tmpFile, err := os.CreateTemp(filepath.Dir(dst), ".buildbook-restore-*.db")
	if err != nil {
		return fmt.Errorf("create temp restore file: %w", err)
	}
	tmpPath := tmpFile.Name()

	_, copyErr := io.Copy(tmpFile, in)
	syncErr := tmpFile.Sync()
	closeErr := tmpFile.Close()
	if copyErr != nil || syncErr != nil || closeErr != nil {
		_ = os.Remove(tmpPath)
		if copyErr != nil {
			return fmt.Errorf("copy backup data: %w", copyErr)
		}
		if syncErr != nil {
			return fmt.Errorf("sync restored data: %w", syncErr)
		}
		return fmt.Errorf("close restored file: %w", closeErr)
	}

	if err := os.Rename(tmpPath, dst); err != nil {
		_ = os.Remove(tmpPath)
		return fmt.Errorf("replace database file: %w", err)
	}
	return nil
}
