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

// GetSuggestedArchiveNameForOrders returns the default archive title for selected active orders (or all active orders when empty).
func (s *ArchiveService) GetSuggestedArchiveNameForOrders(orderIDs []int64) (string, error) {
	uniqueIDs := dedupePositiveIDs(orderIDs)
	if len(uniqueIDs) == 0 {
		return s.GetSuggestedArchiveName()
	}

	var suggested string
	err := s.store.WithRead(func(conn *sql.DB) error {
		inClause, args := buildIDInClause(uniqueIDs)
		var count int
		var minDate, maxDate sql.NullString
		query := fmt.Sprintf(
			`SELECT COUNT(*), MIN(order_date), MAX(order_date)
			 FROM assembly_orders WHERE archive_id IS NULL AND id IN (%s)`,
			inClause,
		)
		if err := conn.QueryRow(query, args...).Scan(&count, &minDate, &maxDate); err != nil {
			return fmt.Errorf("query selected orders date span: %w", err)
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
	return s.archiveOrdersInternal(name, nil)
}

// ArchiveSelectedOrders seals the selected unarchived orders into a new archive batch (or all active orders when orderIDs is empty).
func (s *ArchiveService) ArchiveSelectedOrders(name string, orderIDs []int64) (model.ArchiveDTO, error) {
	uniqueIDs := dedupePositiveIDs(orderIDs)
	if len(uniqueIDs) == 0 {
		return s.ArchiveActiveOrders(name)
	}
	return s.archiveOrdersInternal(name, uniqueIDs)
}

func (s *ArchiveService) archiveOrdersInternal(name string, uniqueIDs []int64) (model.ArchiveDTO, error) {
	var archive model.ArchiveDTO
	trimmedName := strings.TrimSpace(name)

	err := s.store.WithWrite(func(tx *sql.Tx) error {
		whereClause := "archive_id IS NULL"
		var whereArgs []interface{}
		if len(uniqueIDs) > 0 {
			inClause, args := buildIDInClause(uniqueIDs)
			whereClause += fmt.Sprintf(" AND id IN (%s)", inClause)
			whereArgs = args
		}

		var count, totalMachines int
		var totalAmount float64
		var minDate, maxDate sql.NullString

		aggQuery := fmt.Sprintf(
			`SELECT COUNT(*), COALESCE(MIN(order_date), ''), COALESCE(MAX(order_date), ''),
			        COALESCE(SUM(machine_qty), 0), COALESCE(SUM(total_amount), 0)
			 FROM assembly_orders WHERE %s`,
			whereClause,
		)
		if err := tx.QueryRow(aggQuery, whereArgs...).Scan(&count, &minDate, &maxDate, &totalMachines, &totalAmount); err != nil {
			return fmt.Errorf("aggregate orders for archive: %w", err)
		}
		if count == 0 {
			if len(uniqueIDs) > 0 {
				return fmt.Errorf("选中的装机单不存在或已归档")
			}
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

		updateArgs := make([]interface{}, 0, 1+len(whereArgs))
		updateArgs = append(updateArgs, archiveID)
		updateArgs = append(updateArgs, whereArgs...)
		updateQuery := fmt.Sprintf(
			`UPDATE assembly_orders SET archive_id = ?, updated_at = CURRENT_TIMESTAMP WHERE %s`,
			whereClause,
		)
		if _, err := tx.Exec(updateQuery, updateArgs...); err != nil {
			return fmt.Errorf("bind orders to archive: %w", err)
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

// RenameArchive updates the display name of an existing archive batch.
func (s *ArchiveService) RenameArchive(archiveID int64, newName string) (model.ArchiveDTO, error) {
	var updated model.ArchiveDTO
	if archiveID <= 0 {
		return updated, fmt.Errorf("无效的归档批次 ID")
	}
	trimmed := strings.TrimSpace(newName)
	if trimmed == "" {
		return updated, fmt.Errorf("归档名称不能为空")
	}

	err := s.store.WithWrite(func(tx *sql.Tx) error {
		res, err := tx.Exec(`UPDATE archives SET name = ? WHERE id = ?`, trimmed, archiveID)
		if err != nil {
			return fmt.Errorf("rename archive: %w", err)
		}
		affected, _ := res.RowsAffected()
		if affected == 0 {
			return fmt.Errorf("归档批次 #%d 不存在", archiveID)
		}
		return tx.QueryRow(
			`SELECT id, name, start_date, end_date, order_count, total_machines, total_amount, archived_at
			 FROM archives WHERE id = ?`,
			archiveID,
		).Scan(
			&updated.ID, &updated.Name, &updated.StartDate, &updated.EndDate,
			&updated.OrderCount, &updated.TotalMachines, &updated.TotalAmount, &updated.ArchivedAt,
		)
	})
	return updated, err
}

// SearchArchivedOrders searches across all archived orders by date range, salesperson, customer, or keyword.
func (s *ArchiveService) SearchArchivedOrders(filter model.OrderFilter) (model.ArchivedSearchResponse, error) {
	resp := model.ArchivedSearchResponse{
		Orders: make([]model.ArchivedOrderDTO, 0),
	}

	err := s.store.WithRead(func(conn *sql.DB) error {
		conditions := []string{"o.archive_id IS NOT NULL"}
		var args []interface{}

		if start := strings.TrimSpace(filter.StartDate); start != "" {
			conditions = append(conditions, "o.order_date >= ?")
			args = append(args, start)
		}
		if end := strings.TrimSpace(filter.EndDate); end != "" {
			conditions = append(conditions, "o.order_date <= ?")
			args = append(args, end)
		}
		if sp := strings.TrimSpace(filter.Salesperson); sp != "" {
			conditions = append(conditions, "LOWER(o.salesperson) LIKE LOWER(?)")
			args = append(args, "%"+sp+"%")
		}
		if cust := strings.TrimSpace(filter.Customer); cust != "" {
			conditions = append(conditions, "LOWER(o.customer) LIKE LOWER(?)")
			args = append(args, "%"+cust+"%")
		}
		if op := strings.TrimSpace(filter.Operator); op != "" {
			conditions = append(conditions, "LOWER(o.operator) LIKE LOWER(?)")
			args = append(args, "%"+op+"%")
		}
		if sysName := strings.TrimSpace(filter.System); sysName != "" {
			conditions = append(conditions, "LOWER(o.system_name) LIKE LOWER(?)")
			args = append(args, "%"+sysName+"%")
		}
		if kw := strings.TrimSpace(filter.Keyword); kw != "" {
			like := "%" + kw + "%"
			conditions = append(conditions, `(
				LOWER(o.salesperson) LIKE LOWER(?)
				OR LOWER(o.customer) LIKE LOWER(?)
				OR LOWER(o.operator) LIKE LOWER(?)
				OR LOWER(o.system_name) LIKE LOWER(?)
				OR LOWER(a.name) LIKE LOWER(?)
				OR o.order_date LIKE ?
				OR EXISTS (
					SELECT 1 FROM order_hardware_items h
					WHERE h.order_id = o.id AND LOWER(h.model_name) LIKE LOWER(?)
				)
			)`)
			args = append(args, like, like, like, like, like, like, like)
		}

		query := fmt.Sprintf(
			`SELECT o.id, o.archive_id, a.name, o.order_date, o.salesperson, o.customer, o.operator, o.system_name,
			        o.machine_qty, o.unit_amount, o.total_amount, o.created_at, o.updated_at
			 FROM assembly_orders o
			 INNER JOIN archives a ON o.archive_id = a.id
			 WHERE %s
			 ORDER BY o.order_date DESC, o.id DESC`,
			strings.Join(conditions, " AND "),
		)

		rows, err := conn.Query(query, args...)
		if err != nil {
			return fmt.Errorf("search archived orders: %w", err)
		}
		defer rows.Close()

		orderIDs := make([]int64, 0)
		for rows.Next() {
			var o model.ArchivedOrderDTO
			if err := rows.Scan(
				&o.ID, &o.ArchiveID, &o.ArchiveName, &o.OrderDate, &o.Salesperson, &o.Customer, &o.Operator, &o.System,
				&o.MachineQty, &o.UnitAmount, &o.TotalAmount, &o.CreatedAt, &o.UpdatedAt,
			); err != nil {
				return fmt.Errorf("scan archived order: %w", err)
			}
			o.HardwareItems = make([]model.HardwareItemDTO, 0)
			resp.Orders = append(resp.Orders, o)
			orderIDs = append(orderIDs, o.ID)
			resp.Summary.OrderCount++
			resp.Summary.TotalMachines += o.MachineQty
			resp.Summary.TotalAmount = model.RoundMoney(resp.Summary.TotalAmount + o.TotalAmount)
		}
		if err := rows.Err(); err != nil {
			return fmt.Errorf("iterate archived orders: %w", err)
		}

		itemsMap, err := loadHardwareItemsMap(conn, orderIDs)
		if err != nil {
			return err
		}
		for i := range resp.Orders {
			if items, ok := itemsMap[resp.Orders[i].ID]; ok {
				resp.Orders[i].HardwareItems = items
			}
			resp.Orders[i].HardwareSummary = model.BuildHardwareSummary(resp.Orders[i].HardwareItems)
		}
		return nil
	})
	return resp, err
}

// GetMultiArchiveOrders returns the selected archives and all their orders sorted chronologically.
func (s *ArchiveService) GetMultiArchiveOrders(archiveIDs []int64) ([]model.ArchiveDTO, []model.OrderDTO, error) {
	seen := make(map[int64]bool, len(archiveIDs))
	uniqueIDs := make([]int64, 0, len(archiveIDs))
	for _, id := range archiveIDs {
		if id > 0 && !seen[id] {
			seen[id] = true
			uniqueIDs = append(uniqueIDs, id)
		}
	}
	if len(uniqueIDs) == 0 {
		return nil, nil, fmt.Errorf("请至少选择一个归档批次")
	}

	archives := make([]model.ArchiveDTO, 0, len(uniqueIDs))
	orders := make([]model.OrderDTO, 0)

	err := s.store.WithRead(func(conn *sql.DB) error {
		placeholders := make([]string, len(uniqueIDs))
		args := make([]interface{}, len(uniqueIDs))
		for i, id := range uniqueIDs {
			placeholders[i] = "?"
			args[i] = id
		}
		inClause := strings.Join(placeholders, ",")

		archRows, err := conn.Query(
			fmt.Sprintf(
				`SELECT id, name, start_date, end_date, order_count, total_machines, total_amount, archived_at
				 FROM archives WHERE id IN (%s) ORDER BY start_date ASC, id ASC`,
				inClause,
			),
			args...,
		)
		if err != nil {
			return fmt.Errorf("query selected archives: %w", err)
		}
		defer archRows.Close()

		for archRows.Next() {
			var a model.ArchiveDTO
			if err := archRows.Scan(
				&a.ID, &a.Name, &a.StartDate, &a.EndDate,
				&a.OrderCount, &a.TotalMachines, &a.TotalAmount, &a.ArchivedAt,
			); err != nil {
				return fmt.Errorf("scan archive: %w", err)
			}
			archives = append(archives, a)
		}
		if err := archRows.Err(); err != nil {
			return fmt.Errorf("iterate archives: %w", err)
		}
		if len(archives) == 0 {
			return fmt.Errorf("未找到选中的归档批次")
		}

		orderRows, err := conn.Query(
			fmt.Sprintf(
				`SELECT o.id, o.archive_id, o.order_date, o.salesperson, o.customer, o.operator, o.system_name,
				        o.machine_qty, o.unit_amount, o.total_amount, o.created_at, o.updated_at
				 FROM assembly_orders o
				 WHERE o.archive_id IN (%s)
				 ORDER BY o.order_date ASC, o.id ASC`,
				inClause,
			),
			args...,
		)
		if err != nil {
			return fmt.Errorf("query multi-archive orders: %w", err)
		}
		defer orderRows.Close()

		orderIDs := make([]int64, 0)
		for orderRows.Next() {
			var o model.OrderDTO
			var arch sql.NullInt64
			if err := orderRows.Scan(
				&o.ID, &arch, &o.OrderDate, &o.Salesperson, &o.Customer, &o.Operator, &o.System,
				&o.MachineQty, &o.UnitAmount, &o.TotalAmount, &o.CreatedAt, &o.UpdatedAt,
			); err != nil {
				return fmt.Errorf("scan order: %w", err)
			}
			if arch.Valid {
				val := arch.Int64
				o.ArchiveID = &val
			}
			o.HardwareItems = make([]model.HardwareItemDTO, 0)
			orders = append(orders, o)
			orderIDs = append(orderIDs, o.ID)
		}
		if err := orderRows.Err(); err != nil {
			return fmt.Errorf("iterate orders: %w", err)
		}

		itemsMap, err := loadHardwareItemsMap(conn, orderIDs)
		if err != nil {
			return err
		}
		for i := range orders {
			if items, ok := itemsMap[orders[i].ID]; ok {
				orders[i].HardwareItems = items
			}
			orders[i].HardwareSummary = model.BuildHardwareSummary(orders[i].HardwareItems)
		}
		return nil
	})
	return archives, orders, err
}
