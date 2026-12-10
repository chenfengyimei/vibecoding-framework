<!-- 模板：DECISION.md — 技术决策记录（ADR 风格）。汇总到任务目录 DECISIONS.md；重大决策可单独成文件。 -->
# DECISION {{task_id}} — {{decision_id}} {{title}}

## 元数据
- Task ID: {{task_id}}
- 更新时间: {{updated_at}}（RFC3339 UTC）
- 当前状态: {{status}}（决策时任务状态）
- 相关分支: {{branch}}
- 相关 Commit: {{last_commit}}
- 相关测试结果: {{test_result}}（支撑决策的测试，未执行须标注）

## 背景
{{context}}（面临的问题与约束）

## 决策
{{decision}}（选择了什么）

## 备选方案
| 方案 | 优点 | 缺点 | 是否采纳 |
| --- | --- | --- | --- |
| {{option_1}} | {{pros_1}} | {{cons_1}} | {{adopted_1}} |

## 理由
{{rationale}}（为何采纳，含安全/依赖/兼容性考量）

## 影响
- 公共接口/数据库/迁移: {{impact}}
- 测试等级影响: {{test_level_impact}}
- 依赖新增与审批: {{dependency_approval}}

## 状态
{{decision_status}}（proposed / accepted / superseded）｜ 取代: {{supersedes}}

## 关联文档
- TASK.md ｜ PLAN.md ｜ CHECKPOINT.md ｜ REPORT.md