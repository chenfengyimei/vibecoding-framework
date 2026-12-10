# adapters/ — Agent 适配规则

## Purpose
存放四个 Agent（Codex/DSH/Claude Code/Generic）的接入适配规则，对应 SPEC 第四章 4.2。让不同 Agent 以统一工程行为接入 VCF，不依赖特定模型或 MCP。

## Responsibilities
- 每个 Agent 定义入口加载、工具调用、Shell 规范、上下文恢复、Git 要求、任务交接。
- 按各 Agent 实际能力适配，不假设特定 MCP 或自动加载方式。
- 区分模式 A（有 CLI）与模式 B（无 CLI 手工，显式降级）。
- 新增 Agent 只增适配器目录，不改框架。

## Structure
```
adapters/
├─ README.md            本导航（八要素）
├─ codex/               INSTRUCTIONS.md + capabilities.json
├─ dsh/                 INSTRUCTIONS.md + capabilities.json
├─ claude-code/         INSTRUCTIONS.md + capabilities.json
└─ generic/             INSTRUCTIONS.md + capabilities.json（未知 Agent 回退）
```
每个 Agent 目录含 `INSTRUCTIONS.md`（中文行为规则）与 `capabilities.json`（字段：agent、entry_file、shell、git、state_maintenance、notes）。

## Entry Points
- 会话启动读根 AGENTS.md 的 VCF 区块 → `.vibecoding/README.md` → 当前 Agent 的 `INSTRUCTIONS.md`。
- 无法识别 Agent 时用 [generic/INSTRUCTIONS.md](generic/INSTRUCTIONS.md) 回退。

## Dependencies
- 依赖 core/ 规则（PRINCIPLES/BOOTSTRAP/GIT_GOVERNANCE/LONG_RUNNING_TASKS 等）。
- 依赖 `vcf` CLI（模式 A）；模式 B 手工执行同等规则。
- capabilities.json 为声明式数据，无运行时依赖。

## Ownership
框架所有（framework-owned），提交 Git，随升级更新。见 FILE_OWNERSHIP。

## Rules
- 不假设特定 MCP 或自动加载方式；按实际能力适配。
- 不关闭任何 Agent 的审批与沙箱；不修改业务逻辑/调度/协议/数据库/API。
- 安全底线一致：禁止 force push/reset --hard/clean/删除未合并分支。
- 规则以中文为主；capabilities.json 字段名用英文。

## Related
- [../README.md](../README.md)、[../core/README.md](../core/README.md)、[../entrypoints/README.md](../entrypoints/README.md)
- SPEC 第四章 4.2；docs/architecture/FILE_OWNERSHIP.md