# DIRECTORY_STANDARDS — 目录与导航规范

## Purpose
定义两套目录体系与导航强制规范，对应 SPEC 第三章与第二十一章。保证目录记录与实际实现一致。

## Scope
框架源码目录（开发者）与用户接入目录 `.vibecoding/`（vcf init 生成）；每个主要目录的 README 八要素。

## Mandatory Rules
- 两套目录严格分离：用户只接入 `.vibecoding/` 与 AGENTS.md 的 VCF 区块，不导入框架源码。
- 每个主要目录必须含 README.md，八要素固定：Purpose、Responsibilities、Structure、Entry Points、Dependencies、Ownership、Rules、Related。
- 目录结构变化必须同步导航（README 与 docs/architecture/）；普通业务修改不触发重扫或导航重写。
- `.vibecoding/.gitignore` 排除 runtime/、bin/、config/local.json。
- 文件所有权：core/adapters/templates/schemas/toolchains/config/default.json 框架所有可升级；project.json/project/state 不覆盖；runtime/bin 不提交。

## Workflow
1. 新增/移动目录 → 同步该目录 README 八要素与上级导航。
2. 自动生成内容只写 `<!-- VCF:AUTO:BEGIN -->...<!-- VCF:AUTO:END -->` 区块。
3. `vcf validate docs` 检查八要素与架构文档一致性。
4. 升级时按 MANIFEST 与所有权裁决，不静默覆盖用户数据。

## Decision Rules
- 是否触发导航更新：目录结构变化 → 更新；普通业务代码修改 → 不更新。
- 文件归属：framework-owned 可升级；project/device-owned 保留；shared（AGENTS.md）仅改 VCF 区块。

## Forbidden Operations
- 禁止在用户项目根目录写入除 AGENTS.md VCF 区块外的文件。
- 禁止强制迁移用户原有目录。
- 禁止整体覆盖 AGENTS.md 或用户手写地图。

## Failure Handling
- 导航与实现不一致 → 以实际目录为准修正 README，并记录差异。
- 校验失败 → 按 `vcf validate docs` 输出补齐缺失要素。

## Verification
- `vcf validate docs` 检查每个主要目录 README 八要素齐全。
- 抽查 `.vibecoding/` 布局与 DIRECTORY_STRUCTURE 一致。

## Related Documents
- [BOOTSTRAP.md](BOOTSTRAP.md)、[PROJECT_INTELLIGENCE.md](PROJECT_INTELLIGENCE.md)、[PRINCIPLES.md](PRINCIPLES.md)
- SPEC 第三/二十一章；docs/architecture/DIRECTORY_STRUCTURE.md、FILE_OWNERSHIP.md