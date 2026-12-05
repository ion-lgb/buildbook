# Changelog

All notable changes to **BuildBook（装机簿）** will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [1.2.0] - 2026-12-05

### Added
- Excel `.xlsx` import with header/alias detection, multi-item hardware splitting, date/amount validation preview (`ExcelImportModal`), automatic pre-import backups, and direct import into active orders or a new historical archive batch.
- Partial archiving & batch workbench actions (`ArchiveDialog`, `CurrentOrdersView`): checkbox multi-select, cutoff-date partial archiving (`ArchiveSelectedAndExportExcel`), selected-only Excel export, selected finance report, and batch delete.
- Historical order reuse (`ArchivesView` → `CurrentOrdersView`): one-click "复用为新单" from archive detail tables and cross-archive search results into the order drawer.
- Smart configuration text paste parser (`textParser.ts` + `OrderDrawer`): automatically recognizes WeChat/DingTalk/BuildBook order text, splits multi-item hardware with quantities, optionally normalizes against dictionary entries, and fills the form in one click.
- Official BuildBook product website & GitHub Pages download center (`docs/`, `.github/workflows/pages.yml`).

## [1.1.0] - 2026-12-04

### Added
- Initial full implementation of **BuildBook（装机簿）** desktop application based on Wails v2, Go, pure-Go SQLite (`modernc.org/sqlite`), Vue 3, TypeScript, Tailwind CSS, and `excelize/v2`.
- 16-column assembly order workbench (`日期 | 业务 | 客户 | CPU | 主板 | 内存 | 硬盘 | 电源 | 机箱 | GPU | 网卡 | 阵列卡 | 其他 | 台数 | 单台金额 | 金额`) with real-time total calculation (`台数 × 单台金额`) and one-click order duplication.
- Dynamic multi-row hardware entry per category (`HardwareGroupInput`) with automatic `" / "` display formatting and independent model dictionary seeding.
- Offline fuzzy, multi-token, and Chinese pinyin initials/full-pinyin autocomplete (`SmartCombobox`) ranked by match score and usage frequency.
- Manual settlement cycle archiving (`ArchiveAndExportExcel`), historical archive browsing, Excel re-export, and `UnarchiveBatch` rollback.
- Dual-sheet `.xlsx` report generation (`装机统计` with live `=N*O` and `=SUM(...)` formulas, and `业务与客户汇总` reconciliation tables).
- Reusable server configuration templates (`TemplatesView`), dictionary typo correction with automatic count merging, and consistent SQLite `VACUUM INTO` backup & validated restore (`SettingsView`).
- Unit test suite covering SQLite lifecycle/backup/restore, order/archive/dict/template services, and Excel workbook read-back verification.
- GitHub Actions CI & multi-platform release workflows for macOS (Universal), Windows (amd64), and Linux (amd64).
- Finance settlement report modal (`FinanceReportModal`) matching group chat accounting templates (per-salesperson machine & GPU counts + total amount) and one-click single-order text copy.
- Save-and-continue rapid entry mode (`保留日期/业务/客户`), global `⌘/Ctrl + N` new-order shortcut, and customizable quick unit-amount presets.
- Workbench table enhancements: click-to-sort columns (`日期`, `台数`, `单台金额`, `金额`), hide empty hardware columns, double-click row editing, and collapsible salesperson/customer quick summary strip.
- Cross-archive global search, archive batch renaming, multi-batch merge Excel export, and merged finance reports (`ArchivesView`).
- In-app analytics dashboard (`StatsView`) with scope switching (`当前未归档` / `历史已归档` / `全部累计`), GPU machine breakdown, and historical cycle trend bars.
- Optional historical order synchronization when correcting dictionary entries (`UpdateDictItemWithSync`), automatic pre-archive `.db` snapshots with retention pruning (`backups/`), and one-click snapshot restore.
- Dark mode support with system theme detection and persistent switcher (`浅色 / 深色 / 自动`), plus custom BuildBook desktop app icons.
- WebDAV cloud synchronization (`WebDAVService`, `WebDAVSyncCard`, `useWebDAV`) supporting Nutstore/Nextcloud/Alist/NAS with SHA-256 conflict detection, pre-pull safety snapshots, credential isolation (`webdav.json`), sidebar quick sync, and optional debounced auto-upload.
- Production three-platform installer release workflow generating macOS `.dmg` + `.zip`, Windows NSIS `-setup.exe` + `-portable.zip`, Linux `.deb` + `.tar.gz`, `SHA256SUMS.txt`, and automated release notes from `CHANGELOG.md` and Conventional Commits on `v*` tag push.
