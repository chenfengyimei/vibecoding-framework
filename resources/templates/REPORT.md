<!-- 模板：REPORT.md — 交付报告。结构按 SPEC 第十三章十节。不得将未执行测试描述为通过，不得将未解决问题描述为已修复。未执行的 Push/Merge/测试必须明确说明。 -->
# REPORT {{task_id}} — {{title}}

## 元数据
- Task ID: {{task_id}}
- 更新时间: {{updated_at}}（RFC3339 UTC）
- 当前状态: {{status}}
- 等级: {{level}}（quick / standard / deep）
- 相关分支: {{branch}}
- 相关 Commit: {{last_commit}}
- 相关测试结果: {{test_result}}（汇总，详见 Testing Evidence）

## Task Summary
{{task_summary}}（目标、范围、最终结果概述）

## Implemented Changes
{{implemented_changes}}（实际实现的变更；含文档更新 Documentation）

## Modified Files
| 文件 | 变更类型 | 说明 |
| --- | --- | --- |
| {{file_1}} | {{change_type_1}} | {{note_1}} |

## Architecture Changes
{{architecture_changes}}（模块/边界/依赖方向/公共接口/数据模型/迁移变化；无则写“无”）

## Git Information
- 分支: {{branch}} ｜ 基础分支: {{base_branch}} ｜ 基础 Commit: {{base_commit}}
- Commit: {{commits}}（Conventional Commits 带 [TASK-ID]）
- Push: {{push_status}}（成功/失败/未执行；失败保留本地 Commit）
- Integration: {{integration_status}}（目标分支/方式/冲突处理；未执行须标注）

## Testing Evidence
- 等级: {{test_level}}（L0–L4）
- 命令: {{commands}}（来源 toolchains + TEST_MAP）
- 结果: {{results}}（通过/失败/跳过）
- 复用: {{reused}}（reused_from 可审计）
- 未执行项: {{not_executed}}（明确列出，不得标注为通过）
- 证据引用: {{evidence_refs}}（VALIDATION.md）

## Security Review
{{security_review}}（密钥/敏感文件/危险操作/不可信指令/依赖审批；安全底线未被放宽）

## Known Limitations
{{known_limitations}}（已知限制，不得描述为已修复）

## Remaining Risks
{{remaining_risks}}（剩余风险与未解决问题）

## Final Status
{{final_status}}（PASS / CONDITIONAL PASS / FAIL；CONDITIONAL 须记录风险可接受理由）

## 关联文档
- TASK.md ｜ PLAN.md ｜ VALIDATION.md ｜ REVIEW.md ｜ task.json
- 效率报告（Deep 任务）: Agent 数/工具调用/测试次数/重复测试/构建/耗时/阻塞/瓶颈