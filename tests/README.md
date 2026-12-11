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
- 包内单测：`internal/task`（13×13 矩阵）、`internal/testing`（T01–T12 + 复用开关/重试上限）、`internal/collaboration`（M01–M07）、`internal/cli`（契约与退出码、C01–C10 配置生效）、`internal/git`（H01–H06 钩子门禁）、`internal/efficiency`（E01–E05 计数与并发闸门）、`internal/quality`（Q01–Q08 审计判定）、`internal/validation`、`internal/acceptance`、`scripts/packrules`。

M9 新增用例的落点：
- **C01–C10 配置生效**：`internal/cli/config_behavior_test.go`。每项断言「改配置 → 行为改变」，而不是只断言配置能读写。
- **H01–H06 钩子门禁**：`internal/git/hooks_test.go`。含 `TestInstalledHookActuallyBlocksRealCommit`——构建真实 CLI、装钩子、执行真实 `git commit`，断言被拦下；不覆盖用户自有钩子由 `TestInstallUninstallNeverTouchesForeignHooks` 守住。
- **E01–E05 效率与并发**：`internal/efficiency/efficiency_test.go`、`gate_test.go`。含跨进程槽位/名额占满、TTL 过期回收、持有者名防路径穿越。
- **Q01–Q08 终局审计**：`internal/quality/quality_test.go`。重点钉住「声称 fixed 但回归非 pass 不算闭环」「P0 不可风险豁免」「pass 需证据」「三轮视角必须不同」。
- **Schema/Go 契约一致性**：`internal/config/schema_consistency_test.go` 直接读 `resources/schemas/config.schema.json` 的 enum 与数值上下界，逐值核对 `config.Validate`。已用「把 Go 上界放宽」注入验证会失败。此前 `worktree_policy` 枚举与 `agents.max_parallel`/`max_retries_same_command` 上界两边不一致，靠人工评审发现不了。

- `fixtures/behavior-go/`：B01–B06 行为验收的固定 Go fixture（含嵌套模块、docs、stats、cache），配套 setup 变异脚本见 docs/release/evidence/raw/。
- 安全底线用例在 `integration/init_test.go`（`TestSafetyFloorNotLoosenable`）与 `compatibility/platform_test.go`（`TestP04SensitiveInsideOwnedDir`），未单独建 `security/`。

`acceptance/ behavior/ benchmark/` 尚未建立：项目现场验收由 `internal/acceptance` 实现并由 e2e 调用；行为验收 B01–B06 以固定 fixture + 人工取证进行，报告见 docs/release/evidence/，判定见 docs/release/BEHAVIOR_ACCEPTANCE.md；无基准测试。
