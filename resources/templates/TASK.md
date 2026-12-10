<!-- 模板：TASK.md — 任务概述。按等级动态创建，Quick 可只保留必要字段。占位符 {{...}} 由 Agent/CLI 填充。 -->
# TASK {{task_id}} — {{title}}

## 元数据
- Task ID: {{task_id}}
- 更新时间: {{updated_at}}（RFC3339 UTC）
- 当前状态: {{status}}（13 状态机之一，经 vcf task transition 变更）
- 相关分支: {{branch}}（vcf/<task-id>-<slug>）
- 相关 Commit: {{last_commit}}
- 相关测试结果: {{test_result}}（等级/命令/结果/是否复用，详见 VALIDATION.md）

## 目标
{{goal}}（一句话说明要达成什么）

## 等级与范围
- 等级: {{level}}（quick / standard / deep）
- 测试等级: {{test_level}}（L0–L4，L4 不作普通任务默认）
- 范围: {{scope}}
- owned_paths: {{owned_paths}}（检查点提交白名单）

## 验收标准
- [ ] {{acceptance_criterion_1}}（可验证完成条件）
- [ ] {{acceptance_criterion_2}}

## 依赖与风险
- 依赖任务: {{dependencies}}
- 公共接口/数据库/迁移影响: {{interface_db_impact}}
- 已知风险: {{risks}}

## 关联文档
- 计划: PLAN.md ｜ 进度: PROGRESS.md ｜ 检查点: CHECKPOINT.md
- 决策: DECISIONS.md ｜ 验证: VALIDATION.md ｜ 交接: HANDOFF.md ｜ 报告: REPORT.md
- 权威状态: task.json（唯一机器可读状态源）