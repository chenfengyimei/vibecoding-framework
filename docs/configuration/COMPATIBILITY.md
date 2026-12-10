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
| 1.0.1 | 1.0.1 | 1 | 退出码契约修复（路径无关分类、非法参数返回 2）；规则内容同 1.0.0，无迁移 |
| 1.0.0 | 1.0.0 | 1 | V1.0 首个正式版：完整命令面、双模式、升级/回滚、验收套件 |
| 0.1.0-dev | 1.0.0-dev | 1 | 开发期骨架，接口未稳定；不作为发布物 |

## 兼容原则

- CLI 1.x 兼容状态 schema 1..N（N 随发布递增），不兼容更高 major。
- 规则 1.x 与 CLI 1.x 配套；跨 major 升级需迁移说明。
- 升级前检查配置与状态 schema；不兼容时生成升级计划并阻塞，不静默覆盖。
- 回滚只恢复 framework-owned 文件，不改状态 schema 版本轴上的项目数据。

## 发布物版本对应

每个 Release 同时发布：六平台二进制（同一 CLI 版本）、`vcf-rules-v<规则版本>.zip`、`SHA256SUMS`、`MANIFEST.json`。二进制内嵌 resources 与规则包内容同源，避免 CLI 与规则漂移。
