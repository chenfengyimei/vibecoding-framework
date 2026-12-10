# schemas/ — 共享数据结构

## Purpose
存放所有跨 Agent 与 CLI 共用的 JSON Schema（draft-07），对应 SPEC 第四章 4.4 与第二章 2.3。避免不同 Agent 自行定义不兼容格式。

## Responsibilities
- 定义 config/task/checkpoint/manifest/project-index/test-result/handoff/toolchain 八类数据结构。
- 字段与 SPEC 对齐：task.json（第七章）、PROJECT_INDEX（第五章）、MANIFEST（第十四章）、测试证据（第九章）。
- 保证跨 Agent 数据兼容；状态 schema 整数轴独立（读者兼容旧版，写者只写最新，遇更高拒绝写入返回 2）。

## Structure
```
schemas/
├─ README.md                 本导航（八要素）
├─ config.schema.json        四级配置合并结构（安全底线 const false）
├─ task.schema.json          task.json 唯一权威状态（13 状态/level/rev/owner/lease/owned_paths）
├─ checkpoint.schema.json    检查点记录（owned_paths 子集提交）
├─ manifest.schema.json      MANIFEST 文件清单与 SHA-256
├─ project-index.schema.json PROJECT_INDEX（含 unknowns 推测项）
├─ test-result.schema.json   测试证据（缓存键/reused_from）
├─ handoff.schema.json       交接记录
└─ toolchain.schema.json     技术栈描述结构
```

## Entry Points
- 校验入口：`vcf validate config|task|repo|all`；持久化由 persistence 包按 schema 原子写。
- task.schema.json 是状态机与 rev 乐观并发的契约来源。

## Dependencies
- 被 core/ 规则、templates/ 模板、toolchains/ 数据与 `vcf` CLI 引用。
- 纯 JSON Schema，无运行时依赖；不引入第三方校验库到用户项目。

## Ownership
框架所有（framework-owned），提交 Git，随升级更新。schema_version 变更须遵循兼容矩阵。

## Rules
- 全部使用 draft-07（`$schema: http://json-schema.org/draft-07/schema#`）。
- JSON 字段名用英文；描述用中文。
- task.status 枚举为 13 状态；level 枚举 quick/standard/deep；test_level 枚举 L0–L4。
- 安全底线字段（allow_force_push/allow_reset_hard/delete_merged_branches/allow_production_commands/allow_external_publish）在 config.schema.json 中 const false，不可放宽。

## Related
- [../README.md](../README.md)、[../core/README.md](../core/README.md)、[../toolchains/README.md](../toolchains/README.md)
- SPEC 第二/四/五/七/九/十四章；docs/configuration/COMPATIBILITY.md