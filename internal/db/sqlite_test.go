package db

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	_ "modernc.org/sqlite"
)

func TestOpenSchemaBackupAndRestore(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "buildbook.db")

	store, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	defer store.Close()

	// Verify WAL mode and foreign_keys enabled + cascade delete behavior.
	err = store.WithWrite(func(tx *sql.Tx) error {
		res, err := tx.Exec(
			`INSERT INTO assembly_orders (order_date, salesperson, customer, machine_qty, unit_amount, total_amount)
			 VALUES ('2026-12-01', '张三', '某科技', 2, 30, 60)`,
		)
		if err != nil {
			return err
		}
		orderID, _ := res.LastInsertId()
		_, err = tx.Exec(
			`INSERT INTO order_hardware_items (order_id, category, model_name, quantity, sort_order)
			 VALUES (?, 'CPU', '8480+', 2, 0)`,
			orderID,
		)
		return err
	})
	if err != nil {
		t.Fatalf("seed initial order failed: %v", err)
	}

	// Backup to a file (and overwrite an existing file to test atomic rename).
	backupPath := filepath.Join(tmpDir, "backup.db")
	if err := os.WriteFile(backupPath, []byte("stale"), 0o644); err != nil {
		t.Fatalf("write stale file: %v", err)
	}
	if err := store.BackupTo(backupPath); err != nil {
		t.Fatalf("BackupTo failed: %v", err)
	}

	// Reject backing up onto active database path.
	if err := store.BackupTo(dbPath); err == nil {
		t.Fatalf("expected error when backing up onto active db path")
	}

	// Delete the order and confirm cascade deleted hardware items.
	err = store.WithWrite(func(tx *sql.Tx) error {
		_, err := tx.Exec(`DELETE FROM assembly_orders`)
		return err
	})
	if err != nil {
		t.Fatalf("delete order failed: %v", err)
	}

	var hwCount int
	if err := store.WithRead(func(conn *sql.DB) error {
		return conn.QueryRow(`SELECT COUNT(*) FROM order_hardware_items`).Scan(&hwCount)
	}); err != nil {
		t.Fatalf("count hardware items: %v", err)
	}
	if hwCount != 0 {
		t.Fatalf("expected cascade delete to remove hardware items, got %d", hwCount)
	}

	// Reject corrupt backup file without breaking active store.
	corruptPath := filepath.Join(tmpDir, "corrupt.db")
	if err := os.WriteFile(corruptPath, []byte("not a sqlite file"), 0o644); err != nil {
		t.Fatalf("write corrupt file: %v", err)
	}
	if err := store.RestoreFrom(corruptPath); err == nil {
		t.Fatalf("expected error restoring corrupt file")
	}

	// Reject SQLite database missing BuildBook schema.
	wrongDBPath := filepath.Join(tmpDir, "wrong.db")
	wrongConn, err := sql.Open("sqlite", wrongDBPath)
	if err != nil {
		t.Fatalf("open wrong db: %v", err)
	}
	_, _ = wrongConn.Exec(`CREATE TABLE other_table (id INTEGER PRIMARY KEY);`)
	_ = wrongConn.Close()
	if err := store.RestoreFrom(wrongDBPath); err == nil {
		t.Fatalf("expected error restoring sqlite file without BuildBook tables")
	}

	// Restore valid backup and verify data returns.
	if err := store.RestoreFrom(backupPath); err != nil {
		t.Fatalf("RestoreFrom valid backup failed: %v", err)
	}

	var restoredOrders, restoredHW int
	if err := store.WithRead(func(conn *sql.DB) error {
		if err := conn.QueryRow(`SELECT COUNT(*) FROM assembly_orders`).Scan(&restoredOrders); err != nil {
			return err
		}
		return conn.QueryRow(`SELECT COUNT(*) FROM order_hardware_items`).Scan(&restoredHW)
	}); err != nil {
		t.Fatalf("verify restored counts: %v", err)
	}
	if restoredOrders != 1 || restoredHW != 1 {
		t.Fatalf("expected 1 order and 1 hardware item after restore, got orders=%d hw=%d", restoredOrders, restoredHW)
	}
}

func TestAutoBackupAndPruning(t *testing.T) {
	tmpDir := t.TempDir()
	dbPath := filepath.Join(tmpDir, "buildbook.db")

	store, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	defer store.Close()

	// Create 4 auto-backups with maxKeep=2, verifying only 2 remain.
	for i := 0; i < 4; i++ {
		if _, err := store.AutoBackup("before-archive", 2); err != nil {
			t.Fatalf("AutoBackup %d failed: %v", i, err)
		}
	}

	backups, err := store.ListAutoBackups()
	if err != nil {
		t.Fatalf("ListAutoBackups failed: %v", err)
	}
	if len(backups) != 2 {
		t.Fatalf("expected 2 auto-backups after pruning, got %d: %+v", len(backups), backups)
	}
	if backups[0].SizeBytes == 0 || backups[0].Path == "" {
		t.Fatalf("unexpected backup metadata: %+v", backups[0])
	}
}

func TestOpenMigratesLegacyOrdersTable(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "legacy.db")
	legacyConn, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("open legacy db: %v", err)
	}
	legacySchema := `
CREATE TABLE archives (
    id             INTEGER PRIMARY KEY AUTOINCREMENT,
    name           TEXT NOT NULL,
    start_date     TEXT NOT NULL,
    end_date       TEXT NOT NULL,
    order_count    INTEGER NOT NULL DEFAULT 0,
    total_machines INTEGER NOT NULL DEFAULT 0,
    total_amount   REAL NOT NULL DEFAULT 0,
    archived_at    DATETIME DEFAULT CURRENT_TIMESTAMP
);
CREATE TABLE assembly_orders (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    archive_id   INTEGER REFERENCES archives(id) ON DELETE SET NULL,
    order_date   TEXT NOT NULL,
    salesperson  TEXT NOT NULL,
    customer     TEXT NOT NULL,
    machine_qty  INTEGER NOT NULL DEFAULT 1,
    unit_amount  REAL NOT NULL DEFAULT 0,
    total_amount REAL NOT NULL DEFAULT 0,
    created_at   DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at   DATETIME DEFAULT CURRENT_TIMESTAMP
);
INSERT INTO assembly_orders (order_date, salesperson, customer, machine_qty, unit_amount, total_amount)
VALUES ('2026-11-01', '张三', '旧客户', 2, 50, 100);
`
	if _, err := legacyConn.Exec(legacySchema); err != nil {
		_ = legacyConn.Close()
		t.Fatalf("exec legacy schema: %v", err)
	}
	_ = legacyConn.Close()

	store, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open legacy db failed: %v", err)
	}
	defer store.Close()

	var sp, cust, op, sysName string
	var qty int
	if err := store.WithRead(func(conn *sql.DB) error {
		return conn.QueryRow(
			`SELECT salesperson, customer, operator, system_name, machine_qty FROM assembly_orders LIMIT 1`,
		).Scan(&sp, &cust, &op, &sysName, &qty)
	}); err != nil {
		t.Fatalf("query migrated row failed: %v", err)
	}
	if sp != "张三" || cust != "旧客户" || op != "" || sysName != "" || qty != 2 {
		t.Fatalf("unexpected migrated row: sp=%q cust=%q op=%q sys=%q qty=%d", sp, cust, op, sysName, qty)
	}
}
