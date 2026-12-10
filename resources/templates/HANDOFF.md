<!-- 模板：HANDOFF.md — 任务交接。交接先保存检查点再 Commit 与必要 Push。接管者先做 heartbeat + 分支 tip 双重校验。 -->
# HANDOFF {{task_id}} — 交接

## 元数据
- Task ID: {{task_id}}
- 更新时间: {{updated_at}}（RFC3339 UTC）
- 当前状态: {{status}}
- 相关分支: {{branch}}
- 相关 Commit: {{last_commit}}
- 相关测试结果: {{test_result}}（已完成测试，详见 VALIDATION.md）

## 交接双方
- 原 Agent: {{from_agent}}（设备 {{from_machine}} / Worktree {{from_worktree}}）
- 接管 Agent: {{to_agent}}（设备 {{to_machine}} / Worktree {{to_worktree}}）
- 租约: holder {{lease_holder}} ｜ expires_at {{lease_expires}}

## 目标与进度
- 目标: {{goal}}
- 阶段: {{phase}}
- 已完成: {{completed_items}}
- 未完成: {{remaining_items}}

## 代码与 Git
- 已改文件: {{modified_files}}
- 基础 Commit: {{base_commit}} ｜ 最新 Commit: {{last_commit}}
- 检查点引用: {{checkpoint_ref}}

## 已完成测试
| 等级 | 命令 | 结果 | 证据引用 |
| --- | --- | --- | --- |
| {{level_1}} | {{command_1}} | {{result_1}} | {{evidence_1}} |

## 未解决问题
{{unresolved_issues}}

## 下一步
{{next_steps}}

## 接管校验
- [ ] heartbeat 已停止 / 分支 tip 未前进（双重校验通过才接管）
- [ ] 代码与检查点一致性已核对，差异已记录

## 关联文档
- CHECKPOINT.md ｜ PROGRESS.md ｜ task.json ｜ schemas/handoff.schema.json