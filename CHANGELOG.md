# Changelog

本文件记录 VibeCoding Framework 的版本变化。格式遵循 Keep a Changelog，版本遵循语义化版本。

## [Unreleased]

### Added
- M7：统一验证引擎（validation）config/task/docs/repo/all；升级与回滚（update）MANIFEST 基线 + SHA-256 分类 + 备份保留三次 + 冲突报告与 `.new` + 失败返回备份 ID；项目现场验收（acceptance）smoke/git/tasks/upgrade 自动判定与 behavior 人工项分离、`--record` 证据落盘；`vcf validate`/`vcf update`/`vcf acceptance`；模式 B 自检清单规则；U01–U07 通过。
- M6：多 Agent 协作（collaboration）Git common dir 共享锁、claim/release、路径不相交检查、同文件冲突检测、Integrator 门禁（依赖/审核/落后/未提交）；`vcf collab`；M01–M07 通过。
- M5：智能测试治理 L0–L4 决策、影响分析、候选命令选择（toolchain 驱动）、sha256 缓存键复用与失效、证据落盘、失败不重复用；`vcf test plan|run|evidence|invalidate`；T01–T12 通过。
- M4：Git 治理（gitgov）start/preflight/commit/push/sync/integrate/recover/cleanup/worktree；权限矩阵 guard、journal、冲突报告；只提交归属路径、排除敏感文件、push 失败保留本地；`vcf git`/`vcf guard`；集成验收 G01–G12 通过。
- M3：task.json 权威状态、13 状态机与转换表、rev 乐观并发与文件锁、租约、检查点、交接、恢复、看板、归档；`vcf task`/`vcf lease` 命令；集成验收 L01–L10 通过。
- M2：intelligence 技术栈识别（14 工具链）、扫描器、PROJECT_INDEX、八张项目地图（AUTO 区块保留手写）、增量复用；`vcf scan`；init 初始扫描；集成验收 A05–A08 通过。
- M1：resources 全套（core 15 规则、adapters 4、templates 10、schemas 8、toolchains 14、config、entrypoints）。
- M1：`vcf init` 物化 .vibecoding、AGENTS 幂等合并、MANIFEST、doctor/status。
- M1：config 四级合并与安全底线收紧、`vcf config get|set|validate`、`vcf validate config`、`vcf self path|install-local`。
- M1：platform 原子写与跨平台锁、persistence JSON/schema 校验、security 敏感路径与危险操作分级。
- M1：集成验收 A01–A04 与安全底线测试通过；端到端冒烟通过。
- M0：仓库骨架、Go 模块、`vcf version` / `vcf help` 最小 CLI。
- M0：修订版技术规格书（语言无关 CLI 契约、双模式、两套目录、版本轴、工具链适配）。
- M0：CLI 参考、版本兼容矩阵、架构文档全套、目录导航机制。
- M0：三平台 CI 工作流（windows / ubuntu / macos amd64+arm64）与六目标交叉编译校验。

### Notes
- CLI 版本 `0.1.0-dev`，规则版本 `1.0.0-dev`；正式发布前不承诺接口稳定。
- 退出码 `1` 保留为内部错误（规格书 §15.7 未占用），已在 CLI.md 声明。
