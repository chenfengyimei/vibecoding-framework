<!-- 模板：PROGRESS.md — 进度日志。追加式记录，不覆盖历史；与 task.json 的 completed_items/remaining_items 保持一致。 -->
# PROGRESS {{task_id}} — 进度

## 元数据
- Task ID: {{task_id}}
- 更新时间: {{updated_at}}（RFC3339 UTC）
- 当前状态: {{status}}
- 相关分支: {{branch}}
- 相关 Commit: {{last_commit}}
- 相关测试结果: {{test_result}}（详见 VALIDATION.md）

## 已完成
- [x] {{completed_item_1}}（commit {{commit_1}}）
- [x] {{completed_item_2}}

## 未完成
- [ ] {{remaining_item_1}}
- [ ] {{remaining_item_2}}

## 进度日志
| 时间(UTC) | 阶段 | 动作 | 结果 | Commit |
| --- | --- | --- | --- | --- |
| {{ts_1}} | {{phase_1}} | {{action_1}} | {{result_1}} | {{commit_1}} |

## 差异与备注
{{diff_notes}}（代码与检查点不一致时以实际 Git/文件为准并记录差异）

## 下一步
{{next_steps}}

## 关联文档
- TASK.md ｜ PLAN.md ｜ CHECKPOINT.md ｜ DECISIONS.md ｜ task.json