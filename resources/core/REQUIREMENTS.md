# REQUIREMENTS — 需求与规划（S02）

## Purpose
定义任务分级、需求分析、拆解与验收标准规则，对应 SPEC 第六章。Agent 自动判级，用户无需指定等级。

## Scope
所有新任务的需求理解、范围确定、依赖风险识别与 Parent→Phase→Task 拆解。

## Mandatory Rules
- 三级任务：Quick（小修改）、Standard（多文件功能）、Deep（架构/跨模块/长期）。
- 每个任务必须：理解目标、分析现有实现、确定范围、识别依赖风险、判断公共接口/数据库/迁移、确定测试等级、制定验收标准。
- 复杂任务拆为 Parent→Phase→Task；子任务有明确交付物与可验证完成条件。
- 独立任务可并行，依赖任务顺序执行；不为并行人为拆分高耦合代码。
- 验收标准写入 task.json 的 acceptance_criteria[]，必须可验证。

## Workflow
1. 理解需求 → 分析项目（读相关地图，不重扫）→ `vcf task new --level <quick|standard|deep>`。
2. 确定范围与 owned_paths、依赖 dependencies[]、测试等级 test_level。
3. 制定验收标准 → `vcf task transition --to PLANNED` → 计划完整后 `--to READY`。
4. 复杂任务在 PLAN.md 记录 Phase 与子任务交付物。

## Decision Rules
- 判级：注释/文档/纯格式或单点小改 → Quick；多文件功能 → Standard；架构/公共接口/数据库/跨模块/长期 → Deep。
- 是否拆解：高耦合不拆；可独立交付且低依赖才拆为并行子任务。
- 缺少必要信息 → `vcf task transition --to BLOCKED`，不猜测需求。

## Forbidden Operations
- 禁止要求用户手动指定等级或为小修改生成全部任务文件。
- 禁止为追求并行而拆分高耦合代码。
- 禁止无验收标准就进入 READY。

## Failure Handling
- 需求分析受阻 → BLOCKED 并在 BLOCKER.md 记录缺项与解除条件。
- 计划不完整 → 停留 ANALYZING/PLANNED，补齐后再转换。

## Verification
- `vcf validate task` 检查 level/status/acceptance_criteria/owned_paths 完整。
- `vcf task show --id <TASK>` 核对状态转换合法（非法返回 7）。

## Related Documents
- [LONG_RUNNING_TASKS.md](LONG_RUNNING_TASKS.md)、[DEVELOPMENT_WORKFLOW.md](DEVELOPMENT_WORKFLOW.md)、[TESTING_GOVERNANCE.md](TESTING_GOVERNANCE.md)、[MULTI_AGENT.md](MULTI_AGENT.md)
- SPEC 第六章；schemas/task.schema.json；templates/PLAN.md、TASK.md