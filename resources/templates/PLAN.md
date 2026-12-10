<!-- 模板：PLAN.md — 执行计划。复杂任务拆 Parent→Phase→Task；独立任务可并行，依赖任务顺序执行。 -->
# PLAN {{task_id}} — 执行计划

## 元数据
- Task ID: {{task_id}}
- 更新时间: {{updated_at}}（RFC3339 UTC）
- 当前状态: {{status}}
- 相关分支: {{branch}}
- 相关 Commit: {{last_commit}}
- 相关测试结果: {{test_result}}（计划阶段可标注“未执行”）

## 现有实现分析
{{current_impl}}（相关模块/地图，不重扫整个项目）

## 阶段与子任务
| Phase | 子任务 | 交付物 | 可验证完成条件 | 依赖 | 可并行 |
| --- | --- | --- | --- | --- | --- |
| {{phase_1}} | {{subtask_1}} | {{deliverable_1}} | {{done_condition_1}} | {{dep_1}} | {{parallel_1}} |

## 测试策略
- 影响分析: {{impact_analysis}}（行为/模块/公共接口/数据库/权限/并发/跨平台）
- 计划等级: {{test_level}}（L0–L4）
- 命令来源: toolchains + TEST_MAP（禁止假设统一命令）
- 复用策略: {{reuse_strategy}}（缓存键完全匹配才复用）

## Git 策略
- 基础分支: {{base_branch}} ｜ 任务分支: {{branch}}
- Worktree: {{worktree_policy}}（多任务/多 Agent 独立）
- 集成目标: {{target_branch}} ｜ Integrator: {{integrator}}

## 验收与风险
- 验收标准: {{acceptance_criteria}}
- 风险与回退: {{risks_and_fallback}}

## 关联文档
- TASK.md ｜ PROGRESS.md ｜ VALIDATION.md ｜ REPORT.md ｜ task.json