<div align="center">

# BuildBook（装机簿）

**面向服务器装配师的轻量级跨平台装机统计与提成记账桌面工具**

[![Website](https://img.shields.io/badge/官网与下载-BuildBook%20Site-1d4ed8)](https://ion-lgb.github.io/buildbook/)
[![Release](https://img.shields.io/github/v/release/ion-lgb/buildbook?display_name=tag&sort=semver)](https://github.com/ion-lgb/buildbook/releases)
[![CI](https://github.com/ion-lgb/buildbook/actions/workflows/ci.yml/badge.svg)](https://github.com/ion-lgb/buildbook/actions/workflows/ci.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Go Version](https://img.shields.io/badge/Go-1.26+-00ADD8?logo=go&logoColor=white)](go.mod)
[![Wails v2](https://img.shields.io/badge/Wails-v2-DF0000)](https://wails.io/)
[![Platforms](https://img.shields.io/badge/Platform-macOS%20%7C%20Windows%20%7C%20Linux-slate)](#安装与使用)

</div>

---

**BuildBook（装机簿）** 专为服务器装机日常统计与周期结算对账设计，解决「配置项繁多且型号冗长、同类单据重复率高、结算周期不固定、导出对账报表格式繁琐」等实际痛点。基于 **Wails v2 + 纯 Go SQLite（免 CGO）+ Vue 3** 构建，安装包仅约 **15 MB**，数据完全本地单文件存储。

## 核心特性

- **极简 16 列规格，贴合装配实战**  
  工作台表格与导出 Excel 严格保持完全一致的字段顺序：  
  `日期 | 业务 | 客户 | CPU | 主板 | 内存 | 硬盘 | 电源 | 机箱 | GPU | 网卡 | 阵列卡 | 其他 | 台数 | 单台金额 | 金额`  
  直接录入 **台数** 与 **单台金额**，实时计算 `金额 = 单台金额 × 台数`。

- **类 Excel 智能联想（模糊匹配 + 拼音首字母 + 高频优先）**  
  保存装机单时自动将业务员、客户及 10 类硬件型号分别沉淀至本地词库并统计使用频次；录入时输入关键词、多关键词或中文拼音首字母（如 `cw` 匹配 `超微`、`zs` 匹配 `张三`、`u.2` 匹配 `英特尔 P5520 NVMe U.2`）即可毫秒级弹出候选，支持 `↑/↓/Enter/Tab/Esc` 纯键盘流畅操作。

- **多型号硬件自由组合（重点解决多硬盘混配）**  
  每个硬件类目支持点击 `+` 动态增行，每一行独立联想与填写数量（如同台机器混配 `1T M.2 ×1` + `NVMe U.2 ×2` + `16T HDD ×4`）。保存时各型号**独立写入词库不污染联想**，展示与导出时自动按录入顺序拼接为：  
  `三星 PM9A3 1T M.2 / 英特尔 P5520 NVMe U.2 ×2 / 希捷 16T 企业级 HDD ×4`（数量为 1 自动省略 `×1`）。

- **手动周期归档、全局检索与多批合并**  
  不按自然月硬性切割，完全按实际结算周期手动点击 **「归档并导出 Excel」**：先确认保存路径并生成报表，成功后自动在 `backups/` 生成一致性数据库快照并封存至「历史归档」。支持历史批次 **重命名**、**跨全部归档全局检索**、勾选多批 **合并导出 Excel**、**重导 Excel** 与 **撤销归档**。

- **财务汇报模板 & 单行配置复制**  
  - **一键财务汇报**：自动按业务员统计总台数与含 GPU 机型台数，生成标准对账文本（含 `装机数量`、`GPU` 标注、`共计` 与 `金额`）并支持微调复制发群。  
  - **单行配置复制**：点击表格操作栏复制按钮，即刻生成清爽的配置清单文本发送到工作群核对。

- **高速录入与工作台效率工具**  
  - 支持 `⌘/Ctrl + N` 全局快捷键新建单据、`⌘/Ctrl + Enter` 快捷保存、**「保存并再录一单」**（可选保留日期/业务/客户）以及 **自定义单台金额快捷档位**。  
  - 支持工作台 **双击行编辑**、点击表头排序、**隐藏全空硬件列**、快速业务/客户汇总筛选条，以及 **浅色 / 深色 / 跟随系统** 三态主题切换。

- **统计看板、配置模板与词库同步纠错**  
  - **统计看板**：软件内直接查看当前或历史累计的业务员/客户汇总、GPU 机型占比与历次归档周期走势。  
  - **配置模板**：高频标准机型一键存为模板，新建装机单直接导入。  
  - **词库纠错**：修改错别字词条时，若目标正确词条已存在自动合并使用频次，并支持勾选 **同步修正历史装机单**。

- **WebDAV 多设备云同步（安全防冲突 + 拉取前自动备份）**  
  支持坚果云、Nextcloud、Alist、群晖 NAS 等标准 WebDAV 网盘同步 `buildbook.db`：  
  - 凭据独立保存在本地 `webdav.json`，拉取云端数据不会覆盖本机账号配置；  
  - 上传前自动对比云端 SHA-256，检测到其他设备新数据时弹出冲突提示（可取消、改用拉取或强制覆盖）；  
  - 下载拉取前自动验证 SHA-256 校验和与 SQLite 完整性，并先在 `backups/` 生成本地安全快照；支持侧边栏一键上传/拉取与增删改自动静默上传。

- **专业双工作表 Excel 报表（`excelize/v2`）**  
  - **Sheet 1 `装机统计`**：合并大表头、冻结首两行、16 列自动换行与行高列宽适配、行内写入真实公式 `=N*O`、末行写入 `=SUM(...)` 合计公式。  
  - **Sheet 2 `业务与客户汇总`**：自动生成「按业务员汇总」与「按客户汇总」对账表并附带 `=SUM(...)` 汇总行。

## 本地数据存储

所有业务数据与联想词库均保存在本地单个 SQLite 数据库文件 `buildbook.db`（开启 `WAL` 模式与外键级联），软件内支持一键打开数据目录、使用 `VACUUM INTO` 进行一致性备份以及校验恢复：

| 平台 | 默认数据库路径 |
| :--- | :--- |
| **macOS** | `~/Library/Application Support/BuildBook/buildbook.db` |
| **Windows** | `%APPDATA%\BuildBook\buildbook.db` |
| **Linux** | `~/.local/share/BuildBook/buildbook.db`（或 `$XDG_DATA_HOME/BuildBook/buildbook.db`） |

## 技术栈

| 层级 | 选型 | 说明 |
| :--- | :--- | :--- |
| **桌面框架** | [Wails v2](https://wails.io/) | 调用系统原生 WebView（WebKit / WebView2 / WebKitGTK），轻量低内存 |
| **后端语言** | Go 1.26+ | 静态编译、事务安全、原生文件对话框与系统目录集成 |
| **数据库** | [`modernc.org/sqlite`](https://pkg.go.dev/modernc.org/sqlite) | 纯 Go SQLite 驱动，**零 CGO 依赖**，跨平台编译稳定 |
| **Excel 引擎** | [`github.com/xuri/excelize/v2`](https://xuri.me/excelize/) | 原生写入 `.xlsx` 样式、冻结窗格、数字格式与公式 |
| **前端界面** | Vue 3 + TypeScript + Tailwind CSS + Vite | 响应式高信息密度桌面工作台 |
| **拼音检索** | [`pinyin-pro`](https://github.com/zh-lx/pinyin-pro) + [`lucide-vue-next`](https://lucide.dev/) | 中文拼音首字母/全拼离线检索与矢量图标 |

## 安装与使用

### 下载预编译安装包

前往 [**BuildBook 官方网站下载页**](https://ion-lgb.github.io/buildbook/#download)（自动识别当前系统）或 [GitHub Releases](https://github.com/ion-lgb/buildbook/releases) 下载对应平台产物（每次推送 `v*` 标签自动编译发布并附带 `SHA256SUMS.txt` 与中文更新日志）：
- **macOS (Apple Silicon & Intel 通用)**：`BuildBook-v*-macOS-universal.dmg`（推荐，拖入「应用程序」）或 `BuildBook-v*-macOS-universal.zip`
- **Windows (64位)**：`BuildBook-v*-windows-amd64-setup.exe`（NSIS 安装向导，默认简体中文）或 `BuildBook-v*-windows-amd64-portable.zip`（绿色免安装）
- **Linux (64位)**：`BuildBook-v*-linux-amd64.deb`（Debian/Ubuntu 一键安装）或 `BuildBook-v*-linux-amd64.tar.gz`（需系统已安装 `gtk3` 与 `webkit2gtk-4.1`）

### 从源码开发与构建

前置要求：
- Go `1.26+`
- Node.js `20+`
- Wails CLI v2：`go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.1`
- Linux 额外系统库：`sudo apt-get install -y libgtk-3-dev libwebkit2gtk-4.1-dev`

```bash
# 1. 克隆仓库
git clone https://github.com/ion-lgb/buildbook.git
cd buildbook

# 2. 运行 Go 后端单元测试
go test -v ./...

# 3. 启动热更新开发模式
wails dev

# 4. 编译当前平台生产版本（产物位于 build/bin/）
wails build
# Linux (WebKitGTK 4.1) 请使用：
# wails build -tags webkit2_41
```

校验前端 TypeScript 类型与打包：

```bash
cd frontend
npm install
npm run build
```

### 发布新版本

项目配置了 [.github/workflows/release.yml](.github/workflows/release.yml) 与 [.github/scripts/generate_release_notes.py](.github/scripts/generate_release_notes.py)，推送 `v*` 语义化版本标签后将自动运行全部测试、编译三端安装包（`.dmg` / `.zip` / `-setup.exe` / `-portable.zip` / `.deb` / `.tar.gz`）、生成 `SHA256SUMS.txt` 并根据 `CHANGELOG.md` 与 Conventional Commits 自动撰写中英双语 Release 更新日志：

```bash
git tag v1.1.0
git push origin v1.1.0
```

## 目录结构

```text
buildbook/
├── .github/                  # CI/Release 工作流、更新日志生成脚本与 Issue/PR 模板
├── build/                    # Wails 跨平台应用图标、Info.plist 与 Windows NSIS 安装脚本
├── docs/
│   └── DEVELOPMENT_PLAN.md   # 详细开发计划、数据库 DDL 与接口契约文档
├── frontend/                 # Vue 3 + TypeScript + Tailwind CSS 前端工程
│   └── src/
│       ├── components/       # SmartCombobox, HardwareGroupInput, OrderDrawer, ArchiveDialog, FinanceReportModal, WebDAVSyncCard
│       ├── composables/      # 词库缓存、WebDAV 同步状态、主题切换与全局 Toast 通知
│       ├── utils/            # 拼音索引匹配、财务汇报模板与格式化工具
│       └── views/            # 当前统计、统计看板、历史归档、配置模板、词库与云同步设置五大视图
├── internal/
│   ├── db/                   # SQLite 初始化、迁移、VACUUM 备份与校验恢复
│   ├── model/                # 10 类硬件常量、DTO 与格式化辅助函数
│   └── service/              # Order / Archive / Dict / Template / Stats / Export / WebDAV 服务与单元测试
├── app.go                    # Wails 后端方法绑定入口
├── main.go                   # 应用窗口配置与启动入口
└── wails.json                # Wails 项目元信息与构建配置
```

## 相关文档

- [开发计划与技术设计文档](docs/DEVELOPMENT_PLAN.md)
- [更新日志 (CHANGELOG)](CHANGELOG.md)
- [贡献指南 (CONTRIBUTING)](CONTRIBUTING.md)
- [行为准则 (CODE_OF_CONDUCT)](CODE_OF_CONDUCT.md)
- [安全策略 (SECURITY)](SECURITY.md)

## 开源协议

本项目基于 [MIT License](LICENSE) 开源。
