# BuildBook（装机簿）开发计划与技术设计文档

> 面向服务器装配师的轻量级跨平台桌面工具（macOS / Windows / Linux）  
> 核心技术栈：**Wails v2 + Go + SQLite（纯 Go）+ Vue 3 + TypeScript + Tailwind CSS + Excelize**

---

## 1. 项目概述与核心目标

**BuildBook（装机簿）** 用于解决服务器装配日常工作中“配置项繁多且型号冗长、同类单据重复率高、周期跨度不固定、结算需要对账并导出格式化 Excel”的痛点。

### 核心设计指标

| 维度 | 目标指标 | 说明 |
| :--- | :--- | :--- |
| **覆盖平台** | macOS / Windows / Linux | 一套代码，借助 GitHub Actions 自动编译三端安装包 |
| **安装体积** | ~10–15 MB | 基于 Wails v2 调用系统原生 WebView，不内置 Chromium |
| **运行内存** | ~30–60 MB | 远低于 Electron（300–500MB），长期驻留桌面无负担 |
| **录入效率** | 类 Excel 模糊 + 拼音联想 | 业务、客户、硬件均自动沉淀词库并按使用频率优先排序 |
| **维护门槛** | 极简架构、免 CGO 依赖 | 纯 Go SQLite 驱动，跨平台编译零依赖坑；本地单文件存储 |

---

## 2. 核心业务规格（已确认）

### 2.1 极简字段与严格列顺序

软件工作台表格与导出 Excel 的字段顺序**完全一致**，去掉工单号、SN、备注等冗余字段，严格保持以下 **16 列**：

> **日期｜业务｜客户｜CPU｜主板｜内存｜硬盘｜电源｜机箱｜GPU｜网卡｜阵列卡｜其他｜台数｜单台金额｜金额**

- 前置字段顺序固定：第 1 项为**业务**，第 2 项为**客户**，随后依次为 10 个核心硬件类目（`CPU`、`主板`、`内存`、`硬盘`、`电源`、`机箱`、`GPU`、`网卡`、`阵列卡`、`其他`）。
- 末尾 3 列为数量与金额：`台数`、`单台金额`、`金额`。

### 2.2 金额计算规则

- 录入时直接手动输入 **单台提成金额**（例如 `30`）与 **台数**（例如 `10`）。
- 系统实时计算本单总金额：`金额 = 单台金额 × 台数`（例如 `30 × 10 = 300`）。
- 台账列表与导出的 Excel 中，**每一行单项均直接显示该单金额**，末行统一汇总总台数与总金额。

### 2.3 多型号硬件录入机制（重点解决硬盘多型号，全类目通用）

服务器装配常遇到同一台机器配置多种不同型号配件的情况（例如硬盘包含：`1 个 1T M.2` + `2 个 NVMe U.2` + `4 个大容量 HDD`）。为同时兼顾**录入清晰度**与**词库纯净度**，采用如下结构化方案：

1. **动态多行录入**：
   - 每个硬件类目默认显示 1 行（包含「型号联想输入框」+「数量输入框」+ 右侧 `+` 按钮）。
   - 点击 `+` 可为该类目随时添加多行，每一行独立联想、独立填写数量。例如硬盘可录为：
     ```text
     硬盘： [ 三星 PM9A3 1T M.2      ▼ ]  × [ 1 ]  [ + ]
            [ 英特尔 P5520 NVMe U.2  ▼ ]  × [ 2 ]  [ - ]
            [ 希捷 16T 企业级 HDD    ▼ ]  × [ 4 ]  [ - ]
     ```
2. **独立词库沉淀（不污染词库）**：
   - 保存装机单时，每一行的独立型号各自写入 `autocomplete_dict`（例如 `hw:硬盘` 分别沉淀 `三星 PM9A3 1T M.2`、`英特尔 P5520 NVMe U.2`、`希捷 16T 企业级 HDD`），不会把整串拼接文字混进词库。
   - 下次装配其他服务器只需其中某一款硬盘时，输入 `u.2` 或 `16t` 即可立刻精准联想。
3. **自动斜杠拼接展示（延续 Excel 习惯）**：
   - 在台账列表与导出 Excel 时，同一类目的多行配件按录入顺序自动用 ` / ` 拼接；数量为 `1` 时省略 `×1`，大于 `1` 时标注 `×数量`：
   - 拼接效果示例：`三星 PM9A3 1T M.2 / 英特尔 P5520 NVMe U.2 ×2 / 希捷 16T 企业级 HDD ×4`

### 2.4 手动周期归档与历史存档（不按月自动切割）

工作流不按自然月硬性切割，而是完全由用户按实际结算周期（如 12 月 1 日至 12 月 25 日，或跨月周期）手动归档：

- **当前统计（活跃工作台）**：
  - 展示所有未归档的装机记录（`archive_id IS NULL`），顶部实时汇总当前活跃周期的 **总单数、总台数、总金额**。
  - 支持新增装机单、编辑、删除、按关键词/业务/客户/日期筛选，以及 **一键复制为新单**（大部分硬件一致时，点一下复制并改 1–2 项即可落单）。
- **归档并导出 Excel**：
  - 结算日（如 25 号录完最后一单后）点击 **「归档并导出 Excel」**。
  - 弹窗确认归档名称（默认自动生成：`{起始日期} 至 {结束日期} 装机统计`，支持手动修改）。
  - 执行导出 `.xlsx` 文件，并将本批记录整体绑定至新生成的归档批次封存；**当前统计随即清空**，用于开始下一轮新的统计记录。
- **仅导出 Excel（不归档）**：
  - 支持在结算周期中途随时导出当前记录用于核对，不影响当前统计中的数据状态。
- **历史归档**：
  - 永久保存每一次归档批次（展示归档名称、起止日期、单数、总台数、总金额），顶部汇总**全部历史累计总台数与总金额**。
  - 点击任意归档批次可查看完整装机明细、**随时重新导出 Excel**，或执行 **「撤销归档」** 将该批次记录退回「当前统计」继续补录。

### 2.5 辅助效率功能

- **配置模板管理**：将高频标准机型保存为模板，新建装机单时一键导入全套硬件配置与默认单台金额。
- **词库纠错管理**：支持按分类浏览、搜索、修改或删除历史词库中的错别字词条，防止错误词条反复被联想出来。
- **数据备份与恢复**：本地 SQLite 单文件存储，软件内提供一键打开数据目录、手动备份 `.db` 文件及从备份文件恢复功能。

---

## 3. 系统架构与技术栈

```mermaid
flowchart TB
    subgraph UI["前端界面层（Vue 3 + TypeScript + Tailwind CSS）"]
        A["装机录入抽屉/表单<br/>SmartCombobox 模糊 + 拼音联想"]
        B["当前统计工作台<br/>筛选 / 复制为新单 / 归档导出"]
        C["历史归档看板<br/>历史总计 / 明细回看 / 撤销归档"]
        D["配置模板 & 词库纠错 & 备份"]
    end

    subgraph Bridge["Wails v2 IPC 绑定层"]
        W["原生窗口 + 自动生成 TypeScript Bindings"]
    end

    subgraph Backend["Go 核心服务层"]
        S1["OrderService<br/>装机单 CRUD / 复制 / 筛选"]
        S2["ArchiveService<br/>手动归档 / 历史汇总 / 撤销归档"]
        S3["DictService<br/>自动沉淀 / 频次排序 / 纠错"]
        S4["TemplateService<br/>配置模板增删查"]
        S5["ExportService<br/>excelize/v2 多工作表导出"]
        S6["BackupService<br/>SQLite 备份与恢复"]
    end

    subgraph Storage["本地持久化"]
        DB[("SQLite 单文件<br/>buildbook.db")]
        XLSX["导出报表 .xlsx"]
    end

    UI <--> Bridge <--> Backend
    S1 & S2 & S3 & S4 & S6 <--> DB
    S5 --> XLSX
```

### 关键技术选型说明

| 层级 | 选型 | 选型理由 |
| :--- | :--- | :--- |
| **桌面框架** | Wails v2 | 复用 macOS WebKit、Windows WebView2、Linux WebKitGTK，打包轻量、启动快 |
| **后端语言** | Go 1.22+ | 静态编译、并发简洁、与 Wails 深度集成 |
| **数据库驱动** | `modernc.org/sqlite` | **纯 Go 实现，零 CGO 依赖**，无需配置 gcc/mingw 即可稳定打包三端二进制 |
| **Excel 引擎** | `github.com/xuri/excelize/v2` | Go 生态成熟度最高，原生支持单元格合并、公式、边框、样式及数字格式化 |
| **前端框架** | Vue 3 + TypeScript + Vite | 组件化开发高效，配合 Tailwind CSS 快速构建高信息密度的桌面表格与表单 |
| **中文拼音联想** | `pinyin-pro` | 轻量化前端拼音转换，支持输入拼音首字母（如 `cw` 匹配 `超微`，`sx` 匹配 `三星`） |
| **自动化构建** | GitHub Actions | 推送版本 Tag 后自动构建 macOS / Windows / Linux 交付产物 |

---

## 4. 数据库设计（完整 SQLite DDL）

数据库文件 `buildbook.db` 默认存储在系统用户应用数据目录：
- **macOS**：`~/Library/Application Support/BuildBook/buildbook.db`
- **Windows**：`%APPDATA%\BuildBook\buildbook.db`
- **Linux**：`~/.local/share/BuildBook/buildbook.db`

启用外键约束：`PRAGMA foreign_keys = ON;` 与 WAL 模式：`PRAGMA journal_mode = WAL;`。

```sql
-- 1. 归档批次表
CREATE TABLE IF NOT EXISTS archives (
    id             INTEGER PRIMARY KEY AUTOINCREMENT,
    name           TEXT NOT NULL,                -- 归档名称，如 "2026-12-01 至 2026-12-25 装机统计"
    start_date     TEXT NOT NULL,                -- 批次最早装机日期 YYYY-MM-DD
    end_date       TEXT NOT NULL,                -- 批次最晚装机日期 YYYY-MM-DD
    order_count    INTEGER NOT NULL DEFAULT 0,   -- 本批次包含单数
    total_machines INTEGER NOT NULL DEFAULT 0,   -- 本批次总台数
    total_amount   REAL NOT NULL DEFAULT 0,      -- 本批次总金额
    archived_at    DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- 2. 装机记录主表（archive_id 为 NULL 表示仍在"当前统计"中）
CREATE TABLE IF NOT EXISTS assembly_orders (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    archive_id   INTEGER REFERENCES archives(id) ON DELETE SET NULL,
    order_date   TEXT NOT NULL,                  -- 装机日期 YYYY-MM-DD
    salesperson  TEXT NOT NULL,                  -- 业务
    customer     TEXT NOT NULL,                  -- 客户
    machine_qty  INTEGER NOT NULL DEFAULT 1,     -- 台数
    unit_amount  REAL NOT NULL DEFAULT 0,        -- 单台金额
    total_amount REAL NOT NULL DEFAULT 0,        -- 本单总金额（machine_qty * unit_amount）
    created_at   DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at   DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- 3. 装机硬件明细子表（支持同类多行，如多种硬盘组合）
CREATE TABLE IF NOT EXISTS order_hardware_items (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    order_id   INTEGER NOT NULL REFERENCES assembly_orders(id) ON DELETE CASCADE,
    category   TEXT NOT NULL,                    -- CPU | 主板 | 内存 | 硬盘 | 电源 | 机箱 | GPU | 网卡 | 阵列卡 | 其他
    model_name TEXT NOT NULL,                    -- 配件型号名称
    quantity   INTEGER NOT NULL DEFAULT 1,       -- 单台/本行配置数量
    sort_order INTEGER NOT NULL DEFAULT 0        -- 类目内排序序号
);

-- 4. 智能联想词库表（保存装机单时自动写入或累加使用次数）
CREATE TABLE IF NOT EXISTS autocomplete_dict (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    dict_type    TEXT NOT NULL,                  -- salesperson | customer | hw:CPU | hw:主板 | hw:硬盘 ...
    value        TEXT NOT NULL,                  -- 历史输入词条
    use_count    INTEGER NOT NULL DEFAULT 1,     -- 使用次数（用于高频优先排序）
    last_used_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(dict_type, value)
);

-- 5. 常用配置模板表
CREATE TABLE IF NOT EXISTS build_templates (
    id                  INTEGER PRIMARY KEY AUTOINCREMENT,
    name                TEXT NOT NULL UNIQUE,    -- 模板名称
    items_json          TEXT NOT NULL,           -- JSON 数组: [{"category":"CPU","model_name":"...","quantity":2}]
    default_unit_amount REAL NOT NULL DEFAULT 0, -- 默认单台金额
    created_at          DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- 查询与联表索引
CREATE INDEX IF NOT EXISTS idx_orders_archive_id ON assembly_orders(archive_id);
CREATE INDEX IF NOT EXISTS idx_orders_date       ON assembly_orders(order_date);
CREATE INDEX IF NOT EXISTS idx_hw_order_id       ON order_hardware_items(order_id);
CREATE INDEX IF NOT EXISTS idx_dict_type_count   ON autocomplete_dict(dict_type, use_count DESC, last_used_at DESC);
```

---

## 5. 前后端接口契约（Go Wails Bindings）

后端方法统一通过 `App` 结构体绑定暴露给前端 TypeScript 调用：

### 5.1 `OrderService`（装机单管理）
- `ListActiveOrders(filter OrderFilter) ([]OrderDTO, SummaryDTO, error)`：查询当前未归档记录及当前累计总单数、总台数、总金额；支持按日期区间、业务、客户、硬件关键词过滤。
- `CreateOrder(req SaveOrderReq) (OrderDTO, error)`：事务写入装机单主表与硬件明细表，并自动沉淀/累加 `autocomplete_dict`。
- `UpdateOrder(id int64, req SaveOrderReq) (OrderDTO, error)`：事务更新装机单与硬件明细，并更新新词条频次。
- `DeleteOrder(id int64) error`：删除装机单（级联删除 `order_hardware_items`）。
- `DuplicateOrder(id int64) (OrderDTO, error)`：读取原单完整配置生成预设副本（日期默认刷新为当天），供前端打开抽屉微调后保存。

### 5.2 `ArchiveService`（手动归档与历史存档）
- `ArchiveActiveOrders(name string) (ArchiveDTO, error)`：在事务中校验存在未归档记录，计算 `start_date`、`end_date`、`order_count`、`total_machines`、`total_amount`，插入 `archives` 并将所有 `archive_id IS NULL` 的记录更新为该 `archive_id`。
- `ListArchives() ([]ArchiveDTO, SummaryDTO, error)`：获取全部历史归档批次列表（按 `archived_at DESC`）以及全部历史累计总单数、总台数、总金额。
- `GetArchiveOrders(archiveID int64) (ArchiveDTO, []OrderDTO, error)`：查询指定归档批次内的所有装机单明细。
- `UnarchiveBatch(archiveID int64) error`：撤销归档（事务内将该批次记录 `archive_id` 置回 `NULL` 并删除该归档批次），防误操作。

### 5.3 `DictService`（智能联想与词库纠错）
- `ListDictItems(dictType string) ([]DictItemDTO, error)`：按 `use_count DESC, last_used_at DESC` 返回指定分类全部历史词条（前端缓存用于 0ms 响应模糊匹配和拼音首字母过滤）。
- `UpdateDictItem(id int64, newValue string) error`：修改错别字词条（若目标词条已存在则合并计数）。
- `DeleteDictItem(id int64) error`：删除无效或误录词条。

### 5.4 `TemplateService`（配置模板）
- `ListTemplates() ([]TemplateDTO, error)`
- `SaveTemplate(req SaveTemplateReq) (TemplateDTO, error)`
- `DeleteTemplate(id int64) error`

### 5.5 `ExportService` & `BackupService`（Excel 导出与数据库备份）
- `ExportActiveToExcel(filter OrderFilter) (string, error)`：弹出系统原生保存对话框选择 `.xlsx` 路径并导出当前未归档数据（不归档）。
- `ExportArchiveToExcel(archiveID int64) (string, error)`：导出指定历史归档批次为 `.xlsx`。
- `ArchiveAndExportExcel(name string) (ArchiveDTO, string, error)`：先弹出保存对话框确认导出路径（用户取消则中止，不执行归档），生成 `.xlsx` 成功后再执行数据库归档事务。
- `GetDataDir() (string, error)` / `OpenDataDir() error`：查看或打开本地数据库目录。
- `BackupDatabase() (string, error)` / `RestoreDatabase() error`：安全备份当前 SQLite 数据库（使用 `VACUUM INTO` 确保一致性）或从备份文件恢复。

---

## 6. Excel 导出规范（`excelize/v2`）

导出的 `.xlsx` 文件包含 **2 个工作表**：

### Sheet 1：`装机统计`（主表）

1. **第 1 行（大表头）**：合并 `A1:P1`，内容为 `装机统计` 或 `装机统计（2026-12-01 至 2026-12-25）`，加粗居中、14pt、浅蓝底色。
2. **第 2 行（列头，16 列与软件界面完全一致）**：
   `日期` | `业务` | `客户` | `CPU` | `主板` | `内存` | `硬盘` | `电源` | `机箱` | `GPU` | `网卡` | `阵列卡` | `其他` | `台数` | `单台金额` | `金额`
3. **第 3 ~ N 行（装机明细）**：
   - 同类多个硬件使用 ` / ` 拼接（例如 `三星 1T M.2 / 英特尔 NVMe U.2 ×2 / 希捷 16T HDD ×4`）。
   - 空硬件类目留空或显示 `-`。
   - `金额` 列（`P` 列）写入真实 Excel 公式 `=N{row}*O{row}`，数字格式设为 `#,##0.##`。
4. **末行（`合计` 行）**：
   - `A{last}` 写入 `合计`（加粗、灰底高亮）。
   - `N{last}`（总台数）写入公式 `=SUM(N3:N{N})`。
   - `P{last}`（总金额）写入公式 `=SUM(P3:P{N})`。
5. **排版细节**：冻结前 2 行（`A3`）、全表细边框、硬件列开启 `WrapText: true` 自动换行并根据内容估算行高与列宽。

#### 导出样式预览

| 装机统计（2026-12-01 至 2026-12-25） | | | | | | | | | | | | | | | |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- | :--- | :---: | :---: | :---: |
| **日期** | **业务** | **客户** | **CPU** | **主板** | **内存** | **硬盘** | **电源** | **机箱** | **GPU** | **网卡** | **阵列卡** | **其他** | **台数** | **单台金额** | **金额** |
| 2026-12-01 | 张三 | 某科技 | 8480+ ×2 | 超微 X13DEI | 三星 64G ×8 | 三星 1T M.2 / 英特尔 U.2 ×2 / 希捷 16T HDD ×4 | 2000W ×2 | 4U 24盘 | 4090 ×2 | X710-DA2 | 9560-16i | 导轨 | 3 | 30 | 90 |
| 2026-12-02 | 李四 | 某数据 | 9654 ×2 | 泰安 S8050 | 海力士 32G ×16 | 致态 2T M.2 ×2 | 1600W ×2 | 2U 12盘 | | CX6 100G | | | 1 | 50 | 50 |
| **合计** | | | | | | | | | | | | | **4** | | **140** |

### Sheet 2：`业务与客户汇总`（辅助对账表）

- 左侧区域：**按业务员汇总**（业务员 | 单数 | 总台数 | 总金额，底部带 `=SUM()` 合计）。
- 右侧区域：**按客户汇总**（客户 | 单数 | 总台数 | 总金额，底部带 `=SUM()` 合计）。

---

## 7. 拟定目录结构与分阶段开发里程碑

### 7.1 目录结构

```text
buildbook/
├── .gitignore
├── README.md
├── main.go                           # Wails 应用入口、窗口尺寸与标题配置
├── app.go                            # 暴露给前端的 Wails 方法绑定
├── wails.json                        # Wails 应用元信息与构建脚本配置
├── go.mod
├── docs/
│   └── DEVELOPMENT_PLAN.md           # 本文档
├── internal/
│   ├── db/
│   │   ├── sqlite.go                 # 数据库连接、建表迁移、VACUUM 备份与恢复
│   │   └── sqlite_test.go            # 数据库迁移与事务测试
│   ├── model/
│   │   └── types.go                  # 10 类固定硬件常量、DTO 与请求结构体
│   └── service/
│       ├── order_service.go          # 装机单 CRUD、筛选、复制、词库沉淀
│       ├── archive_service.go        # 手动归档、历史批次查询、撤销归档
│       ├── dict_service.go           # 词库查询、合并纠错、删除
│       ├── template_service.go       # 常用配置模板管理
│       ├── export_service.go         # excelize 多工作表格式化导出
│       └── service_test.go           # 业务全流程及 .xlsx 回读单元测试
├── frontend/
│   ├── index.html
│   ├── package.json
│   ├── tailwind.config.js
│   └── src/
│       ├── components/
│       │   ├── SmartCombobox.vue     # 核心：子串模糊匹配 + 拼音首字母 + 高频排序 + 键盘流
│       │   ├── HardwareGroupInput.vue# 支持同分类多行增减 + 数量输入框
│       │   ├── OrderDrawer.vue       # 新建 / 编辑 / 复制装机单表单（支持导入模板）
│       │   └── ArchiveDialog.vue     # 归档命名确认弹窗
│       ├── views/
│       │   ├── CurrentOrdersView.vue # 当前统计工作台（合计卡片 + 16 列表格 + 归档/导出）
│       │   ├── ArchivesView.vue      # 历史归档页（历次批次、历史总计、详情、撤销/重导）
│       │   ├── TemplatesView.vue     # 配置模板管理页
│       │   └── SettingsView.vue      # 词库纠错管理 & 数据库备份/恢复
│       ├── utils/
│       │   └── format.ts             # 硬件列表 " / " 拼接与金额格式化工具
│       ├── App.vue                   # 侧边栏导航框架
│       └── main.ts
└── .github/
    └── workflows/
        └── release.yml               # macOS / Windows / Linux 三端自动编译打包
```

### 7.2 分阶段开发里程碑

| 阶段 | 核心交付内容 | 目标 |
| :--- | :--- | :--- |
| **阶段 1：环境配置与项目骨架** | 安装 Go、Node.js、Wails v2 CLI；初始化 `buildbook` Wails + Vue 3 + TypeScript + Tailwind CSS 工程；引入 `modernc.org/sqlite` 与 `excelize/v2` | `wails build` 在本地 macOS 编译通过 |
| **阶段 2：核心后端与 Excel 导出** | 完成数据库建表、`OrderService`（含词库自动沉淀）、`ArchiveService`、`DictService`、`TemplateService`、`ExportService` 与 `BackupService` | 核心 Go 单元测试全部通过，导出的 `.xlsx` 格式与公式准确 |
| **阶段 3：前端交互与四大视图** | 开发 `SmartCombobox.vue`（拼音+模糊+键盘流）、`HardwareGroupInput.vue`（多型号硬盘增行）及当前统计、历史归档、模板、词库备份 4 个页面 | 录入、复制、多型号展示、归档、撤销归档全链路可用 |
| **阶段 4：全面测试与三端打包** | 完善 Go 单元测试、前端构建校验；配置 `.github/workflows/release.yml`；本机编译 `BuildBook.app` 并验收体积与内存 | 验证安装包 ~10–15MB、内存 ~30–60MB、手动验收清单全部通过 |

---

## 8. 测试与验收计划

### 8.1 自动化校验
1. **Go 后端单元测试**：`go test -v ./...`
   - 装机单新增/编辑/删除及硬件明细级联操作；
   - 同一台服务器录入多行硬盘（如 `1T M.2 ×1`、`NVMe U.2 ×2`、`16T HDD ×4`）后，硬件拼接字符串与词库独立沉淀均准确无误；
   - 手动归档批次创建、批次统计汇总、`UnarchiveBatch` 撤销归档回滚；
   - `ExportService` 生成的真实 `.xlsx` 文件能被 `excelize.OpenFile` 回读校验，确认表头 `装机统计`、16 列顺序、行内 `=N*O` 公式及末行 `=SUM()` 汇总公式完整准确。
2. **前端构建校验**：`cd frontend && npm run build`（TypeScript 类型检查与 Vite 打包零错误）。
3. **本机打包校验**：`wails build` 成功产出 `build/bin/BuildBook.app` 并检查体积。

### 8.2 手动操作验收清单
1. 新建第 1 单：业务 `张三`，客户 `某科技`，CPU/主板/内存各录 1 行，硬盘点击 `+` 录入 3 种不同型号与数量，台数 `10`，单台金额 `30`，保存后确认表格显示金额 `300`，顶部总台数 `10`、总金额 `300`。
2. 新建第 2 单：在业务、客户和硬件输入框仅输入 2–3 个字母或拼音首字母（如 `zs`、`u.2`），确认下拉联想立即弹出历史记录，可通过键盘 `↑/↓` + `Enter` 快速填入。
3. 在列表对第 1 单点击 **「复制为新单」**，仅修改 GPU 或硬盘数量后保存，验证快速成单无误。
4. 点击 **「归档并导出 Excel」**，确认导出 `.xlsx` 文件用 Excel / Numbers / WPS 打开排版整洁、列顺序与软件一致、合计公式生效；随后验证「当前统计」已清空，「历史归档」中出现该批次记录，且支持重导与撤销归档。
5. 在 macOS 活动监视器检查运行内存占用情况。
