# .github/

- **Purpose**：GitHub 侧的自动化与协作模板。
- **Responsibilities**：四平台 CI、tag 触发的发布流水线、PR 模板。
- **Structure**：workflows/ci.yml、workflows/release.yml、PULL_REQUEST_TEMPLATE.md。
- **Entry Points**：push/PR 触发 `ci.yml`；`v*` tag 触发 `release.yml`。
- **Dependencies**：`go vet`/`go test`、`scripts/packrules`、`gh` CLI；容器 job 只装 git 与 unzip。
- **Ownership**：框架。
- **Rules**：CI 矩阵为 ubuntu-latest / windows-latest / macos-15-intel（amd64）/ macos-15（arm64）；`macos-13`、`macos-14` 已退役不得使用。纯标准库无 `go.sum`，`setup-go` 关闭缓存；测试统一 `-count=1`。发布须校验 tag 与 `VERSION` 一致，并通过干净容器无运行时验证。Release 说明从 CHANGELOG 抽取，不用 `--generate-notes`（曾触发 API HTTP 500）。判定门禁看实际执行的 job，不看 run 级 conclusion。
- **Related**：[../docs/release/README.md](../docs/release/README.md)、[../docs/release/GATE_MATRIX.md](../docs/release/GATE_MATRIX.md)、[../CONTRIBUTING.md](../CONTRIBUTING.md)。