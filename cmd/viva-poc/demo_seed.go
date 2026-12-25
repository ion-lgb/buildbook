package main

import (
	"fmt"

	"buildbook/internal/model"
	"buildbook/internal/service"
)

// seedDemoData populates a temporary SQLite database with realistic server
// assembly records, dictionary history, and 3 historical archive batches so
// evaluators can immediately inspect the 16-column table, pinyin combobox,
// native GPU charts, and archive browser without touching production data.
func seedDemoData(orderSvc *service.OrderService, archiveSvc *service.ArchiveService, templateSvc *service.TemplateService) error {
	// 1. Seed 3 historical archive cycles for StatsView trend chart & ArchivesView.
	historicalBatches := []struct {
		name   string
		orders []model.SaveOrderReq
	}{
		{
			name: "2026-09 装机结算",
			orders: []model.SaveOrderReq{
				{
					OrderDate:   "2026-09-08",
					Salesperson: "张三",
					Customer:    "星云智算",
					Operator:    "小陈",
					System:      "Ubuntu 22.04",
					MachineQty:  4,
					UnitAmount:  80,
					HardwareItems: []model.HardwareItemInput{
						{Category: "CPU", ModelName: "Intel Xeon Gold 6430", Quantity: 2},
						{Category: "主板", ModelName: "Supermicro X13DEI", Quantity: 1},
						{Category: "内存", ModelName: "三星 64G DDR5 4800", Quantity: 8},
						{Category: "硬盘", ModelName: "Intel D7-P5520 3.84T U.2", Quantity: 4},
						{Category: "GPU", ModelName: "NVIDIA RTX 4090 24G", Quantity: 2},
						{Category: "电源", ModelName: "2000W 冗余电源", Quantity: 2},
						{Category: "机箱", ModelName: "4U 8卡 GPU 机箱", Quantity: 1},
					},
				},
				{
					OrderDate:   "2026-09-19",
					Salesperson: "李四",
					Customer:    "华东云数",
					Operator:    "小周",
					System:      "CentOS 7.9",
					MachineQty:  6,
					UnitAmount:  50,
					HardwareItems: []model.HardwareItemInput{
						{Category: "CPU", ModelName: "AMD EPYC 9554", Quantity: 2},
						{Category: "主板", ModelName: "ASRock ROMED8-2T", Quantity: 1},
						{Category: "内存", ModelName: "海力士 32G DDR5", Quantity: 8},
						{Category: "硬盘", ModelName: "三星 PM9A3 1.92T", Quantity: 2},
						{Category: "电源", ModelName: "1200W 冗余电源", Quantity: 2},
						{Category: "机箱", ModelName: "2U 12盘位机箱", Quantity: 1},
					},
				},
			},
		},
		{
			name: "2026-10 装机结算",
			orders: []model.SaveOrderReq{
				{
					OrderDate:   "2026-10-06",
					Salesperson: "张三",
					Customer:    "深蓝实验室",
					Operator:    "小陈",
					System:      "Ubuntu 22.04",
					MachineQty:  5,
					UnitAmount:  100,
					HardwareItems: []model.HardwareItemInput{
						{Category: "CPU", ModelName: "Intel Xeon Platinum 8468", Quantity: 2},
						{Category: "主板", ModelName: "Supermicro X13DEG-OA", Quantity: 1},
						{Category: "内存", ModelName: "三星 64G DDR5 4800", Quantity: 16},
						{Category: "硬盘", ModelName: "三星 PM9A3 3.84T", Quantity: 4},
						{Category: "GPU", ModelName: "NVIDIA L40S 48G", Quantity: 4},
						{Category: "网卡", ModelName: "Mellanox CX-6 100G 双口", Quantity: 1},
						{Category: "电源", ModelName: "2700W 钛金冗余电源", Quantity: 2},
						{Category: "机箱", ModelName: "4U 8卡 GPU 机箱", Quantity: 1},
					},
				},
				{
					OrderDate:   "2026-10-22",
					Salesperson: "王五",
					Customer:    "极光存储",
					Operator:    "小周",
					System:      "Windows Server 2022",
					MachineQty:  8,
					UnitAmount:  50,
					HardwareItems: []model.HardwareItemInput{
						{Category: "CPU", ModelName: "Intel Xeon Silver 4410Y", Quantity: 2},
						{Category: "主板", ModelName: "Supermicro X13DEM", Quantity: 1},
						{Category: "内存", ModelName: "美光 32G DDR5", Quantity: 4},
						{Category: "硬盘", ModelName: "希捷 Exos X20 18T SATA", Quantity: 12},
						{Category: "阵列卡", ModelName: "Broadcom 9560-16i", Quantity: 1},
						{Category: "电源", ModelName: "1200W 冗余电源", Quantity: 2},
						{Category: "机箱", ModelName: "2U 12盘位机箱", Quantity: 1},
					},
				},
			},
		},
		{
			name: "2026-11 装机结算",
			orders: []model.SaveOrderReq{
				{
					OrderDate:   "2026-11-11",
					Salesperson: "李四",
					Customer:    "星云智算",
					Operator:    "小陈",
					System:      "Ubuntu 22.04",
					MachineQty:  6,
					UnitAmount:  100,
					HardwareItems: []model.HardwareItemInput{
						{Category: "CPU", ModelName: "AMD EPYC 9654", Quantity: 2},
						{Category: "主板", ModelName: "Supermicro H13DSH", Quantity: 1},
						{Category: "内存", ModelName: "三星 64G DDR5 4800", Quantity: 12},
						{Category: "硬盘", ModelName: "Intel D7-P5520 7.68T U.2", Quantity: 4},
						{Category: "GPU", ModelName: "NVIDIA H100 PCIe 80G", Quantity: 2},
						{Category: "电源", ModelName: "2700W 钛金冗余电源", Quantity: 2},
						{Category: "机箱", ModelName: "4U 8卡 GPU 机箱", Quantity: 1},
					},
				},
				{
					OrderDate:   "2026-11-26",
					Salesperson: "赵六",
					Customer:    "启明星科技",
					Operator:    "小周",
					System:      "ESXi 8.0",
					MachineQty:  5,
					UnitAmount:  60,
					HardwareItems: []model.HardwareItemInput{
						{Category: "CPU", ModelName: "Intel Xeon Gold 6430", Quantity: 2},
						{Category: "主板", ModelName: "Supermicro X13DEI", Quantity: 1},
						{Category: "内存", ModelName: "海力士 32G DDR5", Quantity: 8},
						{Category: "硬盘", ModelName: "三星 PM9A3 1.92T", Quantity: 2},
						{Category: "网卡", ModelName: "Intel E810-XXVDA2 25G", Quantity: 1},
						{Category: "电源", ModelName: "1200W 冗余电源", Quantity: 2},
						{Category: "机箱", ModelName: "2U 8盘位机箱", Quantity: 1},
					},
				},
			},
		},
	}

	for _, batch := range historicalBatches {
		for _, req := range batch.orders {
			if _, err := orderSvc.CreateOrder(req); err != nil {
				return fmt.Errorf("seed archive order: %w", err)
			}
		}
		if _, err := archiveSvc.ArchiveActiveOrders(batch.name); err != nil {
			return fmt.Errorf("archive demo batch %q: %w", batch.name, err)
		}
	}

	// 2. Seed current active orders.
	activeOrders := []model.SaveOrderReq{
		{
			OrderDate:   "2026-12-01",
			Salesperson: "张三",
			Customer:    "星云智算",
			Operator:    "小陈",
			System:      "Ubuntu 22.04",
			MachineQty:  3,
			UnitAmount:  100,
			HardwareItems: []model.HardwareItemInput{
				{Category: "CPU", ModelName: "Intel Xeon Platinum 8468", Quantity: 2},
				{Category: "主板", ModelName: "Supermicro X13DEG-OA", Quantity: 1},
				{Category: "内存", ModelName: "三星 64G DDR5 4800", Quantity: 16},
				{Category: "硬盘", ModelName: "三星 PM9A3 960G M.2", Quantity: 2},
				{Category: "硬盘", ModelName: "Intel D7-P5520 7.68T U.2", Quantity: 4},
				{Category: "电源", ModelName: "2700W 钛金冗余电源", Quantity: 2},
				{Category: "机箱", ModelName: "4U 8卡 GPU 机箱", Quantity: 1},
				{Category: "GPU", ModelName: "NVIDIA L40S 48G", Quantity: 4},
				{Category: "网卡", ModelName: "Mellanox CX-6 100G 双口", Quantity: 1},
				{Category: "其他", ModelName: "2U 导轨套装", Quantity: 1},
			},
		},
		{
			OrderDate:   "2026-12-02",
			Salesperson: "李四",
			Customer:    "极光存储",
			Operator:    "小周",
			System:      "Windows Server 2022",
			MachineQty:  5,
			UnitAmount:  50,
			HardwareItems: []model.HardwareItemInput{
				{Category: "CPU", ModelName: "AMD EPYC 9554", Quantity: 2},
				{Category: "主板", ModelName: "Supermicro H13DSH", Quantity: 1},
				{Category: "内存", ModelName: "海力士 32G DDR5", Quantity: 8},
				{Category: "硬盘", ModelName: "希捷 Exos X20 18T SATA", Quantity: 12},
				{Category: "硬盘", ModelName: "三星 PM9A3 1.92T", Quantity: 2},
				{Category: "电源", ModelName: "1200W 冗余电源", Quantity: 2},
				{Category: "机箱", ModelName: "2U 12盘位机箱", Quantity: 1},
				{Category: "阵列卡", ModelName: "Broadcom 9560-16i", Quantity: 1},
			},
		},
		{
			OrderDate:   "2026-12-04",
			Salesperson: "王五",
			Customer:    "深蓝实验室",
			Operator:    "小陈",
			System:      "ESXi 8.0",
			MachineQty:  2,
			UnitAmount:  80,
			HardwareItems: []model.HardwareItemInput{
				{Category: "CPU", ModelName: "Intel Xeon Gold 6430", Quantity: 2},
				{Category: "主板", ModelName: "Supermicro X13DEI", Quantity: 1},
				{Category: "内存", ModelName: "三星 64G DDR5 4800", Quantity: 8},
				{Category: "硬盘", ModelName: "Intel D7-P5520 3.84T U.2", Quantity: 4},
				{Category: "电源", ModelName: "2000W 冗余电源", Quantity: 2},
				{Category: "机箱", ModelName: "4U 8卡 GPU 机箱", Quantity: 1},
				{Category: "GPU", ModelName: "NVIDIA RTX 4090 24G", Quantity: 2},
				{Category: "网卡", ModelName: "Intel E810-XXVDA2 25G", Quantity: 1},
			},
		},
		{
			OrderDate:   "2026-12-05",
			Salesperson: "张三",
			Customer:    "华东云数",
			Operator:    "小周",
			System:      "无系统",
			MachineQty:  4,
			UnitAmount:  50,
			HardwareItems: []model.HardwareItemInput{
				{Category: "CPU", ModelName: "Intel Xeon Silver 4410Y", Quantity: 2},
				{Category: "主板", ModelName: "Supermicro X13DEM", Quantity: 1},
				{Category: "内存", ModelName: "美光 32G DDR5", Quantity: 8},
				{Category: "硬盘", ModelName: "三星 PM9A3 1.92T", Quantity: 4},
				{Category: "电源", ModelName: "1200W 冗余电源", Quantity: 2},
				{Category: "机箱", ModelName: "2U 8盘位机箱", Quantity: 1},
				{Category: "阵列卡", ModelName: "Broadcom 9540-8i", Quantity: 1},
			},
		},
		{
			OrderDate:   "2026-12-07",
			Salesperson: "赵六",
			Customer:    "启明星科技",
			Operator:    "小陈",
			System:      "Ubuntu 22.04",
			MachineQty:  2,
			UnitAmount:  100,
			HardwareItems: []model.HardwareItemInput{
				{Category: "CPU", ModelName: "AMD EPYC 9654", Quantity: 2},
				{Category: "主板", ModelName: "Supermicro H13DSH", Quantity: 1},
				{Category: "内存", ModelName: "三星 64G DDR5 4800", Quantity: 12},
				{Category: "硬盘", ModelName: "三星 PM9A3 3.84T", Quantity: 4},
				{Category: "电源", ModelName: "2700W 钛金冗余电源", Quantity: 2},
				{Category: "机箱", ModelName: "4U 8卡 GPU 机箱", Quantity: 1},
				{Category: "GPU", ModelName: "NVIDIA H100 PCIe 80G", Quantity: 2},
				{Category: "网卡", ModelName: "Mellanox CX-6 100G 双口", Quantity: 1},
			},
		},
	}

	for _, req := range activeOrders {
		if _, err := orderSvc.CreateOrder(req); err != nil {
			return fmt.Errorf("seed active order: %w", err)
		}
	}

	// 3. Seed 2 standard configuration templates.
	if templateSvc != nil {
		templates := []model.SaveTemplateReq{
			{
				Name:              "双路 8468 4卡 L40S AI 推理 4U",
				DefaultUnitAmount: 100,
				Items: []model.HardwareItemInput{
					{Category: "CPU", ModelName: "Intel Xeon Platinum 8468", Quantity: 2},
					{Category: "主板", ModelName: "Supermicro X13DEG-OA", Quantity: 1},
					{Category: "内存", ModelName: "三星 64G DDR5 4800", Quantity: 16},
					{Category: "硬盘", ModelName: "三星 PM9A3 960G M.2", Quantity: 2},
					{Category: "硬盘", ModelName: "Intel D7-P5520 7.68T U.2", Quantity: 4},
					{Category: "电源", ModelName: "2700W 钛金冗余电源", Quantity: 2},
					{Category: "机箱", ModelName: "4U 8卡 GPU 机箱", Quantity: 1},
					{Category: "GPU", ModelName: "NVIDIA L40S 48G", Quantity: 4},
					{Category: "网卡", ModelName: "Mellanox CX-6 100G 双口", Quantity: 1},
				},
			},
			{
				Name:              "双路 EPYC 9554 2U 12盘位存储型",
				DefaultUnitAmount: 50,
				Items: []model.HardwareItemInput{
					{Category: "CPU", ModelName: "AMD EPYC 9554", Quantity: 2},
					{Category: "主板", ModelName: "Supermicro H13DSH", Quantity: 1},
					{Category: "内存", ModelName: "海力士 32G DDR5", Quantity: 8},
					{Category: "硬盘", ModelName: "三星 PM9A3 1.92T", Quantity: 2},
					{Category: "硬盘", ModelName: "希捷 Exos X20 18T SATA", Quantity: 12},
					{Category: "电源", ModelName: "1200W 冗余电源", Quantity: 2},
					{Category: "机箱", ModelName: "2U 12盘位机箱", Quantity: 1},
					{Category: "阵列卡", ModelName: "Broadcom 9560-16i", Quantity: 1},
				},
			},
		}
		for _, tpl := range templates {
			if _, err := templateSvc.SaveTemplate(tpl); err != nil {
				return fmt.Errorf("seed demo template %q: %w", tpl.Name, err)
			}
		}
	}
	return nil
}
