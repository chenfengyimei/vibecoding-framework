# MULTI_AGENT — 多 Agent 协作（S07）

## Purpose
定义角色分工、并行隔离、任务锁、交接与集成规则，对应 SPEC 第十章。一个 Agent 可多角色，不要求五个 Agent。

## Scope
多 Agent/多 Worktree 并行、任务所有权协调、跨设备交接与 Integrator 集成。

## Mandatory Rules
- 角色：Planner、Implementer、Reviewer、Tester、Integrator。
- 可并行：不同模块/独立功能/低依赖测试文档/不同平台适配。
- 不应并行：同文件、无统一设计的同公共接口、同数据库迁移、同时集成同目标分支。
- 任务锁：每任务唯一所有者，记录 Task ID/Agent/设备/Worktree/分支/更新时间/租约到期。同设备用 Git common directory 下本地锁；跨设备用远程任务分支与提交状态协调。
- 租约过期不意味可直接抢占；接管者必须先检查原任务是否仍在执行（heartbeat + 分支 tip 双重校验）。
- 交接先保存检查点再 Commit 与必要 Push；HANDOFF.md 含原/接管 Agent、目标、进度、分支、Commit、已改文件、已完成测试、未解决问题、下一步。
- Worktree 内只提交源码归属路径（`vcf git commit --paths <src dirs>`）；`.vibecoding/` 状态由主工作区统一提交。双方都改同一 task.json 会在集成时冲突。
- 创建 Worktree 前先把任务状态提交到基础分支，否则 Worktree 内没有 task.json，任务感知命令不可用。

## Workflow
1. 规划分工 → 确认 owned_paths 互不相交（require_disjoint_paths）。
2. `vcf lease acquire --id <TASK>` 获取所有权；并行 Agent ≤ 2。
3. 各自独立 Worktree 开发 → 阶段检查点 → 必要测试。
4. 交接：`vcf task handoff --id <TASK>` 生成 HANDOFF.md 与结构化记录。
5. 集成：指定 Integrator 执行 `vcf git integrate --target <branch>`。

## Decision Rules
- 是否并行：路径/接口/迁移是否重叠？重叠 → 顺序或协调，不无协调并行。
- 接管：租约过期 + heartbeat 停止 + 分支 tip 未前进 → 才可接管；否则等待或协调。
- Reviewer 只审核不改实现；Integrator 统一集成。

## Forbidden Operations
- 禁止同文件无协调并行、同时集成同目标分支。
- 禁止 Integrator 忽略依赖、覆盖他分支、跳过冲突分析、集成未审核代码、证据失效后仍称通过。
- 禁止租约过期即抢占；禁止多 Agent 同版本重复测试。

## Failure Handling
- 锁冲突返回退出码 8 → 协调所有权或等待，不强行抢占。
- 交接不一致 → 以实际 Git/文件为准记录差异，必要时 BLOCKED。
- 集成冲突 → 生成报告返回 5，保留原分支（见 GIT_GOVERNANCE）。

## Verification
- `vcf lease` 状态与 `vcf task board` 核对唯一所有者。
- `vcf validate task` 检查 owned_paths 互斥与交接证据。

## Related Documents
- [LONG_RUNNING_TASKS.md](LONG_RUNNING_TASKS.md)、[GIT_GOVERNANCE.md](GIT_GOVERNANCE.md)、[TOOL_EFFICIENCY.md](TOOL_EFFICIENCY.md)、[TESTING_GOVERNANCE.md](TESTING_GOVERNANCE.md)
- SPEC 第十章；schemas/handoff.schema.json；templates/HANDOFF.md、REVIEW.md