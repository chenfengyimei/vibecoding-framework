# 版本兼容矩阵

VCF 维护三条独立版本轴：

| 轴 | 载体 | 规则 |
| --- | --- | --- |
| CLI 版本 | 二进制 semver（`vcf version` 的 `cli`） | 语义化版本；契约破坏需 major |
| 规则版本 | `.vibecoding/VERSION` 与 MANIFEST.rules_version | 语义化版本；随 resources 发布 |
| 状态 schema | task.json / config / manifest 等的 `schema_version` 整数 | 读者兼容旧版；写者只写最新；遇更高 schema 拒绝写入并返回 2 |

## 当前矩阵

| CLI | 规则 | 状态 schema | 说明 |
| --- | --- | --- | --- |
| 1.1.0 | 1.1.0 | 1 | **当前已发布版**。M9：配置全量接线、`hooks`/`efficiency`/`audit` 命令、governance 套件。新增命令与目录（`state/audits/`），既有命令面与退出码语义不变；core/ 五份规则有变更，无状态迁移 |
| 1.0.1 | 1.0.1 | 1 | 退出码契约修复（路径无关分类、非法参数返回 2）；规则内容同 1.0.0，无迁移 |
| 1.0.0 | 1.0.0 | 1 | V1.0 首个正式版：完整命令面、双模式、升级/回滚、验收套件 |
| 0.1.0-dev | 1.0.0-dev | 1 | 开发期骨架，接口未稳定；不作为发布物 |

## 1.0.x → 1.1.0 升级要点

- 状态 schema 仍为 `1`，`task.json`/`config`/`MANIFEST` 结构不变，**无数据迁移**。
- `core/` 五份规则文件内容变化（BOOTSTRAP、GIT_GOVERNANCE、MULTI_AGENT、TOOL_EFFICIENCY、QUALITY_ASSURANCE），需 `vcf update` 升级规则包。
- 新能力在引擎里，**必须同时替换可执行文件**，只跑 `vcf update` 拿不到 `hooks`/`efficiency`/`audit`。
- 退出码 `8` 的含义从「任务锁占用」扩展为「任务锁或资源并发名额占满」；已有按 8 处理锁冲突的调用方语义兼容。
- `agents.require_disjoint_paths` 若曾被置为 `false`，升级后会被钳回 `true` 并告警——这是收紧，不是破坏。
- `vcf hooks install` 是新增的显式步骤，`init` 不会隐式写入用户 git 钩子目录。
- `state/audits/` 不在 MANIFEST 中，升级不会预先创建；首次 `vcf audit new` 会补齐目录与 README。已实测 1.0.0 → 1.1.0：规则版本正确推进、备份生成、用户手写内容保留、`validate all` 通过。

## 兼容原则

- CLI 1.x 兼容状态 schema 1..N（N 随发布递增），不兼容更高 major。
- 规则 1.x 与 CLI 1.x 配套；跨 major 升级需迁移说明。
- 升级前检查配置与状态 schema；不兼容时生成升级计划并阻塞，不静默覆盖。
- 回滚只恢复 framework-owned 文件，不改状态 schema 版本轴上的项目数据。

## 发布物版本对应

每个 Release 同时发布：六平台二进制（同一 CLI 版本）、`vcf-rules-v<规则版本>.zip`、`SHA256SUMS`、`MANIFEST.json`。二进制内嵌 resources 与规则包内容同源，避免 CLI 与规则漂移。
