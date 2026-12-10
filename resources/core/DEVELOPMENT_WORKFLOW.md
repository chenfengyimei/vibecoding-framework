# DEVELOPMENT_WORKFLOW — 统一开发工作流

## Purpose
定义 Agent 从会话启动到交付的统一执行协议，对应 SPEC 第二十章。串联九大系统，保证流程可恢复、可验证。

## Scope
所有任务的端到端流程；模式 A 用 CLI 编排，模式 B 按规则手工执行同等步骤并声明降级。

## Mandatory Rules
- 会话启动：读 AGENTS.md → VCF 入口 → 项目状态 → 未完成任务 → 恢复或新建。
- 新任务：理解需求 → 分析项目 → 定级 → 验收标准 → 创建状态 → Git 策略 → 开发 → 必要测试 → 审核 → 集成 → 更新文档状态 → 交付。
- 按任务测试，不按每次文件修改测试；完成相关修改后整体 Diff 审查再定级测试。
- 关键状态持久化到 task.json 与检查点；同一任务不得有未经协调的多个执行者。
- 交付格式必须含：Task ID/Status/Level、Implemented、Modified Files、Git(Branch/Commit/Push/Integration)、Testing(Level/Commands/Results/Reused)、Documentation、Remaining Issues、Known Risks、Final Status。

## Workflow
1. `vcf doctor`/`vcf status` 确认环境与未完成任务。
2. `vcf task new` → `vcf task transition --to READY` → `vcf git start` 准备分支/Worktree。
3. 开发 → 阶段检查点 `vcf task checkpoint` → `vcf test plan`/`vcf test run`。
4. 审核 `vcf task transition --to REVIEW` → 集成 `vcf git integrate` → `--to DONE`。
5. 更新地图/文档状态 → 按交付格式输出 REPORT.md。

## Decision Rules
- 恢复优先：存在未完成任务先 `vcf task resume`，不无条件重规划/重扫/重跑已通过测试。
- 测试等级按影响分析（见 TESTING_GOVERNANCE），L4 不作普通任务默认。
- 无法确定安全性 → BLOCKED，不猜测执行。

## Forbidden Operations
- 禁止每改一个变量/函数/文件就测试，或开发完再全量。
- 禁止把未执行的 Push/Merge/测试描述为已完成。
- 禁止忽略上次决策或未检查工作区就修改。

## Failure Handling
- CLI 失败按错误码处理，不无限重试；保留现场与报告。
- 流程中断 → 检查点持久化，新会话按恢复顺序接管。

## Verification
- `vcf validate task`/`vcf validate all` 核对状态与证据。
- 交付报告逐项核对：未执行项是否明确标注。

## Related Documents
- [REQUIREMENTS.md](REQUIREMENTS.md)、[GIT_GOVERNANCE.md](GIT_GOVERNANCE.md)、[TESTING_GOVERNANCE.md](TESTING_GOVERNANCE.md)、[LONG_RUNNING_TASKS.md](LONG_RUNNING_TASKS.md)、[QUALITY_ASSURANCE.md](QUALITY_ASSURANCE.md)
- SPEC 第二十章；templates/REPORT.md；[CLI.md](../../../docs/cli/CLI.md)