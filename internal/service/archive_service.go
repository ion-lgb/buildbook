package service

import (
	"database/sql"
	"fmt"
	"strings"

	"buildbook/internal/db"
	"buildbook/internal/model"
)

// ArchiveService handles manual settlement archiving, historical queries, and unarchive rollback.
type ArchiveService struct {
	store *db.Store
}

// NewArchiveService creates a new ArchiveService backed by store.
func NewArchiveService(store *db.Store) *ArchiveService {
	return &ArchiveService{store: store}
}

// GetSuggestedArchiveName returns the default archive title based on active orders' date span.
func (s *ArchiveService) GetSuggestedArchiveName() (string, error) {
	var suggested string
	err := s.store.WithRead(func(conn *sql.DB) error {
		var count int
		var minDate, maxDate sql.NullString
		if err := conn.QueryRow(
			`SELECT COUNT(*), MIN(order_date), MAX(order_date)
			 FROM assembly_orders WHERE archive_id IS NULL`,
		).Scan(&count, &minDate, &maxDate); err != nil {
			return fmt.Errorf("query active date span: %w", err)
		}
		if count == 0 || !minDate.Valid || !maxDate.Valid {
			suggested = ""
			return nil
		}
		suggested = fmt.Sprintf("%s 至 %s 装机统计", minDate.String, maxDate.String)
		return nil
	})
	return suggested, err
}

// ArchiveActiveOrders seals all currently unarchived orders into a new archive batch.
func (s *ArchiveService) ArchiveActiveOrders(name string) (model.ArchiveDTO, error) {
	var archive model.ArchiveDTO
	trimmedName := strings.TrimSpace(name)

	err := s.store.WithWrite(func(tx *sql.Tx) error {
		var count, totalMachines int
		var totalAmount float64
		var minDate, maxDate sql.NullString

		if err := tx.QueryRow(
			`SELECT COUNT(*), COALESCE(MIN(order_date), ''), COALESCE(MAX(order_date), ''),
			        COALESCE(SUM(machine_qty), 0), COALESCE(SUM(total_amount), 0)
			 FROM assembly_orders WHERE archive_id IS NULL`,
		).Scan(&count, &minDate, &maxDate, &totalMachines, &totalAmount); err != nil {
			return fmt.Errorf("aggregate active orders: %w", err)
		}
		if count == 0 {
			return fmt.Errorf("当前统计中没有可归档的装机单")
		}

		startDate := minDate.String
		endDate := maxDate.String
		if trimmedName == "" {
			trimmedName = fmt.Sprintf("%s 至 %s 装机统计", startDate, endDate)
		}
		totalAmount = model.RoundMoney(totalAmount)

		res, err := tx.Exec(
			`INSERT INTO archives (name, start_date, end_date, order_count, total_machines, total_amount)
			 VALUES (?, ?, ?, ?, ?, ?)`,
			trimmedName, startDate, endDate, count, totalMachines, totalAmount,
		)
		if err != nil {
			return fmt.Errorf("insert archive batch: %w", err)
		}
		archiveID, err := res.LastInsertId()
		if err != nil {
			return fmt.Errorf("read archive id: %w", err)
		}

		if _, err := tx.Exec(
			`UPDATE assembly_orders SET archive_id = ?, updated_at = CURRENT_TIMESTAMP WHERE archive_id IS NULL`,
			archiveID,
		); err != nil {
			return fmt.Errorf("bind active orders to archive: %w", err)
		}

		if err := tx.QueryRow(
			`SELECT id, name, start_date, end_date, order_count, total_machines, total_amount, archived_at
			 FROM archives WHERE id = ?`,
			archiveID,
		).Scan(
			&archive.ID, &archive.Name, &archive.StartDate, &archive.EndDate,
			&archive.OrderCount, &archive.TotalMachines, &archive.TotalAmount, &archive.ArchivedAt,
		); err != nil {
			return fmt.Errorf("load created archive: %w", err)
		}
		return nil
	})
	return archive, err
}

// ListArchives returns all historical archive batches (newest first) and cumulative totals across all batches.
func (s *ArchiveService) ListArchives() (model.ArchiveListResponse, error) {
	resp := model.ArchiveListResponse{
		Archives: make([]model.ArchiveDTO, 0),
	}
	err := s.store.WithRead(func(conn *sql.DB) error {
		rows, err := conn.Query(
			`SELECT id, name, start_date, end_date, order_count, total_machines, total_amount, archived_at
			 FROM archives
			 ORDER BY archived_at DESC, id DESC`,
		)
		if err != nil {
			return fmt.Errorf("query archives: %w", err)
		}
		defer rows.Close()

		for rows.Next() {
			var a model.ArchiveDTO
			if err := rows.Scan(
				&a.ID, &a.Name, &a.StartDate, &a.EndDate,
				&a.OrderCount, &a.TotalMachines, &a.TotalAmount, &a.ArchivedAt,
			); err != nil {
				return fmt.Errorf("scan archive row: %w", err)
			}
			resp.Archives = append(resp.Archives, a)
			resp.Summary.OrderCount += a.OrderCount
			resp.Summary.TotalMachines += a.TotalMachines
			resp.Summary.TotalAmount = model.RoundMoney(resp.Summary.TotalAmount + a.TotalAmount)
		}
		return rows.Err()
	})
	return resp, err
}

// GetArchiveOrders returns metadata and chronological order details for a single archive batch.
func (s *ArchiveService) GetArchiveOrders(archiveID int64) (model.ArchiveDetailResponse, error) {
	resp := model.ArchiveDetailResponse{
		Orders: make([]model.OrderDTO, 0),
	}
	if archiveID <= 0 {
		return resp, fmt.Errorf("无效的归档批次 ID")
	}

	err := s.store.WithRead(func(conn *sql.DB) error {
		err := conn.QueryRow(
			`SELECT id, name, start_date, end_date, order_count, total_machines, total_amount, archived_at
			 FROM archives WHERE id = ?`,
			archiveID,
		).Scan(
			&resp.Archive.ID, &resp.Archive.Name, &resp.Archive.StartDate, &resp.Archive.EndDate,
			&resp.Archive.OrderCount, &resp.Archive.TotalMachines, &resp.Archive.TotalAmount, &resp.Archive.ArchivedAt,
		)
		if err != nil {
			if err == sql.ErrNoRows {
				return fmt.Errorf("归档批次 #%d 不存在", archiveID)
			}
			return fmt.Errorf("query archive: %w", err)
		}

		orders, err := queryOrders(conn, &archiveID, model.OrderFilter{}, "o.order_date ASC, o.id ASC")
		if err != nil {
			return err
		}
		resp.Orders = orders
		return nil
	})
	return resp, err
}

// UnarchiveBatch returns all orders in archiveID back to active statistics and deletes the archive record.
func (s *ArchiveService) UnarchiveBatch(archiveID int64) error {
	if archiveID <= 0 {
		return fmt.Errorf("无效的归档批次 ID")
	}
	return s.store.WithWrite(func(tx *sql.Tx) error {
		var exists int
		if err := tx.QueryRow(`SELECT COUNT(*) FROM archives WHERE id = ?`, archiveID).Scan(&exists); err != nil {
			return fmt.Errorf("check archive existence: %w", err)
		}
		if exists == 0 {
			return fmt.Errorf("归档批次 #%d 不存在", archiveID)
		}

		if _, err := tx.Exec(
			`UPDATE assembly_orders SET archive_id = NULL, updated_at = CURRENT_TIMESTAMP WHERE archive_id = ?`,
			archiveID,
		); err != nil {
			return fmt.Errorf("restore orders to active: %w", err)
		}
		if _, err := tx.Exec(`DELETE FROM archives WHERE id = ?`, archiveID); err != nil {
			return fmt.Errorf("delete archive batch: %w", err)
		}
		return nil
	})
}
