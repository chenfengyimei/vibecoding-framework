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

## 终局质量审计
项目收尾或发布前执行 `vcf audit`，状态存 `state/audits/<AUDIT-ID>/audit.json`（唯一权威源）。

流程：

1. `vcf audit new --title "..." --scope "..."` 建立审计，验收清单初始全部 `not_run`。
2. 摸底与功能清单：`vcf audit feature --id <A> --feature "F001 用户管理"`。先理解架构再测，文档与代码不一致时以代码为准并登记为缺陷。
3. 分层测试并逐项取证：`vcf audit check --id <A> --check C01 --status pass --evidence "<位置>"`。
   - `pass` 必须带证据；`not_run`/`na` 必须带原因。缺证据或缺原因会被拒绝。
4. 登记缺陷：`vcf audit defect --id <A> --severity P1 --title "..." --module ... --location ... --repro ... --cause ...`。
5. 修复后回归：`vcf audit defect --id <A> --bug BUG-001 --status fixed --regression pass`。
6. **三轮不同视角的主动挖掘**，不能只重复跑已有测试：
   - `vcf audit round --id <A> --focus "功能与业务逻辑" --findings "..."`
   - `vcf audit round --id <A> --focus "代码与系统逻辑" --findings "..."`
   - `vcf audit round --id <A> --focus "攻击者与极端用户" --findings "..."`
   - 同一视角重复提交会被拒绝，不计新一轮。
7. `vcf audit report --id <A>` 生成六份交付物并给出结论。

## 缺陷分级
| 等级 | 含义 | 处理要求 |
| --- | --- | --- |
| P0 | 数据丢失、严重安全漏洞、核心无法启动 | 阻止发布，不接受风险豁免 |
| P1 | 核心功能不可用、关键数据错误、权限失效 | 必须修复且回归通过 |
| P2 | 非核心异常、特定条件错误、部分性能/兼容问题 | 尽可能修复；否则明确记录并接受风险 |
| P3 | 视觉细节、文案、轻微优化空间 | 纳入收尾清单 |

## 结论判定（机器推导，不可声明）
`vcf audit status` 与报告中的结论由数据算出：

- **FAIL**：存在未闭环 P0/P1，或任一验收项 `fail`。退出码 9。
- **CONDITIONAL PASS**：无阻塞项，但存在未闭环 P2/P3、已接受风险、`not_run` 验收项，或挖掘不足三轮。必须列出全部限制条件。
- **PASS**：全部验收项 `pass`/`na` 且有证据、无未闭环缺陷、三轮挖掘齐备。

关键约束：**声称 `fixed` 但 `regression` 不是 `pass`，不算闭环**。P0/P1 不能通过 `accepted` 豁免。未发现缺陷不等于没有问题——挖掘轮次不足时结论自动降级。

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
- 终局审计以 `vcf audit status` 的机器结论为准；六份交付物中未记录的内容显式标注"未记录"，不得编造。

## Related Documents
- [TESTING_GOVERNANCE.md](TESTING_GOVERNANCE.md)、[SECURITY.md](SECURITY.md)、[DEVELOPMENT_WORKFLOW.md](DEVELOPMENT_WORKFLOW.md)、[GIT_GOVERNANCE.md](GIT_GOVERNANCE.md)、[TOOL_EFFICIENCY.md](TOOL_EFFICIENCY.md)
- SPEC 第十三/十八/十九章；templates/REPORT.md、VALIDATION.md、REVIEW.md