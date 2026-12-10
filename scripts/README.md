# scripts/

- **Purpose**：构建期工具，不参与运行时，不要求用户安装。
- **Responsibilities**：生成模式 B 规则包；后续可容纳发布与打包辅助工具。
- **Structure**：`packrules/`（`main.go` 生成 `dist/vcf-rules-v<X.Y.Z>.zip`，`main_test.go` 验证解压可用性）。
- **Entry Points**：`go run ./scripts/packrules [-version X.Y.Z] [-out dist]`。
- **Dependencies**：Go 标准库 `archive/zip`；`internal/workspace` 物化、`resources.FS` 嵌入内容。
- **Ownership**：框架。
- **Rules**：纯 Go 标准库，禁止引入 Python 脚本层或第三方运行时依赖；规则包不含 `bin/`；不写用户 `AGENTS.md`，只输出 `AGENTS.vcf-block.md` 模板；产物只落 `dist/`（不提交）。
- **Related**：[../docs/release/README.md](../docs/release/README.md)、[../docs/architecture/DISTRIBUTION_ARCHITECTURE.md](../docs/architecture/DISTRIBUTION_ARCHITECTURE.md)、[../resources/README.md](../resources/README.md)。