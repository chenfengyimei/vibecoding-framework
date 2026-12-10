# LONG_RUNNING_TASKS — 长程任务（S06）

## Purpose
定义任务持久化、13 状态机、检查点与会话恢复，对应 SPEC 第七章。保证任务中断后可由新会话/新 Agent/新设备接管。

## Scope
所有任务的 state/tasks/TASK-YYYYMMDD-NNN/ 生命周期；task.json 是唯一权威机器可读状态源，Markdown 记录详情。

## Mandatory Rules
- 任务目录含 task.json、TASK.md、PLAN.md、PROGRESS.md、CHECKPOINT.md、DECISIONS.md、VALIDATION.md、HANDOFF.md、REPORT.md（按等级动态创建，小修改不生成全部）。
- task.json 是唯一权威状态源；字段见 schemas/task.schema.json（schema_version/id/level/status/rev/owner/lease/owned_paths 等）。
- 不允许 Agent 随意修改 status；状态变化必须经 `vcf task transition` 校验，非法转换返回退出码 7；写入带 rev 乐观并发。
- owned_paths 是检查点提交白名单；检查点只暂存 `owned_paths ∩ 已修改`，禁止 `git add -A`。
- 租约过期不意味可直接抢占；接管者必须先做 heartbeat + 分支 tip 双重校验。

## 13 状态机
NEW、ANALYZING、PLANNED、READY、IN_PROGRESS、BLOCKED、VALIDATING、REVIEW、INTEGRATING、DONE、FAILED、CANCELLED、ARCHIVED。

## 状态转换条件
| 当前 | 目标 | 条件 |
| --- | --- | --- |
| NEW | ANALYZING | 任务已创建 |
| ANALYZING | PLANNED | 需求分析完成 |
| ANALYZING | BLOCKED | 缺少必要信息 |
| PLANNED | READY | 计划及验收标准完整 |
| READY | IN_PROGRESS | 执行环境准备完成 |
| IN_PROGRESS | VALIDATING | 本阶段开发完成 |
| VALIDATING | IN_PROGRESS | 测试失败需修复 |
| VALIDATING | REVIEW | 必要测试通过 |
| REVIEW | IN_PROGRESS | 审核要求修改 |
| REVIEW | INTEGRATING | 审核通过 |
| INTEGRATING | DONE | 集成和必要验证完成 |
| 任意活动状态 | BLOCKED | 环境/依赖/权限阻塞 |
| BLOCKED | 原活动状态 | 阻塞解除 |
| FAILED | IN_PROGRESS | 失败原因已分析并允许重试 |
| 任意未完成 | CANCELLED | 任务取消 |
| DONE | ARCHIVED | 任务归档 |

## Workflow
1. `vcf task new` → 按上表 `vcf task transition --to <STATE> --reason <...>`。
2. 检查点触发（阶段完成/进入下一阶段/结束会话/上下文压缩/交接/阻塞/重要 Git 集成前）→ `vcf task checkpoint`。
3. 租约：`vcf lease acquire/renew/release --id <TASK> --minutes <n>`。
4. 恢复：`vcf task resume --id <TASK>`；归档 `vcf task archive`；看板 `vcf task board`。

## Decision Rules
- 检查点内容：任务 ID/状态/阶段/已完成未完成/分支/最新 Commit/代码状态/测试情况/技术决策/已知问题/下一步。
- 接管前：双重校验原任务是否仍在执行；代码与检查点不一致以实际 Git 与文件为准并记录差异。
- 阻塞解除 → 回原活动状态；失败已分析且允许重试 → FAILED→IN_PROGRESS。

## Forbidden Operations
- 禁止绕过 `vcf task transition` 直接改 status；禁止无条件重规划/重扫/重跑已通过测试/忽略上次决策。
- 禁止检查点提交 owned_paths 之外的文件或使用 `-A`。
- 禁止未检查工作区就修改；禁止租约过期即抢占。

## Failure Handling
- 非法转换返回 7 → 按转换表修正路径，不强行写入。
- rev 冲突 → 重读最新 task.json 再合并，不覆盖。
- 恢复不一致 → 记录差异到 PROGRESS.md，必要时 BLOCKED。

## Verification
- `vcf validate task` 校验状态机、rev、owned_paths、lease。
- `vcf task show --id <TASK>` 核对 status_history 与 last_checkpoint。

## Related Documents
- [REQUIREMENTS.md](REQUIREMENTS.md)、[MULTI_AGENT.md](MULTI_AGENT.md)、[GIT_GOVERNANCE.md](GIT_GOVERNANCE.md)、[CONTEXT_MANAGEMENT.md](CONTEXT_MANAGEMENT.md)
- SPEC 第七章；schemas/task.schema.json、checkpoint.schema.json；templates/CHECKPOINT.md、HANDOFF.md