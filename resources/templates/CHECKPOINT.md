<!-- 模板：CHECKPOINT.md — 检查点。触发：阶段完成/进入下一阶段/结束会话/上下文压缩/交接/阻塞/重要 Git 集成前。提交只暂存 owned_paths ∩ 已修改，禁止 -A。 -->
# CHECKPOINT {{task_id}} — {{checkpoint_id}}

## 元数据
- Task ID: {{task_id}}
- 更新时间: {{updated_at}}（RFC3339 UTC）
- 当前状态: {{status}}
- 相关分支: {{branch}}
- 相关 Commit: {{last_commit}}（最新 Commit）
- 相关测试结果: {{test_result}}（等级/通过/失败/复用）

## 阶段
{{phase}}

## 已完成 / 未完成
- 已完成: {{completed_items}}
- 未完成: {{remaining_items}}

## 代码状态
- 工作区: {{code_state}}（是否有未提交修改）
- 本次提交路径: {{committed_paths}}（必须是 owned_paths 子集）
- 与检查点一致性: {{consistency}}（不一致以实际 Git/文件为准并记录差异）

## 测试情况
{{test_summary}}（命令/结果/证据引用/reused_from，详见 VALIDATION.md）

## 技术决策
{{decisions}}（摘要，详见 DECISIONS.md）

## 已知问题
{{known_issues}}

## 下一步
{{next_steps}}

## 关联文档
- task.json（last_checkpoint）｜ PROGRESS.md ｜ HANDOFF.md ｜ VALIDATION.md