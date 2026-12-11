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
1. 规划分工 → 确认 owned_paths 互不相交（require_disjoint_paths，安全底线不可关闭）。
2. `vcf collab claim --task <TASK> --holder <agent>` 获取所有权与并行名额；名额上限 agents.max_parallel。
3. 各自独立 Worktree 开发 → 阶段检查点 → 必要测试。
4. 交接：`vcf task handoff --id <TASK>` 生成 HANDOFF.md 与结构化记录。
5. 集成：指定 Integrator 先 `vcf collab integrator --task <TASK>` 过门禁，再 `vcf git integrate --target <branch>`。
6. 收尾 `vcf collab release --task <TASK> --holder <agent>` 归还租约与名额。

## Decision Rules
- 是否并行：路径/接口/迁移是否重叠？重叠 → 顺序或协调，不无协调并行。
- 接管：租约过期 + heartbeat 停止 + 分支 tip 未前进 → 才可接管；否则等待或协调。
- Reviewer 只审核不改实现；Integrator 统一集成。

## 特殊情况处理
每种情况都有确定动作，不允许 Agent 临场自行决定：

| 情况 | 处理 |
| --- | --- |
| 任务没有分支 | `vcf git start --task <TASK>`；无任务分配时停止并请求分配 |
| 指定分支已存在 | 不覆盖、不重建、不切换到其他分支；确认归属后复用或请求协调 |
| Worktree 已被占用 | 停止；确认占用者与租约，等待或另建独立任务 |
| Agent 在错误分支 | 停止修改；先保存现场（检查点），再按分配切回正确分支 |
| 工作区有未提交修改 | 不覆盖、不 clean；优先独立 Worktree，或先归属确认再提交 |
| 两个任务改同一文件 | `vcf collab check --tasks A,B` 检出重叠 → 指定单一负责人、约定顺序与接口 |
| 远程分支领先本地 | `vcf git sync` 安全同步；不 force push |
| Agent 擅自创建了分支 | 记录到 PROGRESS.md；不删除他人分支，请求 Integrator 裁定 |
| 提交到了错误分支 | 不用 reset --hard；优先可审计 Revert 或 cherry-pick 到正确分支后 Revert |
| Agent 中途退出 | 保留现场；接管者先读 HANDOFF.md 与 CHECKPOINT.md |
| 任务被取消 | `vcf task transition --to CANCELLED --reason "..."`，必须记录原因 |
| 任务需要拆分 | 拆为独立子任务、子分支、子 Worktree；不为并行拆分高耦合代码 |
| 合并出现冲突 | 生成冲突报告（退出码 5），保留原分支，安全终止 Merge |
| 远程仓库不可访问 | 继续本地开发并报告；不无意义重试，不删本地分支 |
| 两台设备同时开发 | 各自独立本地仓库与 Worktree，通过远程任务分支交换；禁止同一任务分支双设备同时改 |
| 原 Agent 无法恢复上下文 | 以 task.json + CHECKPOINT + 实际 Git 为准重建；差异记入 PROGRESS.md |
| 并行名额占满 | 退出码 8；等待或串行，不绕过 CLI 直接并发 |

跨设备补充：禁止用云盘同步正在工作的 Worktree 作为代码同步机制；路径分隔符、文件名大小写、换行符与文件权限差异由 `.gitattributes` 与 CLI 统一处理，不手工改写。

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