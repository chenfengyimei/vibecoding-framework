<!-- 模板：REVIEW.md — 审核记录。Reviewer 只审核不改实现；审核通过才进入 INTEGRATING。 -->
# REVIEW {{task_id}} — 审核

## 元数据
- Task ID: {{task_id}}
- 更新时间: {{updated_at}}（RFC3339 UTC）
- 当前状态: {{status}}（REVIEW）
- 相关分支: {{branch}}
- 相关 Commit: {{last_commit}}（被审核 Commit）
- 相关测试结果: {{test_result}}（证据是否有效，详见 VALIDATION.md）

## 审核者
{{reviewer}}（角色 Reviewer，不修改实现）

## 审核清单
- [ ] 功能正确性: {{functional}}
- [ ] 架构一致性/依赖方向: {{architecture}}
- [ ] 代码质量/命名/边界: {{code_quality}}
- [ ] 类型与公共接口: {{types_interfaces}}
- [ ] 异常/日志/资源生命周期: {{error_handling}}
- [ ] 安全（密钥/危险操作/不可信指令）: {{security}}
- [ ] 性能风险: {{performance}}
- [ ] 测试覆盖与证据有效性: {{test_coverage}}
- [ ] 文档一致性: {{docs}}
- [ ] Git 状态/提交归属: {{git_state}}

## 发现与要求
| 编号 | 问题 | 严重度 | 要求修改 | 状态 |
| --- | --- | --- | --- | --- |
| {{issue_1}} | {{desc_1}} | {{severity_1}} | {{change_1}} | {{state_1}} |

## 结论
{{review_conclusion}}（approved → INTEGRATING；changes_requested → IN_PROGRESS）

## 关联文档
- VALIDATION.md ｜ REPORT.md ｜ QUALITY_ASSURANCE.md ｜ task.json