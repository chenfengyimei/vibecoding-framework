# tests/

- **Purpose**：框架自身测试。
- **Responsibilities**：单元、集成、端到端、验收、行为、兼容性、安全、基准与样本。
- **Structure**：integration/ e2e/ acceptance/ behavior/ compatibility/ security/ benchmark/ fixtures/。
- **Entry Points**：`go test ./...`。
- **Dependencies**：internal 各包与 resources。
- **Ownership**：框架。
- **Rules**：集成测试用临时目录与本地 bare 仓库，不触碰真实项目；不跳过测试、不放宽断言。
- **Related**：[../CONTRIBUTING.md](../CONTRIBUTING.md)、[../docs/specification/SPEC.md](../docs/specification/SPEC.md)。

当前已实现：integration/init_test.go（A01–A04 与安全底线）。其余随里程碑补充。
