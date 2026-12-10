# tests/

- **Purpose**：框架自身测试。
- **Responsibilities**：单元、集成、端到端、验收、行为、兼容性、安全、基准与样本。
- **Structure**：integration/ e2e/ acceptance/ behavior/ compatibility/ security/ benchmark/ fixtures/。
- **Entry Points**：`go test ./...`。
- **Dependencies**：internal 各包与 resources。
- **Ownership**：框架。
- **Rules**：集成测试用临时目录与本地 bare 仓库，不触碰真实项目；不跳过测试、不放宽断言。
- **Related**：[../CONTRIBUTING.md](../CONTRIBUTING.md)、[../docs/specification/SPEC.md](../docs/specification/SPEC.md)。

当前已实现：
- `integration/`：A01–A08、G01–G12、L01–L10、U01–U07 与备份保留、examples 九栈。
- `e2e/`：`TestLifecycleWithBuiltBinary` 用真实编译产物跑 init→scan→task→git→checkpoint→integrate→validate→acceptance。
- `compatibility/`：P01–P05（LF/slash 归一、Worktree 状态、同远程交接、归属路径匹配与敏感过滤、缓存环境隔离）。
- 包内单测：`internal/task`（13×13 矩阵）、`internal/testing`（T01–T12）、`internal/collaboration`（M01–M07）、`internal/cli`（契约与退出码）、`internal/validation`、`internal/acceptance`、`scripts/packrules`。

`acceptance/ behavior/ security/ benchmark/ fixtures/` 尚未建立；行为验收当前以文档固定 prompt + 人工取证进行，见 docs/release/BEHAVIOR_ACCEPTANCE.md。
