# TESTING_GOVERNANCE — 智能测试（S05）

## Purpose
定义测试分级、影响分析、结果复用与失败纪律，对应 SPEC 第九章。按任务测试，不按每次文件修改测试。

## Scope
所有任务的测试定级、命令选择、执行、证据保存与缓存复用。命令由 toolchains 与 TEST_MAP 驱动。

## Mandatory Rules
- 正确模式：接收任务 → 影响分析 → 完成相关修改 → 整体 Diff 审查 → 确定等级 → 选择相关测试 → 执行 → 保存证据 → 交付。
- 测试命令必须由 toolchains 与 TEST_MAP 驱动，禁止内置假设所有项目使用同一命令。
- 测试完成必须保存证据；正式结果记入 VALIDATION.md，证据含 reused_from 可审计。
- 缓存放 runtime，不作跨机器唯一证据。

## 五级体系（L0–L4）
| 等级 | 修改类型 | 要求 |
| --- | --- | --- |
| L0 | 注释/文档/纯格式 | 不运行项目测试 |
| L1 | 局部逻辑/小 Bug | 相关测试一次 |
| L2 | 完整模块/功能 | 模块测试及必要集成 |
| L3 | 架构/数据库/公共接口/权限/并发 | 跨模块与风险回归 |
| L4 | 最终验收/发布 | 完整适用测试与 QA |

L4 不得成为普通任务默认等级。

## Workflow
1. `vcf test plan --task <TASK>` 按影响分析计算 L0–L4 与命令。
2. `vcf test run --task <TASK> --level <L> --scope <paths>` 执行项目声明命令。
3. `vcf test evidence` 落证据与缓存键到 VALIDATION.md 与 runtime/cache/testing。
4. 源/测试/锁/环境/数据/配置变化 → `vcf test invalidate` 使相关缓存失效后重测。

## Decision Rules（决策顺序）
行为变化？影响模块？公共接口？数据库？权限安全？并发异步？跨平台？直接关联测试？已有有效结果？→ 定级。

## 结果复用与缓存键
- 缓存键 = sha256(规范化 JSON〔Test Command + Scope + 源指纹 + 测试文件指纹 + 依赖锁哈希 + 运行时版本 + OS/arch + 测试配置 + 数据指纹〕)。
- 完全匹配才复用成功结果；源/测试/锁/环境/数据/配置任一变化必须重测。
- 无法可靠计算影响范围时，不得仅凭旧缓存跳过必要测试。
- 复用结果必须记 reused_from，可审计；跨机器不以缓存为唯一证据。

## Forbidden Operations
- 禁止每文件一测、每会话全量、无理由重复、多 Agent 同版本重复、E2E 作默认、为省时跳过必要验证。
- 禁止无限重试；相同代码/环境/命令不得无意义重复。
- 禁止把未执行测试描述为通过。

## Failure Handling
- 失败 → 读完整错误 → 分类（代码/环境/测试自身/无法确定）→ 针对性修复或一次重试（max_retries_same_command=1）→ 无法确定则记录阻塞。
- 缓存键无法可靠计算 → 扩大范围重测或 BLOCKED，不跳过。

## Verification
- `vcf test evidence` 核对证据与缓存键；`vcf validate task` 检查 test_evidence_refs。
- 抽查 VALIDATION.md：reused_from 是否可审计，未执行项是否标注。

## Related Documents
- [GIT_GOVERNANCE.md](GIT_GOVERNANCE.md)、[LONG_RUNNING_TASKS.md](LONG_RUNNING_TASKS.md)、[TOOL_EFFICIENCY.md](TOOL_EFFICIENCY.md)、[QUALITY_ASSURANCE.md](QUALITY_ASSURANCE.md)
- SPEC 第九章；schemas/test-result.schema.json；toolchains/*.json；templates/VALIDATION.md