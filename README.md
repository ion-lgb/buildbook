# BuildBook（装机簿）

面向服务器装配师的轻量级跨平台装机统计与提成记账桌面软件（支持 **macOS / Windows / Linux**）。

## 核心特性

- **极简字段，贴合装配实战**：严格按 `日期 | 业务 | 客户 | CPU | 主板 | 内存 | 硬盘 | 电源 | 机箱 | GPU | 网卡 | 阵列卡 | 其他 | 台数 | 单台金额 | 金额` 排列，直接按台数 × 单台金额核算。
- **类 Excel 智能联想**：业务、客户与 10 类硬件自动沉淀历史词库，支持任意子串模糊匹配、中文拼音首字母联想与高频优先排序，键盘流快速录入。
- **多型号硬件自由组合**：针对同台服务器多型号硬盘（如 `1T M.2 / NVMe U.2 ×2 / 16T HDD ×4`）等场景支持同类目动态多行录入，既保持独立词库又不失斜杠拼接习惯。
- **一键复制成单 & 配置模板**：高频相似机型一键复制改配，常用配置可存为模板直接带入。
- **手动周期归档 & 一键导出 Excel**：不按自然月硬切，自由把控结算周期；一键归档并导出带表头、`=SUM()` 公式及业务/客户汇总表的 `.xlsx` 报表，历史归档永久可查、可重导、可撤销。
- **极致轻量 & 本地单文件**：基于 Wails v2 + 纯 Go SQLite（免 CGO 依赖），安装包仅约 10–15MB，运行内存约 30–60MB。

## 技术栈

- **桌面壳**：[Wails v2](https://wails.io/)
- **后端**：Go + [modernc.org/sqlite](https://pkg.go.dev/modernc.org/sqlite) + [excelize/v2](https://xuri.me/excelize/)
- **前端**：Vue 3 + TypeScript + Tailwind CSS + pinyin-pro

## 文档

- 详细开发计划与技术设计文档：[docs/DEVELOPMENT_PLAN.md](docs/DEVELOPMENT_PLAN.md)

## 当前状态

- [x] 需求确认与技术方案设计
- [x] 开发计划与数据库/接口设计文档
- [ ] 阶段 1：环境搭建与 Wails 项目骨架初始化
- [ ] 阶段 2：Go 后端核心服务与 Excel 导出实现
- [ ] 阶段 3：Vue 3 前端界面与 SmartCombobox 联想交互
- [ ] 阶段 4：单元测试与 macOS / Windows / Linux 三端自动打包
