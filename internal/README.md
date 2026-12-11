# internal/

- **Purpose**：框架核心实现，按九大系统划分。
- **Responsibilities**：CLI 分发、初始化、配置、工作区、项目理解、规划、工程规范、Git 治理、测试、任务、协作、效率、质量、安全、检查点、持久化、升级、验证、平台适配。
- **Structure**：cli/bootstrap/config/workspace/intelligence/planning/engineering/git/testing/task/collaboration/efficiency/quality/security/checkpoint/persistence/update/validation/acceptance/platform/version。
- **Entry Points**：internal/cli.Run。
- **Dependencies**：纯 Go 标准库；包间依赖见 docs/architecture/DEPENDENCY_GRAPH.md。
- **Ownership**：框架。
- **Rules**：只为实际功能建包，不建空壳；git 是唯一 Git 出口，task 是唯一 task.json 写入口，persistence 是唯一持久化原语，version 是 CLI/规则版本号唯一来源；支撑包（platform/persistence/security/version）不反向依赖系统包；聚合层（validation/acceptance/quality）只读判定，不被系统包依赖。
- **Related**：[docs/architecture/MODULE_BOUNDARIES.md](../docs/architecture/MODULE_BOUNDARIES.md)。

当前已实现：cli、platform、persistence、security、version、config、workspace、git（探测+底层+guard+hooks）、gitgov、bootstrap、intelligence、task、testing、collaboration、efficiency、quality、validation、update、acceptance。其余包随里程碑创建。

`version` 只含两个常量与一致性测试：`VERSION` 文件、`version.CLI`、`version.Rules` 必须相等。发版时三处同步，避免二进制自报版本与规则包版本漂移。

`efficiency` 承担两件事：一是把工程动作追加到 `runtime/logs/events.jsonl` 并聚合为 SPEC §11 效率报告；二是提供跨进程资源闸门（编号槽位用于重型测试/构建，具名名额用于并行 Agent），使 `testing.max_parallel_tests`、`efficiency.max_parallel_builds`、`agents.max_parallel` 真正生效而非声明。名额靠 TTL 过期回收，进程崩溃不会永久占用。

`quality` 是终局质量审计的权威状态与判定层：缺陷按 P0–P3 登记，验收项必须带证据，`Evaluate()` 由数据推导 PASS / CONDITIONAL PASS / FAIL。声称已修复但回归未通过不算闭环，P0/P1 不接受风险豁免——这是"不得用文档完成度代替功能完成度"的机器化。

**配置必须被读取**：新增配置键时，必须同时落地读取方与"改配置→行为改变"的测试。只校验不消费的键是假契约，比不提供更误导。
