# 贡献指南 (Contributing Guide)

感谢关注并参与 **BuildBook（装机簿）** 的开发与完善！

## 开发环境准备

1. **Go 1.26+**（确保 `$(go env GOPATH)/bin` 在 `PATH` 中）
2. **Node.js 20+** 与 npm
3. **Wails CLI v2**：
   ```bash
   go install github.com/wailsapp/wails/v2/cmd/wails@v2.17.1
   ```
4. **Linux 桌面开发依赖**（仅 Linux 需要）：
   ```bash
   sudo apt-get update && sudo apt-get install -y libgtk-3-dev libwebkit2gtk-4.1-dev
   ```

## 开发与提交流程

1. Fork 本仓库并从 `main` 创建特性分支，例如：
   - `feat/export-pdf`
   - `fix/combobox-ime-enter`
   - `docs/update-readme`
2. 遵循 [Conventional Commits](https://www.conventionalcommits.org/) 规范编写每次提交信息：
   - `feat:` 新功能
   - `fix:` Bug 修复
   - `docs:` 文档更新
   - `refactor:` 代码重构（非新功能/非修 Bug）
   - `test:` 测试用例补充或修改
   - `ci:` CI/CD 工作流或 GitHub 模板调整
   - `chore:` 构建配置、依赖更新或仓库杂项
3. 保持代码整洁并遵循 [.editorconfig](.editorconfig) 缩进格式（Go 使用 Tab，前端与配置文件使用 2 空格）。
4. 修改 Go 绑定方法（`app.go` 或 `internal/model/types.go`）后，请运行 `wails generate module` 刷新前端 `wailsjs` 类型绑定后再检查 TypeScript 编译。

## 提交 PR 前的检查清单

请在提交 Pull Request 前确保以下命令全部通过：

```bash
# 1. Go 静态检查与单元测试
go vet ./...
go test -v ./...

# 2. 前端类型检查与生产构建
cd frontend
npm ci
npm run build

# 3. 桌面应用全量编译（回到仓库根目录）
cd ..
wails build
```

## 行为准则

所有参与者请遵守本项目的 [行为准则 (CODE_OF_CONDUCT.md)](CODE_OF_CONDUCT.md)。
