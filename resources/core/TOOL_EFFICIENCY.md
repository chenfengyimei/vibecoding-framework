# TOOL_EFFICIENCY — 工具与资源效率（S08）

## Purpose
定义工具调用与资源并发优化规则，对应 SPEC 第十一章。目的是识别无效工作，而非限制 Token。

## Scope
所有 Agent 的工具调用、读写批处理、依赖/构建/测试调度与 Deep 任务效率报告。

## Mandatory Rules
- 禁止重复只读命令、反复搜同文件、每改重扫、重复装依赖/构建、生成无价值报告、多 Agent 重复分析。
- 鼓励批量读写、组合命令、用地图/增量 Diff/已有结果/检查点。
- 资源并发默认：并行 Agent ≤ 2、重型测试 1、重型构建 1、避免 E2E 并发、同任务 1 主执行者；可由 project.json 调整（只能收紧安全相关项）。
- 上限由 CLI 跨进程强制，不只是约定：`agents.max_parallel` 在 `vcf collab claim` 时占名额，`testing.max_parallel_tests` 在 `vcf test run` 时占槽位。占满时返回退出码 8，应等待或串行，不得绕过 CLI 直接并发跑重型命令。
- `testing.max_retries_same_command` 限制同一代码+命令的重复失败次数；超限返回 9，必须改变排查方法而不是继续重试。
- 不得为并行导致资源严重竞争。
- Deep 任务记录效率报告：Agent 数、工具调用、测试次数、重复测试、构建、耗时、阻塞、瓶颈。

## Workflow
1. 优先用 PROJECT_INDEX/地图定位，不重读整个项目。
2. 批量读写与组合命令；复用 `vcf test` 缓存结果（见 TESTING_GOVERNANCE）。
3. 重型构建/测试串行调度（max_parallel_builds=1、max_parallel_tests=1）。
4. Deep 任务收尾执行 `vcf efficiency report --task <TASK> --write`，把真实计数附到 REPORT.md。
5. 怀疑资源竞争时用 `vcf efficiency resources` 查看当前名额与槽位占用。

## 效率数据来源
计数来自 `runtime/logs/events.jsonl` 的真实事件，不是估算：

| 指标 | 来源 |
| --- | --- |
| 工具调用 | 每次 CLI 调用（钩子自动触发不计入） |
| 测试执行 / 复用 | `vcf test run` 的真实执行与缓存命中 |
| 重复测试 | 同一命令被真实执行多次；缓存命中不计为重复 |
| 构建 | 构建事件 |
| 提交 / 推送 / 扫描 | 对应 CLI 操作 |
| 阻塞耗时 | BLOCKED 进入与解除的时间差；未解除按当前时间计 |
| Agent 数 | 事件中的持有者去重 |

瓶颈由数据推导：`repeated_tests`、`repeated_builds`、`testing_dominates`、`blocked_waiting`。

## Decision Rules
- 是否重复调用：已有有效结果/地图/检查点 → 复用，不重复只读或重扫。
- 是否并行：路径互斥且资源不竞争才并行；否则串行。
- 是否扩大上下文：必要时才扩大（见 CONTEXT_MANAGEMENT）。

## Forbidden Operations
- 禁止每改重扫、重复装依赖/构建、多 Agent 同版本重复测试。
- 禁止为省时跳过必要验证或生成无价值报告。
- 禁止超出并发上限导致资源严重竞争。

## Failure Handling
- 缓存失效 → 按缓存键重测，不盲目复用。
- 资源竞争/超时 → 降并发、串行重试一次，记录瓶颈。

## Verification
- `vcf efficiency resources` 核对生效上限（agents.max_parallel、efficiency.max_parallel_builds、testing.max_parallel_tests）与当前占用。
- `vcf efficiency report --task <TASK>` 识别重复测试与无效工作；Deep 任务必须附到 REPORT.md。

## Related Documents
- [CONTEXT_MANAGEMENT.md](CONTEXT_MANAGEMENT.md)、[TESTING_GOVERNANCE.md](TESTING_GOVERNANCE.md)、[MULTI_AGENT.md](MULTI_AGENT.md)、[PROJECT_INTELLIGENCE.md](PROJECT_INTELLIGENCE.md)
- SPEC 第十一章；config/default.json(agents/efficiency/testing)