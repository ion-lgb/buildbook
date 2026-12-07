# BuildBook Viva 原生 UI 最小 POC

本目录位于独立分支 `poc/viva-ui`，用于在**不改动现有 Wails + Vue 代码**的前提下，验证将 BuildBook 图形界面迁移到 [`github.com/vivaui/viva`](https://github.com/vivaui/viva)（`v0.6.12`）的实际效果与可行性。

## 已实现的核心验证场景

1. **直接复用现有 Go 业务层**：直连 `internal/db` 与 `internal/service`（SQLite、Excel 导出、归档、统计、词库），零 WebView、零 Node.js。
2. **16 列宽表格（当前统计）**：
   - `ui.Table` + 左 4 列冻结（勾选框 + 日期 + 业务 + 客户）+ 横纵滚动
   - 表头点击排序（日期 / 台数 / 单台金额 / 金额）
   - 多选勾选 + 批量删除 + 行双击编辑 + 底部合计栏
   - 隐藏空列、多条件实时过滤、复制单行配置到剪贴板、系统保存弹窗导出 Excel
3. **右侧新建/编辑抽屉 + 纯 Go 拼音联想框 (`SmartCombobox`)**：
   - 使用 `ui.Drawer` + `ui.Popover` + `go-pinyin` 复现自由输入与拼音首字母/全拼/多词联想（如输入 `zs` 匹配 `张三`，输入 `sx 64g` 匹配 `三星 64G DDR5 4800`）
   - 支持 10 类硬件动态增删多行与快捷金额档位
4. **统计看板（Viva 原生 GPU 柱状图）**：
   - 使用 `ui/chart.Bar` 渲染按业务员金额柱状图 & 历史归档周期金额走势图
   - 支持 `当前未归档 / 历史已归档 / 全部累计` 切换与明细表
5. **浅色 / 深色 / 跟随系统主题切换** + `历史归档` 批次查看与导出。

## 快速运行

### 1. 使用内置演示数据运行（推荐，不影响真实 `buildbook.db`）

```bash
go run ./cmd/viva-poc --demo
```

可选参数：
- `--demo`：在临时目录创建演示数据库并预填 5 条当前单据 + 3 批历史归档
- `--db /path/to/buildbook.db`：指定数据库路径（默认直接打开本机 BuildBook 真实数据库）
- `--theme light|dark|system`：指定初始主题

### 2. 交叉编译 Windows 单文件（纯 Go、无 CGO、无 WebView2）

```bash
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -H=windowsgui" -o buildbook-viva-windows.exe ./cmd/viva-poc
```

### 3. 运行无头测试（可选导出截图）

```bash
go test -v ./cmd/viva-poc
# 导出无头截图：
VIVA_POC_SCREENSHOT_DIR=/tmp/viva-poc-shots go test -v ./cmd/viva-poc
```

## 建议重点实机测试项（尤其是 Windows）

- **中文输入法（微软拼音 / 搜狗 / Rime）**：在搜索栏、抽屉内 `SmartCombobox` 输入中文时，候选框位置是否跟随光标、退格/选词/粘贴是否正常、ClearType 字体清晰度是否可接受。
- **16 列宽表格体验**：对比现有 Vue 表格（单行多型号自动换行 + 右侧固定 4 个行内图标按钮）与 Viva `ui.Table`（等高单行省略 + 左侧冻结 4 列 + 选中行顶部操作栏）的录入与查账手感。
- **抽屉内 `SmartCombobox` 浮层**：输入拼音弹出候选项后，鼠标点击、滚动抽屉、关闭抽屉时的焦点与层级表现。
