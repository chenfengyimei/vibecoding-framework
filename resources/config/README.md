# config/ — 默认配置

## Purpose
存放框架默认配置 `default.json`，对应 SPEC 第四章 4.6 与第十六章。是四级配置合并的基线层，由 `vcf init` 物化到 `.vibecoding/config/default.json`。

## Responsibilities
- 提供 git/testing/tasks/agents/efficiency/security 各域的框架默认值。
- 固化安全底线：allow_force_push/allow_reset_hard/delete_merged_branches/allow_production_commands/allow_external_publish 必须为 false。
- 作为合并基线：内置默认 → default.json → project.json → local.json → CLI 显式参数。

## Structure
```
config/
├─ README.md       本导航（八要素）
└─ default.json    框架默认配置（schema_version=1，安全底线为 false）
```
物化后用户项目 `.vibecoding/config/` 另含 project.json（项目覆盖，不覆盖升级）与 local.json（设备本地，不提交）；二者不在本目录，由 init/用户生成。

## Entry Points
- 加载：config 包按四级优先级合并；`vcf config get|set|validate` 读写与校验。
- 校验：`vcf validate config` 按 schemas/config.schema.json 检查结构与底线。

## Dependencies
- 结构受 schemas/config.schema.json 约束（安全底线字段 const false）。
- 被 core/ 规则（GIT_GOVERNANCE/TESTING_GOVERNANCE/SECURITY/TOOL_EFFICIENCY）引用。
- 纯 JSON，无运行时依赖。

## Ownership
default.json 框架所有（framework-owned），提交 Git，随升级更新。project.json 用户项目所有（不覆盖）；local.json 设备所有（不提交）。

## Rules
- 必须有 schema_version（当前整数 1）。
- 安全底线不可被普通配置解除；project.json 只能收紧不能放宽。
- 升级不覆盖用户设置（project.json/local.json）。
- JSON 字段名用英文；默认值与 SPEC 第十六章一致。

## Related
- [../README.md](../README.md)、[../schemas/README.md](../schemas/README.md)、[../core/README.md](../core/README.md)
- SPEC 第四/十六章；schemas/config.schema.json；docs/configuration/COMPATIBILITY.md