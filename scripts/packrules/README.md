# scripts/packrules/

- **Purpose**：生成模式 B 规则包，供无 CLI 场景解压使用。
- **Responsibilities**：以 `workspace.Materialize` 物化一份 mode b 布局到暂存目录，剔除 `bin/`，附 AGENTS 区块模板，打成 `vcf-rules-v<版本>.zip`。
- **Structure**：main.go、main_test.go。
- **Entry Points**：`go run ./scripts/packrules`（默认读仓库 `VERSION`，可用 `--version` 覆盖）。由 `ci.yml` 与 `release.yml` 调用。
- **Dependencies**：`resources`（embed.FS）、`internal/workspace`。
- **Ownership**：框架。构建期工具，不进用户项目。
- **Rules**：规则包必须与二进制内嵌 resources 同源，避免 CLI 与规则漂移；不得包含 `bin/`；不得引入第三方构建期依赖；`TestPackRulesUsableWithoutCLI` 断言解压后 docs/config 校验通过。
- **Related**：[../README.md](../README.md)、[../../docs/release/README.md](../../docs/release/README.md)、[../../internal/README.md](../../internal/README.md)。