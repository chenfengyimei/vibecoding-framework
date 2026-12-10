# PRINCIPLES — 核心设计原则

## Purpose
定义 VCF 所有规则与 Agent 行为的最高约束，对应 SPEC 第一章 1.2。当其他规则与本文件冲突时，以本文件的安全与可恢复原则为准。

## Scope
适用于所有 Agent（Codex/DSH/Claude Code/Generic）、所有任务等级与两种运行模式（A：有 CLI；B：无 CLI 手工）。

## Mandatory Rules
- 语言无关：不要求用户安装 Python/Go 等额外运行时；只用项目自身工具链与系统 Git。
- Agent 无关：不依赖特定模型或 MCP；按实际能力适配。
- 源码与分发分离：用户只接入 `.vibecoding/` 与 AGENTS.md 的 VCF 区块，不导入框架源码。
- 项目无侵入：不强制迁移或重构用户原有目录。
- 自动化优先：普通工程操作不逐项审批；危险操作必须经门禁。
- 安全可控：安全底线编译进二进制，配置只能收紧不能放宽。
- 状态持久化与可恢复：关键状态写入 task.json/检查点，不依赖单次会话上下文。
- 可执行/可验证：关键规则必须有 CLI 或 Git 机制支持，重要操作保留证据。

## Workflow
1. 会话启动先读 AGENTS.md → `.vibecoding/README.md`，确认运行模式（`vcf doctor`）。
2. 按当前任务加载相关 core 规则，不一次性注入全部。
3. 执行中遇到危险操作先 `vcf guard check`，再决定继续或阻塞。
4. 交付前用 `vcf validate` 核对状态、配置与文档一致性。

## Decision Rules
- 无法确定安全性的操作 → 停止并进入 BLOCKED，不猜测执行。
- 模式 B 下 CLI 不可用 → 按规则手工维护 task.json 与 Git，并显式声明放弃项（原子写/锁/状态机强制/缓存/权限阻断）。
- 规则与用户明确指令冲突 → 用户指令优先，但不得突破安全底线。

## Forbidden Operations
- 禁止引入必须长期运行的服务、中央调度或后台守护进程。
- 禁止用提示词替代本应由 CLI/Git 保护机制完成的安全检查。
- 禁止把未执行的操作描述为已完成。

## Failure Handling
- CLI 失败按错误码与 message 处理，不无限重试（退出码见 CLI.md）。
- 原则冲突或无法判定 → 记录到 DECISIONS.md 并阻塞，等待人工裁决。

## Verification
- `vcf doctor --json` 确认环境与模式；`vcf validate config` 确认安全底线未被放宽。
- 抽查交付报告：未执行的 Push/Merge/测试是否明确标注。

## Related Documents
- [BOOTSTRAP.md](BOOTSTRAP.md)、[SECURITY.md](SECURITY.md)、[DEVELOPMENT_WORKFLOW.md](DEVELOPMENT_WORKFLOW.md)、[QUALITY_ASSURANCE.md](QUALITY_ASSURANCE.md)
- SPEC 第一章、第十五章；[CLI.md](../../../docs/cli/CLI.md)