<!-- 模板：BLOCKER.md — 阻塞记录。任意活动状态可转 BLOCKED；解除后回原活动状态。无法确定安全性的操作必须停止并阻塞。 -->
# BLOCKER {{task_id}} — {{blocker_id}}

## 元数据
- Task ID: {{task_id}}
- 更新时间: {{updated_at}}（RFC3339 UTC）
- 当前状态: {{status}}（BLOCKED）
- 相关分支: {{branch}}
- 相关 Commit: {{last_commit}}
- 相关测试结果: {{test_result}}（阻塞前测试状态，未执行须标注）

## 阻塞类型
{{blocker_type}}（environment / dependency / permission / missing_info / conflict / undetermined_safety）

## 描述
{{description}}（具体阻塞现象与触发条件）

## 影响
- 受阻阶段/子任务: {{blocked_phase}}
- 原活动状态: {{previous_status}}（解除后回此状态）
- 关联依赖: {{dependencies}}

## 解除条件
{{resolution_conditions}}（需要什么信息/授权/修复才能解除）

## 已尝试
{{attempted}}（已做的诊断与一次重试，禁止无限重试）

## 状态
{{blocker_status}}（open / resolved）｜ 解除时间: {{resolved_at}}

## 关联文档
- PROGRESS.md ｜ CHECKPOINT.md ｜ HANDOFF.md ｜ task.json(blockers[])