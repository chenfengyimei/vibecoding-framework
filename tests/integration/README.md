# tests/integration/

- **Purpose**：里程碑集成验收，在真实临时项目与本地 bare 仓库上断言端到端行为。
- **Responsibilities**：A01–A08 初始化、G01–G12 Git 治理、L01–L10 长程任务、U01–U07 升级回滚与备份保留、九栈 examples 识别与导航。
- **Structure**：init_test.go、scan_test.go、task_test.go、git_test.go、upgrade_test.go、examples_test.go。
- **Entry Points**：`go test ./tests/integration/ -count=1`。
- **Dependencies**：`internal/*` 各系统包、`resources`、`examples/`；需要本机 git。
- **Ownership**：框架。
- **Rules**：只用 `t.TempDir()` 与本地 bare 仓库，绝不触碰真实项目；用 `t.Setenv` 设进程级 git 身份，保证在 `GIT_CONFIG_GLOBAL/SYSTEM=/dev/null` 下可通过；不跳过测试、不放宽断言换取通过；断言必须针对真实风险而非同义反复。
- **Related**：[../README.md](../README.md)、[../../docs/release/GATE_MATRIX.md](../../docs/release/GATE_MATRIX.md)、[../../docs/specification/SPEC.md](../../docs/specification/SPEC.md) 第十八章。