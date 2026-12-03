# Changelog

All notable changes to **BuildBook（装机簿）** will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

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
