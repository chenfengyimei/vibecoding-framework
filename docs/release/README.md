# docs/release/

- **Purpose**：发布与验收文档中心，覆盖分发产物、安装方式、发布门禁与行为取证。
- **Responsibilities**：安装说明、GATE 判定矩阵、行为验收固定 prompt 与证据要求、发布流水线说明。
- **Structure**：README.md（本导航）、INSTALL.md、GATE_MATRIX.md、BEHAVIOR_ACCEPTANCE.md、evidence/（B01–B06 取证）。
- **Entry Points**：[GATE_MATRIX.md](GATE_MATRIX.md) 判定当前是否可发布；[INSTALL.md](INSTALL.md) 供用户接入。
- **Dependencies**：`.github/workflows/release.yml`、`scripts/packrules`、`tests/`、[../specification/SPEC.md](../specification/SPEC.md) 第十八/十九章。
- **Ownership**：框架。
- **Rules**：每个主要目录含 README 八要素；门禁判定必须引用可复现证据；未执行项标注 UNVERIFIED，禁止用文档完成度代替功能完成度；未经所有者授权不推送、不打 tag、不发布 Release。
- **Related**：[../cli/CLI.md](../cli/CLI.md)、[../architecture/DISTRIBUTION_ARCHITECTURE.md](../architecture/DISTRIBUTION_ARCHITECTURE.md)、[../../CHANGELOG.md](../../CHANGELOG.md)。

## 当前发布

`v1.0.1`（2026-12-11）：<https://github.com/chenfengyimei/vibecoding-framework/releases/tag/v1.0.1>

- 退出码契约修复版；规则内容与 1.0.0 相同（仅 `VERSION` 与 `MANIFEST.json` 版本字段不同），无需迁移。修复在二进制里，升级须替换可执行文件。
- CI run 48600660674 四平台全绿；发布流水线 `build` 与 `clean-env` 全绿。
- 资产 8 个：六平台二进制 + `vcf-rules-v1.0.1.zip` + `SHA256SUMS`。
- 前一版 `v1.0.0`（2026-12-10）仍可用，但退出码不符合契约，建议升级。
- 判定与未执行项见 [GATE_MATRIX.md](GATE_MATRIX.md)；接入步骤见 [INSTALL.md](INSTALL.md)。

## 产物

| 产物 | 生成方式 | 说明 |
| --- | --- | --- |
| `vcf-<os>-<arch>[.exe]` | `go build`（六目标） | windows/darwin/linux × amd64/arm64 |
| `vcf-rules-v<X.Y.Z>.zip` | `go run ./scripts/packrules` | 模式 B 规则包，含 `.vibecoding/`（不含 `bin/`）与 `AGENTS.vcf-block.md` |
| `SHA256SUMS` | `sha256sum vcf-*` | 覆盖二进制与规则包 |

## 流水线

- `ci.yml`：四平台（ubuntu-latest / windows-latest / macos-15-intel / macos-15）build + vet + `test -count=1`，另加六目标交叉编译、规则包与校验和。`macos-13`/`macos-14` 已分别于 2025-12-08、2026-11-02 退役；`macos-15-intel` 是最后一个 x86_64 镜像，用于覆盖 amd64。引擎无第三方依赖、无 `go.sum`，故 `setup-go` 关闭缓存。
- `release.yml`：`v*` tag 触发；校验 tag 与 `VERSION` 一致 → vet/test → 六目标构建 → 规则包 → SHA256SUMS → 干净容器（仅 git/unzip，无 go/python/node）跑生命周期与规则包解压 → 从 CHANGELOG 抽取本版本段落作为 Release 说明 → 创建 GitHub Release。
- 不用 `gh release create --generate-notes`：该参数在 1.0.1 发布时连续两次触发 GitHub API `HTTP 500`，去掉后同一 tag 立即创建成功。改为按 `## [<version>]` 从 CHANGELOG 抽取段落，缺失即失败，不静默发空说明。
- 未使用 GoReleaser：交叉编译与校验和已由纯 `go build` + `sha256sum` 覆盖，避免引入额外构建期工具链。