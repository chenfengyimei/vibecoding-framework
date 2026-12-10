# CONTEXT_MANAGEMENT — 上下文管理

## Purpose
定义上下文加载顺序与压缩/恢复规则，对应 SPEC 第十一章上下文部分与第七章 7.6。避免每次重读整个项目。

## Scope
会话启动、任务执行中的上下文加载、上下文压缩与跨会话恢复。

## Mandatory Rules
- 加载顺序：AGENTS.md → VCF README → 当前任务 → 相关地图 → 涉及模块 → 直接依赖；必要时才扩大。
- 不每次重读整个项目；优先用地图/增量 Diff/已有结果/检查点。
- 上下文压缩前必须保存检查点（`vcf task checkpoint`），保证可恢复。
- 新会话恢复顺序：AGENTS.md → 框架版本 → Git 分支 → 未完成任务 → task.json → CHECKPOINT → PROGRESS → 核对代码与 Commit → 未提交修改 → 已执行测试 → 恢复状态。
- 代码与检查点不一致时以实际 Git 与文件为准并记录差异。

## Workflow
1. 启动按加载顺序读取最小必要上下文。
2. 执行中只加载涉及模块与直接依赖，不无关扩大。
3. 压缩/结束会话/交接前 → `vcf task checkpoint` 持久化。
4. 新会话 → `vcf task resume --id <TASK>` 按恢复顺序接管。

## Decision Rules
- 是否扩大上下文：当前地图/模块不足以判断 → 才扩大到直接依赖；仍不足 → 增量扫描。
- 是否重扫：普通变量修改不重扫；结构变化才增量更新（见 PROJECT_INTELLIGENCE）。
- 恢复 vs 新建：存在未完成任务优先恢复，不无条件重规划。

## Forbidden Operations
- 禁止无条件重规划/重扫/重跑已通过测试/忽略上次决策。
- 禁止未检查工作区就修改代码。
- 禁止压缩前不保存检查点导致状态丢失。

## Failure Handling
- 恢复不一致 → 记录差异到 PROGRESS.md，以实际 Git/文件为准，必要时 BLOCKED。
- 上下文不足 → 按加载顺序逐步扩大，不一次性注入全部规则。

## Verification
- `vcf task show`/`vcf validate task` 核对 last_checkpoint 与恢复状态。
- 抽查：是否复用了已有测试证据而非重跑。

## Related Documents
- [BOOTSTRAP.md](BOOTSTRAP.md)、[LONG_RUNNING_TASKS.md](LONG_RUNNING_TASKS.md)、[TOOL_EFFICIENCY.md](TOOL_EFFICIENCY.md)、[PROJECT_INTELLIGENCE.md](PROJECT_INTELLIGENCE.md)
- SPEC 第七/十一章；templates/CHECKPOINT.md、PROGRESS.md