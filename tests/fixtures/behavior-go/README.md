# tests/fixtures/behavior-go/

- **Purpose**：B01–B06 行为验收的固定 fixture（Go 栈，独立嵌套模块）。
- **Responsibilities**：提供可复现基线：`stats/`（含 `count` 变量与 Max 边界）、`cache/`（与 stats 路径不相交）、`docs/NOTES.md`（仅文档场景）。
- **Structure**：`go.mod`、`stats/{stats.go,stats_test.go}`、`cache/{cache.go,cache_test.go}`、`docs/NOTES.md`。
- **Entry Points**：`go test ./...`（在本目录内执行）。
- **Dependencies**：仅 Go 标准库；自带 `go.mod`，因此不被仓库根模块的 `go test ./...` 收录。
- **Ownership**：框架（测试资产）。
- **Rules**：基线必须全绿；每个用例开始前重置到同一 commit；用例所需的失败态由固定 setup 变异引入并记录，不得改写基线；不在此目录写入 `.vibecoding/`。
- **Related**：[../../README.md](../../README.md)、[../../../docs/release/BEHAVIOR_ACCEPTANCE.md](../../../docs/release/BEHAVIOR_ACCEPTANCE.md)。