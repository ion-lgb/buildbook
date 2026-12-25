package service

import (
	"database/sql"
	"fmt"
	"strings"

	"buildbook/internal/db"
	"buildbook/internal/model"
)

// DictService manages autocomplete dictionary entries, frequency ordering, and typo correction.
type DictService struct {
	store *db.Store
}

// NewDictService creates a new DictService backed by store.
func NewDictService(store *db.Store) *DictService {
	return &DictService{store: store}
}

// ListDictItems returns dictionary entries for dictType (or all entries if empty/"all"), sorted by frequency.
func (s *DictService) ListDictItems(dictType string) ([]model.DictItemDTO, error) {
	items := make([]model.DictItemDTO, 0)
	dt := strings.TrimSpace(dictType)

	err := s.store.WithRead(func(conn *sql.DB) error {
		var rows *sql.Rows
		var err error
		if dt == "" || dt == "all" {
			rows, err = conn.Query(
				`SELECT id, dict_type, value, use_count, last_used_at
				 FROM autocomplete_dict
				 ORDER BY use_count DESC, last_used_at DESC, id DESC`,
			)
		} else {
			rows, err = conn.Query(
				`SELECT id, dict_type, value, use_count, last_used_at
				 FROM autocomplete_dict
				 WHERE dict_type = ?
				 ORDER BY use_count DESC, last_used_at DESC, id DESC`,
				dt,
			)
		}
		if err != nil {
			return fmt.Errorf("query autocomplete_dict: %w", err)
		}
		defer rows.Close()

		for rows.Next() {
			var item model.DictItemDTO
			if err := rows.Scan(&item.ID, &item.DictType, &item.Value, &item.UseCount, &item.LastUsedAt); err != nil {
				return fmt.Errorf("scan dict item: %w", err)
			}
			items = append(items, item)
		}
		return rows.Err()
	})
	return items, err
}

// ListAllDictMap returns all dictionary entries grouped by dict_type for fast frontend caching.
func (s *DictService) ListAllDictMap() (map[string][]model.DictItemDTO, error) {
	items, err := s.ListDictItems("")
	if err != nil {
		return nil, err
	}
	grouped := make(map[string][]model.DictItemDTO)
	for _, item := range items {
		grouped[item.DictType] = append(grouped[item.DictType], item)
	}
	return grouped, nil
}

// UpdateDictItem renames a dictionary entry, merging counts if the corrected value already exists in the same type.
func (s *DictService) UpdateDictItem(id int64, newValue string) error {
	return s.UpdateDictItemWithSync(id, newValue, false)
}

// UpdateDictItemWithSync renames or merges a dictionary entry and optionally updates matching historical orders.
func (s *DictService) UpdateDictItemWithSync(id int64, newValue string, syncOrders bool) error {
	if id <= 0 {
		return fmt.Errorf("无效的词条 ID")
	}
	trimmed := strings.TrimSpace(newValue)
	if trimmed == "" {
		return fmt.Errorf("词条内容不能为空")
	}

	return s.store.WithWrite(func(tx *sql.Tx) error {
		var dictType, oldValue string
		var oldCount int
		var oldLastUsed string
		err := tx.QueryRow(
			`SELECT dict_type, value, use_count, last_used_at FROM autocomplete_dict WHERE id = ?`,
			id,
		).Scan(&dictType, &oldValue, &oldCount, &oldLastUsed)
		if err != nil {
			if err == sql.ErrNoRows {
				return fmt.Errorf("词条 #%d 不存在", id)
			}
			return fmt.Errorf("load dict item: %w", err)
		}
		if oldValue == trimmed {
			return nil
		}

		var existingID int64
		err = tx.QueryRow(
			`SELECT id FROM autocomplete_dict WHERE dict_type = ? AND value = ? AND id != ?`,
			dictType, trimmed, id,
		).Scan(&existingID)

		if err == nil {
			// Target already exists: merge use_count and keep latest timestamp, then remove duplicate row.
			if _, execErr := tx.Exec(
				`UPDATE autocomplete_dict
				 SET use_count = use_count + ?,
				     last_used_at = CASE WHEN last_used_at >= ? THEN last_used_at ELSE ? END
				 WHERE id = ?`,
				oldCount, oldLastUsed, oldLastUsed, existingID,
			); execErr != nil {
				return fmt.Errorf("merge dict item: %w", execErr)
			}
			if _, execErr := tx.Exec(`DELETE FROM autocomplete_dict WHERE id = ?`, id); execErr != nil {
				return fmt.Errorf("delete merged dict item: %w", execErr)
			}
		} else if err != sql.ErrNoRows {
			return fmt.Errorf("check target dict item: %w", err)
		} else {
			if _, execErr := tx.Exec(`UPDATE autocomplete_dict SET value = ? WHERE id = ?`, trimmed, id); execErr != nil {
				return fmt.Errorf("update dict item value: %w", execErr)
			}
		}

		if syncOrders {
			if err := syncOrderValueTx(tx, dictType, oldValue, trimmed); err != nil {
				return err
			}
		}
		return nil
	})
}

func syncOrderValueTx(tx *sql.Tx, dictType, oldValue, newValue string) error {
	switch {
	case dictType == model.DictTypeSalesperson:
		if _, err := tx.Exec(
			`UPDATE assembly_orders SET salesperson = ?, updated_at = CURRENT_TIMESTAMP WHERE salesperson = ?`,
			newValue, oldValue,
		); err != nil {
			return fmt.Errorf("sync salesperson in orders: %w", err)
		}
	case dictType == model.DictTypeCustomer:
		if _, err := tx.Exec(
			`UPDATE assembly_orders SET customer = ?, updated_at = CURRENT_TIMESTAMP WHERE customer = ?`,
			newValue, oldValue,
		); err != nil {
			return fmt.Errorf("sync customer in orders: %w", err)
		}
	case dictType == model.DictTypeOperator:
		if _, err := tx.Exec(
			`UPDATE assembly_orders SET operator = ?, updated_at = CURRENT_TIMESTAMP WHERE operator = ?`,
			newValue, oldValue,
		); err != nil {
			return fmt.Errorf("sync operator in orders: %w", err)
		}
	case dictType == model.DictTypeSystem:
		if _, err := tx.Exec(
			`UPDATE assembly_orders SET system_name = ?, updated_at = CURRENT_TIMESTAMP WHERE system_name = ?`,
			newValue, oldValue,
		); err != nil {
			return fmt.Errorf("sync system in orders: %w", err)
		}
	case strings.HasPrefix(dictType, "hw:"):
		category := strings.TrimPrefix(dictType, "hw:")
		if _, err := tx.Exec(
			`UPDATE order_hardware_items SET model_name = ? WHERE category = ? AND model_name = ?`,
			newValue, category, oldValue,
		); err != nil {
			return fmt.Errorf("sync hardware model in orders: %w", err)
		}
	}
	return nil
}

// DeleteDictItem deletes a dictionary entry by ID.
func (s *DictService) DeleteDictItem(id int64) error {
	if id <= 0 {
		return fmt.Errorf("无效的词条 ID")
	}
	return s.store.WithWrite(func(tx *sql.Tx) error {
		res, err := tx.Exec(`DELETE FROM autocomplete_dict WHERE id = ?`, id)
		if err != nil {
			return fmt.Errorf("delete dict item: %w", err)
		}
		affected, _ := res.RowsAffected()
		if affected == 0 {
			return fmt.Errorf("词条 #%d 不存在", id)
		}
		return nil
	})
}
