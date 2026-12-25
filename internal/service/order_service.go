package service

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"buildbook/internal/db"
	"buildbook/internal/model"
)

// OrderService manages active assembly orders and dictionary auto-seeding.
type OrderService struct {
	store *db.Store
}

// NewOrderService creates a new OrderService backed by store.
func NewOrderService(store *db.Store) *OrderService {
	return &OrderService{store: store}
}

// ListActiveOrders queries unarchived orders matching filter, ordered newest-first for the workbench.
func (s *OrderService) ListActiveOrders(filter model.OrderFilter) (model.OrderListResponse, error) {
	resp := model.OrderListResponse{
		Orders: make([]model.OrderDTO, 0),
	}
	err := s.store.WithRead(func(conn *sql.DB) error {
		orders, err := queryOrders(conn, nil, filter, "o.order_date DESC, o.id DESC")
		if err != nil {
			return err
		}
		resp.Orders = orders
		resp.Summary = summarizeOrders(orders)
		return nil
	})
	return resp, err
}

// ListActiveOrdersForExport queries unarchived orders matching filter in chronological order for Excel export.
func (s *OrderService) ListActiveOrdersForExport(filter model.OrderFilter) ([]model.OrderDTO, error) {
	orders := make([]model.OrderDTO, 0)
	err := s.store.WithRead(func(conn *sql.DB) error {
		var qErr error
		orders, qErr = queryOrders(conn, nil, filter, "o.order_date ASC, o.id ASC")
		return qErr
	})
	return orders, err
}

func dedupePositiveIDs(ids []int64) []int64 {
	seen := make(map[int64]bool, len(ids))
	result := make([]int64, 0, len(ids))
	for _, id := range ids {
		if id > 0 && !seen[id] {
			seen[id] = true
			result = append(result, id)
		}
	}
	return result
}

func buildIDInClause(ids []int64) (string, []interface{}) {
	placeholders := make([]string, len(ids))
	args := make([]interface{}, len(ids))
	for i, id := range ids {
		placeholders[i] = "?"
		args[i] = id
	}
	return strings.Join(placeholders, ","), args
}

// ListActiveOrdersByIDsForExport queries specific unarchived orders in chronological order for partial export/archive.
func (s *OrderService) ListActiveOrdersByIDsForExport(orderIDs []int64) ([]model.OrderDTO, error) {
	uniqueIDs := dedupePositiveIDs(orderIDs)
	if len(uniqueIDs) == 0 {
		return nil, fmt.Errorf("请至少选择一条装机单")
	}

	orders := make([]model.OrderDTO, 0, len(uniqueIDs))
	err := s.store.WithRead(func(conn *sql.DB) error {
		inClause, args := buildIDInClause(uniqueIDs)
		query := fmt.Sprintf(
			`SELECT o.id, o.archive_id, o.order_date, o.salesperson, o.customer, o.operator, o.system_name,
			        o.machine_qty, o.unit_amount, o.total_amount, o.created_at, o.updated_at
			 FROM assembly_orders o
			 WHERE o.archive_id IS NULL AND o.id IN (%s)
			 ORDER BY o.order_date ASC, o.id ASC`,
			inClause,
		)
		rows, err := conn.Query(query, args...)
		if err != nil {
			return fmt.Errorf("query selected active orders: %w", err)
		}
		defer rows.Close()

		foundIDs := make([]int64, 0, len(uniqueIDs))
		for rows.Next() {
			var o model.OrderDTO
			var arch sql.NullInt64
			if err := rows.Scan(
				&o.ID, &arch, &o.OrderDate, &o.Salesperson, &o.Customer, &o.Operator, &o.System,
				&o.MachineQty, &o.UnitAmount, &o.TotalAmount, &o.CreatedAt, &o.UpdatedAt,
			); err != nil {
				return fmt.Errorf("scan selected order: %w", err)
			}
			if arch.Valid {
				val := arch.Int64
				o.ArchiveID = &val
			}
			o.HardwareItems = make([]model.HardwareItemDTO, 0)
			orders = append(orders, o)
			foundIDs = append(foundIDs, o.ID)
		}
		if err := rows.Err(); err != nil {
			return fmt.Errorf("iterate selected orders: %w", err)
		}
		if len(orders) == 0 {
			return fmt.Errorf("选中的装机单不存在或已归档")
		}

		itemsMap, err := loadHardwareItemsMap(conn, foundIDs)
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
	return orders, err
}

// DeleteOrdersBatch deletes multiple active (unarchived) orders by ID and cascades hardware items.
func (s *OrderService) DeleteOrdersBatch(orderIDs []int64) (int, error) {
	uniqueIDs := dedupePositiveIDs(orderIDs)
	if len(uniqueIDs) == 0 {
		return 0, fmt.Errorf("请至少选择一条装机单")
	}

	var deleted int
	err := s.store.WithWrite(func(tx *sql.Tx) error {
		inClause, args := buildIDInClause(uniqueIDs)
		res, execErr := tx.Exec(
			fmt.Sprintf(`DELETE FROM assembly_orders WHERE archive_id IS NULL AND id IN (%s)`, inClause),
			args...,
		)
		if execErr != nil {
			return fmt.Errorf("batch delete assembly orders: %w", execErr)
		}
		affected, _ := res.RowsAffected()
		if affected == 0 {
			return fmt.Errorf("选中的装机单不存在或已归档")
		}
		deleted = int(affected)
		return nil
	})
	return deleted, err
}

// CreateOrder inserts a new assembly order, its hardware items, and seeds autocomplete_dict in one transaction.
func (s *OrderService) CreateOrder(req model.SaveOrderReq) (model.OrderDTO, error) {
	cleaned, items, err := validateAndNormalizeOrder(req)
	if err != nil {
		return model.OrderDTO{}, err
	}

	totalAmount := model.RoundMoney(float64(cleaned.MachineQty) * cleaned.UnitAmount)
	var newID int64

	err = s.store.WithWrite(func(tx *sql.Tx) error {
		res, execErr := tx.Exec(
			`INSERT INTO assembly_orders (order_date, salesperson, customer, operator, system_name, machine_qty, unit_amount, total_amount)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
			cleaned.OrderDate, cleaned.Salesperson, cleaned.Customer, cleaned.Operator, cleaned.System, cleaned.MachineQty, cleaned.UnitAmount, totalAmount,
		)
		if execErr != nil {
			return fmt.Errorf("insert assembly order: %w", execErr)
		}
		newID, execErr = res.LastInsertId()
		if execErr != nil {
			return fmt.Errorf("read inserted order id: %w", execErr)
		}
		if err := insertHardwareItemsTx(tx, newID, items); err != nil {
			return err
		}
		return seedOrderDictTx(tx, cleaned.Salesperson, cleaned.Customer, cleaned.Operator, cleaned.System, items)
	})
	if err != nil {
		return model.OrderDTO{}, err
	}

	return s.getOrderByID(newID)
}

// UpdateOrder updates an existing assembly order, replaces its hardware items, and updates autocomplete_dict.
func (s *OrderService) UpdateOrder(id int64, req model.SaveOrderReq) (model.OrderDTO, error) {
	if id <= 0 {
		return model.OrderDTO{}, fmt.Errorf("无效的装机单 ID")
	}
	cleaned, items, err := validateAndNormalizeOrder(req)
	if err != nil {
		return model.OrderDTO{}, err
	}

	totalAmount := model.RoundMoney(float64(cleaned.MachineQty) * cleaned.UnitAmount)

	err = s.store.WithWrite(func(tx *sql.Tx) error {
		res, execErr := tx.Exec(
			`UPDATE assembly_orders
			 SET order_date = ?, salesperson = ?, customer = ?, operator = ?, system_name = ?, machine_qty = ?, unit_amount = ?, total_amount = ?, updated_at = CURRENT_TIMESTAMP
			 WHERE id = ?`,
			cleaned.OrderDate, cleaned.Salesperson, cleaned.Customer, cleaned.Operator, cleaned.System, cleaned.MachineQty, cleaned.UnitAmount, totalAmount, id,
		)
		if execErr != nil {
			return fmt.Errorf("update assembly order: %w", execErr)
		}
		affected, _ := res.RowsAffected()
		if affected == 0 {
			return fmt.Errorf("装机单 #%d 不存在", id)
		}
		if _, execErr := tx.Exec(`DELETE FROM order_hardware_items WHERE order_id = ?`, id); execErr != nil {
			return fmt.Errorf("clear hardware items: %w", execErr)
		}
		if err := insertHardwareItemsTx(tx, id, items); err != nil {
			return err
		}
		return seedOrderDictTx(tx, cleaned.Salesperson, cleaned.Customer, cleaned.Operator, cleaned.System, items)
	})
	if err != nil {
		return model.OrderDTO{}, err
	}

	return s.getOrderByID(id)
}

// DeleteOrder deletes an assembly order and cascades to its hardware items.
func (s *OrderService) DeleteOrder(id int64) error {
	if id <= 0 {
		return fmt.Errorf("无效的装机单 ID")
	}
	return s.store.WithWrite(func(tx *sql.Tx) error {
		res, err := tx.Exec(`DELETE FROM assembly_orders WHERE id = ?`, id)
		if err != nil {
			return fmt.Errorf("delete assembly order: %w", err)
		}
		affected, _ := res.RowsAffected()
		if affected == 0 {
			return fmt.Errorf("装机单 #%d 不存在", id)
		}
		return nil
	})
}

// DuplicateOrder returns a preset copy of an existing order with today's date without inserting it.
func (s *OrderService) DuplicateOrder(id int64) (model.OrderDTO, error) {
	src, err := s.getOrderByID(id)
	if err != nil {
		return model.OrderDTO{}, err
	}
	src.ID = 0
	src.ArchiveID = nil
	src.OrderDate = time.Now().Format("2006-01-02")
	src.CreatedAt = ""
	src.UpdatedAt = ""
	for i := range src.HardwareItems {
		src.HardwareItems[i].ID = 0
	}
	return src, nil
}

func (s *OrderService) getOrderByID(id int64) (model.OrderDTO, error) {
	var found model.OrderDTO
	err := s.store.WithRead(func(conn *sql.DB) error {
		row := conn.QueryRow(
			`SELECT id, archive_id, order_date, salesperson, customer, operator, system_name, machine_qty, unit_amount, total_amount, created_at, updated_at
			 FROM assembly_orders WHERE id = ?`,
			id,
		)
		var archiveID sql.NullInt64
		if scanErr := row.Scan(
			&found.ID, &archiveID, &found.OrderDate, &found.Salesperson, &found.Customer, &found.Operator, &found.System,
			&found.MachineQty, &found.UnitAmount, &found.TotalAmount, &found.CreatedAt, &found.UpdatedAt,
		); scanErr != nil {
			if scanErr == sql.ErrNoRows {
				return fmt.Errorf("装机单 #%d 不存在", id)
			}
			return fmt.Errorf("scan assembly order: %w", scanErr)
		}
		if archiveID.Valid {
			val := archiveID.Int64
			found.ArchiveID = &val
		}
		itemsMap, err := loadHardwareItemsMap(conn, []int64{found.ID})
		if err != nil {
			return err
		}
		items := itemsMap[found.ID]
		if items == nil {
			items = make([]model.HardwareItemDTO, 0)
		}
		found.HardwareItems = items
		found.HardwareSummary = model.BuildHardwareSummary(items)
		return nil
	})
	return found, err
}

func validateAndNormalizeOrder(req model.SaveOrderReq) (model.SaveOrderReq, []model.HardwareItemInput, error) {
	cleaned := model.SaveOrderReq{
		OrderDate:   strings.TrimSpace(req.OrderDate),
		Salesperson: strings.TrimSpace(req.Salesperson),
		Customer:    strings.TrimSpace(req.Customer),
		Operator:    strings.TrimSpace(req.Operator),
		System:      strings.TrimSpace(req.System),
		MachineQty:  req.MachineQty,
		UnitAmount:  model.RoundMoney(req.UnitAmount),
	}
	if cleaned.OrderDate == "" {
		return cleaned, nil, fmt.Errorf("请填写装机日期")
	}
	if _, err := time.Parse("2006-01-02", cleaned.OrderDate); err != nil {
		return cleaned, nil, fmt.Errorf("装机日期格式应为 YYYY-MM-DD")
	}
	if cleaned.Salesperson == "" {
		return cleaned, nil, fmt.Errorf("请填写业务员")
	}
	if cleaned.Customer == "" {
		return cleaned, nil, fmt.Errorf("请填写客户名称")
	}
	if cleaned.MachineQty < 1 {
		return cleaned, nil, fmt.Errorf("台数必须大于或等于 1")
	}
	if cleaned.UnitAmount < 0 {
		return cleaned, nil, fmt.Errorf("单台金额不能为负数")
	}

	items := make([]model.HardwareItemInput, 0, len(req.HardwareItems))
	for _, raw := range req.HardwareItems {
		name := strings.TrimSpace(raw.ModelName)
		if name == "" {
			continue
		}
		if !model.IsValidCategory(raw.Category) {
			return cleaned, nil, fmt.Errorf("不支持的硬件分类: %s", raw.Category)
		}
		qty := raw.Quantity
		if qty < 1 {
			qty = 1
		}
		items = append(items, model.HardwareItemInput{
			Category:  raw.Category,
			ModelName: name,
			Quantity:  qty,
		})
	}
	cleaned.HardwareItems = items
	return cleaned, items, nil
}

func insertHardwareItemsTx(tx *sql.Tx, orderID int64, items []model.HardwareItemInput) error {
	if len(items) == 0 {
		return nil
	}
	stmt, err := tx.Prepare(
		`INSERT INTO order_hardware_items (order_id, category, model_name, quantity, sort_order)
		 VALUES (?, ?, ?, ?, ?)`,
	)
	if err != nil {
		return fmt.Errorf("prepare hardware item insert: %w", err)
	}
	defer stmt.Close()

	sortCounters := make(map[string]int, len(model.HardwareCategories))
	for _, item := range items {
		orderIdx := sortCounters[item.Category]
		sortCounters[item.Category] = orderIdx + 1
		if _, err := stmt.Exec(orderID, item.Category, item.ModelName, item.Quantity, orderIdx); err != nil {
			return fmt.Errorf("insert hardware item %q: %w", item.ModelName, err)
		}
	}
	return nil
}

func seedOrderDictTx(tx *sql.Tx, salesperson, customer, operator, systemName string, items []model.HardwareItemInput) error {
	if err := upsertDictTx(tx, model.DictTypeSalesperson, salesperson); err != nil {
		return err
	}
	if err := upsertDictTx(tx, model.DictTypeCustomer, customer); err != nil {
		return err
	}
	if err := upsertDictTx(tx, model.DictTypeOperator, operator); err != nil {
		return err
	}
	if err := upsertDictTx(tx, model.DictTypeSystem, systemName); err != nil {
		return err
	}
	seen := make(map[string]bool, len(items))
	for _, item := range items {
		key := item.Category + "\x00" + item.ModelName
		if seen[key] {
			continue
		}
		seen[key] = true
		if err := upsertDictTx(tx, model.HardwareDictType(item.Category), item.ModelName); err != nil {
			return err
		}
	}
	return nil
}

func upsertDictTx(tx *sql.Tx, dictType, value string) error {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}
	_, err := tx.Exec(
		`INSERT INTO autocomplete_dict (dict_type, value, use_count, last_used_at)
		 VALUES (?, ?, 1, CURRENT_TIMESTAMP)
		 ON CONFLICT(dict_type, value) DO UPDATE SET
		   use_count = autocomplete_dict.use_count + 1,
		   last_used_at = CURRENT_TIMESTAMP`,
		dictType, value,
	)
	if err != nil {
		return fmt.Errorf("upsert autocomplete_dict (%s, %s): %w", dictType, value, err)
	}
	return nil
}

func queryOrders(conn *sql.DB, archiveID *int64, filter model.OrderFilter, orderBy string) ([]model.OrderDTO, error) {
	var conditions []string
	var args []interface{}

	if archiveID == nil {
		conditions = append(conditions, "o.archive_id IS NULL")
	} else {
		conditions = append(conditions, "o.archive_id = ?")
		args = append(args, *archiveID)
	}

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
			OR o.order_date LIKE ?
			OR EXISTS (
				SELECT 1 FROM order_hardware_items h
				WHERE h.order_id = o.id AND LOWER(h.model_name) LIKE LOWER(?)
			)
		)`)
		args = append(args, like, like, like, like, like, like)
	}

	query := fmt.Sprintf(
		`SELECT o.id, o.archive_id, o.order_date, o.salesperson, o.customer, o.operator, o.system_name,
		        o.machine_qty, o.unit_amount, o.total_amount, o.created_at, o.updated_at
		 FROM assembly_orders o
		 WHERE %s
		 ORDER BY %s`,
		strings.Join(conditions, " AND "),
		orderBy,
	)

	rows, err := conn.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("query assembly orders: %w", err)
	}
	defer rows.Close()

	orders := make([]model.OrderDTO, 0)
	orderIDs := make([]int64, 0)
	for rows.Next() {
		var o model.OrderDTO
		var arch sql.NullInt64
		if err := rows.Scan(
			&o.ID, &arch, &o.OrderDate, &o.Salesperson, &o.Customer, &o.Operator, &o.System,
			&o.MachineQty, &o.UnitAmount, &o.TotalAmount, &o.CreatedAt, &o.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan order row: %w", err)
		}
		if arch.Valid {
			val := arch.Int64
			o.ArchiveID = &val
		}
		o.HardwareItems = make([]model.HardwareItemDTO, 0)
		orders = append(orders, o)
		orderIDs = append(orderIDs, o.ID)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate order rows: %w", err)
	}

	itemsMap, err := loadHardwareItemsMap(conn, orderIDs)
	if err != nil {
		return nil, err
	}
	for i := range orders {
		if items, ok := itemsMap[orders[i].ID]; ok {
			orders[i].HardwareItems = items
		}
		orders[i].HardwareSummary = model.BuildHardwareSummary(orders[i].HardwareItems)
	}
	return orders, nil
}

func loadHardwareItemsMap(conn *sql.DB, orderIDs []int64) (map[int64][]model.HardwareItemDTO, error) {
	result := make(map[int64][]model.HardwareItemDTO, len(orderIDs))
	if len(orderIDs) == 0 {
		return result, nil
	}

	placeholders := make([]string, len(orderIDs))
	args := make([]interface{}, len(orderIDs))
	for i, id := range orderIDs {
		placeholders[i] = "?"
		args[i] = id
	}

	query := fmt.Sprintf(
		`SELECT id, order_id, category, model_name, quantity, sort_order
		 FROM order_hardware_items
		 WHERE order_id IN (%s)
		 ORDER BY sort_order ASC, id ASC`,
		strings.Join(placeholders, ","),
	)

	rows, err := conn.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("query hardware items: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var orderID int64
		var item model.HardwareItemDTO
		if err := rows.Scan(&item.ID, &orderID, &item.Category, &item.ModelName, &item.Quantity, &item.SortOrder); err != nil {
			return nil, fmt.Errorf("scan hardware item: %w", err)
		}
		result[orderID] = append(result[orderID], item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate hardware items: %w", err)
	}
	return result, nil
}

func summarizeOrders(orders []model.OrderDTO) model.SummaryDTO {
	var summary model.SummaryDTO
	summary.OrderCount = len(orders)
	for _, o := range orders {
		summary.TotalMachines += o.MachineQty
		summary.TotalAmount = model.RoundMoney(summary.TotalAmount + o.TotalAmount)
	}
	return summary
}
