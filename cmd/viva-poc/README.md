# BuildBook Viva 原生桌面端

本目录位于独立分支 `poc/viva-ui`，在不改动现有 Wails + Vue 代码的前提下，使用 [`github.com/vivaui/viva`](https://github.com/vivaui/viva)（`v0.6.12`）实现与 `main` 分支功能对齐的纯 Go 原生桌面客户端（零 WebView2、零 Node.js、零 CGO）。

## 已实现功能（与 `main` 对齐）

1. **当前统计 (`view_orders.go`)**
   - 顶部 3 张 KPI 卡片 + `财务汇报` / `导入 Excel` / `仅导出 Excel` / `归档并导出 Excel` / `+ 新建装机单`
   - 多条件实时过滤（关键词、业务、客户、起止日期）、`隐藏空列`、`快速汇总`（可点击业务/客户胶囊快速筛选）、重置筛选
   - 16 列宽表格（左 3 列冻结、勾选框、排序、双击编辑、底部合计栏）
   - 多选批量操作（归档并导出已选、仅导出已选 Excel、已选财务汇报、批量删除）与单行操作（编辑、复制为新单、复制配置、删除）
   - 右侧新建/编辑/复制抽屉：
     - 粘贴微信/钉钉配置文本智能识别填表（含词库匹配、清空/追加、未归类行追加到「其他」）
     - 从配置模板一键导入 & 底部「存为模板」
     - 纯 Go 拼音联想 `SmartCombobox`（首字母 / 全拼 / 多词匹配）
     - 可自定义并持久化的快捷金额档位（`ui_prefs.json`）
     - `保存并再录一单`（可选保留日期/业务/客户）及 `Ctrl+Enter` 保存
   - 归档并导出弹窗：支持全部未归档、已勾选部分归档、按截止日期部分归档，确认路径取消自动中止，归档前自动创建备份快照
2. **统计看板 (`view_stats.go`)**
   - `当前未归档 / 历史已归档 / 全部累计` 切换、刷新、一键复制财务汇报
   - 4 张 KPI 卡片 + 2 张 Viva 原生 GPU 柱状图 + 业务员/客户汇总明细表
3. **历史归档 (`view_archives.go`)**
   - 4 张历史累计 KPI 卡片 + 跨全部归档全局搜索（关键词 + 日期范围）
   - 多批次勾选（合并财务汇报、合并导出 Excel）+ `导入历史 Excel`
   - 单批次重命名、财务汇报、重导 Excel、撤销归档（退回当前统计）
   - 历史单据明细预览、复用为新单、复制配置文本
4. **配置模板 (`view_templates.go`)**
   - 模板卡片网格 + 右侧新建/编辑抽屉（10 类硬件动态增删 + 拼音联想）+ 删除确认
5. **词库与备份 (`view_settings.go`)**
   - **词库纠错**：分类筛选、搜索、改名/自动合并频次（可选同步修正历史装机单）、删除
   - **WebDAV 云同步**：坚果云 / Nextcloud / Alist 快捷模板、密码显隐切换、启用/自动静默上传、测试连接、上传/拉取、云端冲突与拉取确认弹窗、侧边栏快捷同步栏（`webdav.json` 本地独立存储）
   - **本地备份与恢复**：打开数据目录/备份目录、手动备份 `.db`、从备份文件恢复、自动快照列表与恢复
6. **外观与快捷键**
   - 浅色 / 深色 / 跟随系统（实时监听系统深浅色切换），偏好持久化到 `ui_prefs.json`
   - 全局 `⌘/Ctrl + N` 新建装机单，抽屉内 `⌘/Ctrl + Enter` 保存表单

## 编译与运行

### 运行（演示数据，不影响真实 `buildbook.db`）

```powershell
go run ./cmd/viva-poc --demo
```

可选参数：
- `--demo`：使用临时演示数据库（预填 5 条当前单据 + 3 批历史归档 + 2 个配置模板）
- `--db <路径>`：指定 SQLite 数据库路径（默认使用本机 BuildBook 真实数据库）
- `--theme light|dark|system`：覆盖已保存的外观主题

### 编译 Windows 单文件（纯 Go、无 CGO、无 WebView2）

```powershell
$env:GOOS="windows"; $env:GOARCH="amd64"; $env:CGO_ENABLED="0"
go build -trimpath -ldflags="-s -w -H=windowsgui" -o buildbook-viva-windows.exe ./cmd/viva-poc
```

### 运行测试

```powershell
go test -v ./cmd/viva-poc ./internal/...
```
