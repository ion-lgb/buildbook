package service

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"

	"buildbook/internal/db"
	"buildbook/internal/model"
)

// TemplateService manages reusable server hardware configuration templates.
type TemplateService struct {
	store *db.Store
}

// NewTemplateService creates a new TemplateService backed by store.
func NewTemplateService(store *db.Store) *TemplateService {
	return &TemplateService{store: store}
}

// ListTemplates returns all saved configuration templates sorted newest first.
func (s *TemplateService) ListTemplates() ([]model.TemplateDTO, error) {
	templates := make([]model.TemplateDTO, 0)
	err := s.store.WithRead(func(conn *sql.DB) error {
		rows, err := conn.Query(
			`SELECT id, name, items_json, default_unit_amount, created_at
			 FROM build_templates
			 ORDER BY created_at DESC, id DESC`,
		)
		if err != nil {
			return fmt.Errorf("query build_templates: %w", err)
		}
		defer rows.Close()

		for rows.Next() {
			var t model.TemplateDTO
			var rawJSON string
			if err := rows.Scan(&t.ID, &t.Name, &rawJSON, &t.DefaultUnitAmount, &t.CreatedAt); err != nil {
				return fmt.Errorf("scan template row: %w", err)
			}
			t.Items = make([]model.HardwareItemInput, 0)
			if rawJSON != "" {
				if err := json.Unmarshal([]byte(rawJSON), &t.Items); err != nil {
					return fmt.Errorf("parse template items_json: %w", err)
				}
			}
			templates = append(templates, t)
		}
		return rows.Err()
	})
	return templates, err
}

// SaveTemplate creates or updates a configuration template.
func (s *TemplateService) SaveTemplate(req model.SaveTemplateReq) (model.TemplateDTO, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" {
		return model.TemplateDTO{}, fmt.Errorf("请填写模板名称")
	}
	if req.DefaultUnitAmount < 0 {
		return model.TemplateDTO{}, fmt.Errorf("默认单台金额不能为负数")
	}

	cleanedItems := make([]model.HardwareItemInput, 0, len(req.Items))
	for _, raw := range req.Items {
		modelName := strings.TrimSpace(raw.ModelName)
		if modelName == "" {
			continue
		}
		if !model.IsValidCategory(raw.Category) {
			return model.TemplateDTO{}, fmt.Errorf("不支持的硬件分类: %s", raw.Category)
		}
		qty := raw.Quantity
		if qty < 1 {
			qty = 1
		}
		cleanedItems = append(cleanedItems, model.HardwareItemInput{
			Category:  raw.Category,
			ModelName: modelName,
			Quantity:  qty,
		})
	}
	if len(cleanedItems) == 0 {
		return model.TemplateDTO{}, fmt.Errorf("模板至少需要填写一项硬件配置")
	}

	encoded, err := json.Marshal(cleanedItems)
	if err != nil {
		return model.TemplateDTO{}, fmt.Errorf("serialize template items: %w", err)
	}
	unitAmount := model.RoundMoney(req.DefaultUnitAmount)

	var saved model.TemplateDTO
	err = s.store.WithWrite(func(tx *sql.Tx) error {
		var id int64
		if req.ID > 0 {
			res, execErr := tx.Exec(
				`UPDATE build_templates SET name = ?, items_json = ?, default_unit_amount = ? WHERE id = ?`,
				name, string(encoded), unitAmount, req.ID,
			)
			if execErr != nil {
				if isUniqueConstraintErr(execErr) {
					return fmt.Errorf("模板名称 %q 已存在", name)
				}
				return fmt.Errorf("update template: %w", execErr)
			}
			affected, _ := res.RowsAffected()
			if affected == 0 {
				return fmt.Errorf("模板 #%d 不存在", req.ID)
			}
			id = req.ID
		} else {
			res, execErr := tx.Exec(
				`INSERT INTO build_templates (name, items_json, default_unit_amount) VALUES (?, ?, ?)`,
				name, string(encoded), unitAmount,
			)
			if execErr != nil {
				if isUniqueConstraintErr(execErr) {
					return fmt.Errorf("模板名称 %q 已存在", name)
				}
				return fmt.Errorf("insert template: %w", execErr)
			}
			id, execErr = res.LastInsertId()
			if execErr != nil {
				return fmt.Errorf("read template id: %w", execErr)
			}
		}

		var rawJSON string
		if err := tx.QueryRow(
			`SELECT id, name, items_json, default_unit_amount, created_at FROM build_templates WHERE id = ?`,
			id,
		).Scan(&saved.ID, &saved.Name, &rawJSON, &saved.DefaultUnitAmount, &saved.CreatedAt); err != nil {
			return fmt.Errorf("load saved template: %w", err)
		}
		saved.Items = cleanedItems
		return nil
	})
	return saved, err
}

// DeleteTemplate deletes a configuration template by ID.
func (s *TemplateService) DeleteTemplate(id int64) error {
	if id <= 0 {
		return fmt.Errorf("无效的模板 ID")
	}
	return s.store.WithWrite(func(tx *sql.Tx) error {
		res, err := tx.Exec(`DELETE FROM build_templates WHERE id = ?`, id)
		if err != nil {
			return fmt.Errorf("delete template: %w", err)
		}
		affected, _ := res.RowsAffected()
		if affected == 0 {
			return fmt.Errorf("模板 #%d 不存在", id)
		}
		return nil
	})
}

func isUniqueConstraintErr(err error) bool {
	if err == nil {
		return false
	}
	return strings.Contains(strings.ToUpper(err.Error()), "UNIQUE")
}
