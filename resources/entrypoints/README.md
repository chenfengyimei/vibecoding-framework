# entrypoints/ — 入口模板

## Purpose
存放 VCF 接入用户项目的两个入口模板，对应 SPEC 第三章 3.2/3.4。由 `vcf init` 物化：AGENTS.md 区块合并到用户根 AGENTS.md，导航模板物化为 `.vibecoding/README.md`。

## Responsibilities
- 提供根 AGENTS.md 的 `<!-- VCF:BEGIN -->...<!-- VCF:END -->` 区块模板（精简，不复制全部规范）。
- 提供 `.vibecoding/README.md` 导航入口模板（说明按需加载与双模式 A/B）。
- 保证幂等合并：保留用户原始内容，只追加/更新 VCF 区块。

## Structure
```
entrypoints/
├─ README.md              本导航（八要素，描述 entrypoints 源目录）
├─ AGENTS.md              仅 VCF:BEGIN/END 区块模板（内容见 SPEC 3.4）
└─ VIBECODING_README.md   .vibecoding/README.md 导航入口模板（按需加载 + 双模式 + 八要素）
```
说明：任务要求“另加 entrypoints/README.md（八要素）”，该路径已固定为本目录的八要素 README；故 `.vibecoding` 导航模板命名为 `VIBECODING_README.md` 以避免同名冲突，物化时映射到 `.vibecoding/README.md`。

## Entry Points
- `vcf init` 读取 [AGENTS.md](AGENTS.md) 区块合并到用户根 AGENTS.md（无则创建，已有则保留原内容）。
- `vcf init` 读取 [VIBECODING_README.md](VIBECODING_README.md) 物化为 `.vibecoding/README.md`。
- Agent 会话启动从用户根 AGENTS.md 的 VCF 区块进入，再读 `.vibecoding/README.md`。

## Dependencies
- 被 bootstrap/workspace 包消费；依赖 core/ 规则与 adapters/ 适配。
- 纯 Markdown 模板，无运行时依赖。

## Ownership
框架所有（framework-owned），提交 Git，随升级更新。物化后的用户 AGENTS.md 为 shared（仅 VCF 区块可更新），`.vibecoding/README.md` 为 framework-owned。

## Rules
- AGENTS.md 模板只含 VCF 区块，不得在区块外写入内容，避免污染用户文件。
- 合并幂等：重复 init 不重复追加区块、不整体覆盖用户内容。
- 导航模板说明按需加载与双模式；模式 B 必须显式声明放弃项。
- 模板以中文为主（AGENTS.md 区块按 SPEC 3.4 原文为英文指引）。

## Related
- [../README.md](../README.md)、[../core/README.md](../core/README.md)、[../adapters/README.md](../adapters/README.md)
- SPEC 第三章 3.2/3.4；docs/architecture/DIRECTORY_STRUCTURE.md、FILE_OWNERSHIP.md