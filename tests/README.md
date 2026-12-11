# tests/

- **Purpose**：框架自身测试。
- **Responsibilities**：单元、集成、端到端、验收、行为、兼容性、安全、基准与样本。
- **Structure**：integration/ e2e/ compatibility/ fixtures/（acceptance/ behavior/ security/ benchmark/ 未建立，对应用例分散在现有目录，见下）。
- **Entry Points**：`go test ./...`。
- **Dependencies**：internal 各包与 resources。
- **Ownership**：框架。
- **Rules**：集成测试用临时目录与本地 bare 仓库，不触碰真实项目；不跳过测试、不放宽断言。
- **Related**：[../CONTRIBUTING.md](../CONTRIBUTING.md)、[../docs/specification/SPEC.md](../docs/specification/SPEC.md)。

当前已实现：
- `integration/`：A01–A08、G01–G12、L01–L10、U01–U07 与备份保留、examples 九栈；`TestFrameworkDirectoryNavigation` 动态遍历仓库，强制 SPEC §21 的八要素 README（`vcf validate docs` 只覆盖用户项目的 `.vibecoding/`，管不到框架源码树）。
- `e2e/`：`TestLifecycleWithBuiltBinary` 用真实编译产物跑 init→scan→task→git→checkpoint→integrate→validate→acceptance。
- `compatibility/`：P01–P05（LF/slash 归一、Worktree 状态、同远程交接、归属路径匹配与敏感过滤、缓存环境隔离）。
- 包内单测：`internal/task`（13×13 矩阵）、`internal/testing`（T01–T12）、`internal/collaboration`（M01–M07）、`internal/cli`（契约与退出码）、`internal/validation`、`internal/acceptance`、`scripts/packrules`。

- `fixtures/behavior-go/`：B01–B06 行为验收的固定 Go fixture（含嵌套模块、docs、stats、cache），配套 setup 变异脚本见 docs/release/evidence/raw/。
- 安全底线用例在 `integration/init_test.go`（`TestSafetyFloorNotLoosenable`）与 `compatibility/platform_test.go`（`TestP04SensitiveInsideOwnedDir`），未单独建 `security/`。

`acceptance/ behavior/ benchmark/` 尚未建立：项目现场验收由 `internal/acceptance` 实现并由 e2e 调用；行为验收 B01–B06 以固定 fixture + 人工取证进行，报告见 docs/release/evidence/，判定见 docs/release/BEHAVIOR_ACCEPTANCE.md；无基准测试。
