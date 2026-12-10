# internal/

- **Purpose**：框架核心实现，按九大系统划分。
- **Responsibilities**：CLI 分发、初始化、配置、工作区、项目理解、规划、工程规范、Git 治理、测试、任务、协作、效率、质量、安全、检查点、持久化、升级、验证、平台适配。
- **Structure**：cli/bootstrap/config/workspace/intelligence/planning/engineering/git/testing/task/collaboration/efficiency/quality/security/checkpoint/persistence/update/validation/acceptance/platform/version。
- **Entry Points**：internal/cli.Run。
- **Dependencies**：纯 Go 标准库；包间依赖见 docs/architecture/DEPENDENCY_GRAPH.md。
- **Ownership**：框架。
- **Rules**：只为实际功能建包，不建空壳；git 是唯一 Git 出口，task 是唯一 task.json 写入口，persistence 是唯一持久化原语，version 是 CLI/规则版本号唯一来源；支撑包（platform/persistence/security/version）不反向依赖系统包；聚合层（validation/acceptance/quality）只读判定，不被系统包依赖。
- **Related**：[docs/architecture/MODULE_BOUNDARIES.md](../docs/architecture/MODULE_BOUNDARIES.md)。

当前已实现：cli、platform、persistence、security、version、config、workspace、git（探测+底层+guard）、gitgov、bootstrap、intelligence、task、testing、collaboration、validation、update、acceptance（M0–M8）。其余包随里程碑创建。

`version` 只含两个常量与一致性测试：`VERSION` 文件、`version.CLI`、`version.Rules` 必须相等。发版时三处同步，避免二进制自报版本与规则包版本漂移。
