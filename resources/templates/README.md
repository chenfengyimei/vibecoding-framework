# templates/ — 文档模板

## Purpose
存放任务生命周期文档模板（中文），对应 SPEC 第四章 4.3。由 `vcf init` 物化到 `.vibecoding/templates/`，供 Agent/CLI 按等级动态填充。

## Responsibilities
- 提供 TASK/PLAN/PROGRESS/CHECKPOINT/HANDOFF/DECISION/VALIDATION/REVIEW/BLOCKER/REPORT 十类模板。
- 每个模板含统一占位字段：Task ID、更新时间、当前状态、相关分支、相关 Commit、相关测试结果。
- REPORT.md 按 SPEC 第十三章十节结构。
- 任务目录按 Quick/Standard/Deep 三级动态创建，不要求小修改生成全部文件。

## Structure
```
templates/
├─ README.md       本导航（八要素）
├─ TASK.md         任务概述
├─ PLAN.md         执行计划（Parent→Phase→Task）
├─ PROGRESS.md     进度日志
├─ CHECKPOINT.md   检查点（只提交 owned_paths）
├─ HANDOFF.md      任务交接
├─ DECISION.md     技术决策（ADR 风格）
├─ VALIDATION.md   测试证据（缓存键/reused_from）
├─ REVIEW.md       审核记录
├─ BLOCKER.md      阻塞记录
└─ REPORT.md       交付报告（SPEC 第十三章十节）
```

## Entry Points
- 新建任务从 [TASK.md](TASK.md) 与 [PLAN.md](PLAN.md) 开始；交付用 [REPORT.md](REPORT.md)。
- 占位符 `{{...}}` 由 Agent 或 `vcf task`/`vcf test` 填充；task.json 为唯一权威状态源。

## Dependencies
- 与 schemas/（task/checkpoint/test-result/handoff）字段对齐。
- 受 core/ 规则约束（LONG_RUNNING_TASKS/TESTING_GOVERNANCE/QUALITY_ASSURANCE）。

## Ownership
框架所有（framework-owned），提交 Git，随升级更新。填充后的实例属用户/Agent（state/），不覆盖。

## Rules
- 所有模板必须含六个占位字段：Task ID、更新时间、当前状态、相关分支、相关 Commit、相关测试结果。
- 不得将未执行测试描述为通过，不得将未解决问题描述为已修复。
- 模板以中文为主；占位符与 JSON 字段名用英文。
- 小修改不强制生成全部文件，按等级动态创建。

## Related
- [../README.md](../README.md)、[../core/README.md](../core/README.md)、[../schemas/README.md](../schemas/README.md)
- SPEC 第四/七/九/十三章；docs/architecture/FILE_OWNERSHIP.md