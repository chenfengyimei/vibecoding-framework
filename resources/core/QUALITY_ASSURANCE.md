# QUALITY_ASSURANCE — 质量与验收（S09）

## Purpose
定义交付前质量审核、REPORT.md 结构与发布门禁，对应 SPEC 第十三章质量部分与第十九章。不得用文档完成度代替功能完成度。

## Scope
所有任务交付前审核、验收报告生成与里程碑/发布门禁判定。

## Mandatory Rules
- 交付前质量审核覆盖：功能正确性、架构一致性、代码质量、类型接口、异常、安全、性能风险、测试覆盖、文档一致性、Git 状态、任务状态。
- REPORT.md 必含十节：Task Summary、Implemented Changes、Modified Files、Architecture Changes、Git Information、Testing Evidence、Security Review、Known Limitations、Remaining Risks、Final Status。
- 不得将未执行测试描述为通过，不得将未解决问题描述为已修复。
- 自动化验收（`vcf acceptance`）与 Agent 行为验收分离；自动化通过不等于行为验收通过。
- 门禁按模式区分：模式 A 机器判定；模式 B 降级判定并显式声明放弃项，禁止宣称与 A 等价。

## Workflow
1. 开发完成 → 整体 Diff 审查 → 必要测试（见 TESTING_GOVERNANCE）。
2. `vcf validate all` 核对配置/任务/文档/仓库一致性。
3. 逐项质量审核 → 生成 REPORT.md（十节齐全）。
4. 发布前 `vcf acceptance --suite <...>`；行为验收用固定 prompt+fixture+证据包人工判定。

## Decision Rules
- 最终状态：PASS（全部必须门禁通过）/ CONDITIONAL PASS（明确记录、风险可接受）/ FAIL（核心或安全门禁未过）。
- 模式 B：规则存在+自检、人工 git 证据、无缓存、依赖 CHECKPOINT 自述、无锁、声明未验证、人工 diff、仅规则禁止。
- 证据失效 → 不得仍称通过；需重测或标注未验证。

## Forbidden Operations
- 禁止把未执行测试/未解决问题描述为通过/已修复。
- 禁止用文档齐全宣布功能完成。
- 禁止模式 B 宣称与模式 A 等价。

## Failure Handling
- 审核发现问题 → 回 IN_PROGRESS 修复（`vcf task transition`），不直接 DONE。
- 门禁未过 → 记录 FAIL/CONDITIONAL PASS 与风险，不静默放行。
- 验证失败返回 9 → 按输出针对性修复。

## Verification
- `vcf validate all` 与 `vcf acceptance` 结果核对。
- REPORT.md 十节齐全；Testing Evidence 含 reused_from；未执行项明确标注。

## Related Documents
- [TESTING_GOVERNANCE.md](TESTING_GOVERNANCE.md)、[SECURITY.md](SECURITY.md)、[DEVELOPMENT_WORKFLOW.md](DEVELOPMENT_WORKFLOW.md)、[GIT_GOVERNANCE.md](GIT_GOVERNANCE.md)
- SPEC 第十三/十八/十九章；templates/REPORT.md、VALIDATION.md、REVIEW.md