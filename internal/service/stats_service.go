package service

import (
	"database/sql"
	"fmt"
	"sort"
	"strings"

	"buildbook/internal/db"
	"buildbook/internal/model"
)

// StatsService computes grouped reconciliation statistics and historical batch trends.
type StatsService struct {
	store *db.Store
}

// NewStatsService creates a new StatsService backed by store.
func NewStatsService(store *db.Store) *StatsService {
	return &StatsService{store: store}
}

// GetAnalytics returns salesperson/customer breakdowns and archive trends for scope ("active", "archived", or "all").
func (s *StatsService) GetAnalytics(scope string) (model.AnalyticsResponse, error) {
	normalizedScope := strings.ToLower(strings.TrimSpace(scope))
	if normalizedScope != "active" && normalizedScope != "archived" && normalizedScope != "all" {
		normalizedScope = "all"
	}

	resp := model.AnalyticsResponse{
		Scope:         normalizedScope,
		BySalesperson: make([]model.GroupStatDTO, 0),
		ByCustomer:    make([]model.GroupStatDTO, 0),
		ByOperator:    make([]model.GroupStatDTO, 0),
		Trends:        make([]model.ArchiveTrendDTO, 0),
	}

	err := s.store.WithRead(func(conn *sql.DB) error {
		whereClause := "1=1"
		if normalizedScope == "active" {
			whereClause = "o.archive_id IS NULL"
		} else if normalizedScope == "archived" {
			whereClause = "o.archive_id IS NOT NULL"
		}

		rows, err := conn.Query(fmt.Sprintf(
			`SELECT o.id, o.salesperson, o.customer, o.operator, o.machine_qty, o.total_amount,
			        EXISTS (
			            SELECT 1 FROM order_hardware_items h
			            WHERE h.order_id = o.id AND h.category = 'GPU' AND TRIM(h.model_name) != ''
			        ) AS has_gpu
			 FROM assembly_orders o
			 WHERE %s`,
			whereClause,
		))
		if err != nil {
			return fmt.Errorf("query analytics orders: %w", err)
		}
		defer rows.Close()

		salesBuckets := make(map[string]*model.GroupStatDTO)
		custBuckets := make(map[string]*model.GroupStatDTO)
		opBuckets := make(map[string]*model.GroupStatDTO)

		for rows.Next() {
			var id int64
			var salesperson, customer, operator string
			var qty int
			var amount float64
			var hasGPU bool
			if err := rows.Scan(&id, &salesperson, &customer, &operator, &qty, &amount, &hasGPU); err != nil {
				return fmt.Errorf("scan analytics row: %w", err)
			}

			resp.Summary.OrderCount++
			resp.Summary.TotalMachines += qty
			resp.Summary.TotalAmount = model.RoundMoney(resp.Summary.TotalAmount + amount)
			gpuQty := 0
			if hasGPU {
				gpuQty = qty
				resp.GpuMachines += qty
			}

			accumulateGroupStat(salesBuckets, salesperson, qty, gpuQty, amount)
			accumulateGroupStat(custBuckets, customer, qty, gpuQty, amount)
			accumulateGroupStat(opBuckets, operator, qty, gpuQty, amount)
		}
		if err := rows.Err(); err != nil {
			return fmt.Errorf("iterate analytics orders: %w", err)
		}

		resp.BySalesperson = sortGroupStats(salesBuckets)
		resp.ByCustomer = sortGroupStats(custBuckets)
		resp.ByOperator = sortGroupStats(opBuckets)

		trendRows, err := conn.Query(
			`SELECT a.id, a.name, a.start_date, a.end_date, a.order_count, a.total_machines, a.total_amount,
			        COALESCE((
			            SELECT SUM(o.machine_qty)
			            FROM assembly_orders o
			            WHERE o.archive_id = a.id
			              AND EXISTS (
			                  SELECT 1 FROM order_hardware_items h
			                  WHERE h.order_id = o.id AND h.category = 'GPU' AND TRIM(h.model_name) != ''
			              )
			        ), 0) AS gpu_machines
			 FROM archives a
			 ORDER BY a.start_date ASC, a.id ASC`,
		)
		if err != nil {
			return fmt.Errorf("query archive trends: %w", err)
		}
		defer trendRows.Close()

		for trendRows.Next() {
			var t model.ArchiveTrendDTO
			if err := trendRows.Scan(
				&t.ArchiveID, &t.Name, &t.StartDate, &t.EndDate,
				&t.OrderCount, &t.TotalMachines, &t.TotalAmount, &t.GpuMachines,
			); err != nil {
				return fmt.Errorf("scan trend row: %w", err)
			}
			resp.Trends = append(resp.Trends, t)
		}
		return trendRows.Err()
	})
	return resp, err
}

func accumulateGroupStat(buckets map[string]*model.GroupStatDTO, key string, qty, gpuQty int, amount float64) {
	name := strings.TrimSpace(key)
	if name == "" {
		name = "(未填写)"
	}
	b, ok := buckets[name]
	if !ok {
		b = &model.GroupStatDTO{Name: name}
		buckets[name] = b
	}
	b.OrderCount++
	b.TotalMachines += qty
	b.GpuMachines += gpuQty
	b.TotalAmount = model.RoundMoney(b.TotalAmount + amount)
}

func sortGroupStats(buckets map[string]*model.GroupStatDTO) []model.GroupStatDTO {
	out := make([]model.GroupStatDTO, 0, len(buckets))
	for _, item := range buckets {
		out = append(out, *item)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].TotalAmount != out[j].TotalAmount {
			return out[i].TotalAmount > out[j].TotalAmount
		}
		if out[i].TotalMachines != out[j].TotalMachines {
			return out[i].TotalMachines > out[j].TotalMachines
		}
		return out[i].Name < out[j].Name
	})
	return out
}
