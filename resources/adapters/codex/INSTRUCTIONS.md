# Codex 适配规则

本文件定义 Codex Agent 接入 VCF 的行为。不假设特定 MCP 或自动加载方式，按 Codex 实际能力适配。运行模式 A（有 `vcf` CLI）优先用 CLI；模式 B（无 CLI）按规则手工维护并显式声明降级。

## 入口加载
- Codex 通常自动读取仓库根 `AGENTS.md`。确认其中 `<!-- VCF:BEGIN -->...<!-- VCF:END -->` 区块存在。
- 按区块指引先读 `.vibecoding/README.md`，再按当前任务加载相关 `core/` 规则，不一次性注入全部。
- 若未自动读取 AGENTS.md，手动读取 `.vibecoding/README.md` 与 `core/PRINCIPLES.md`、`core/BOOTSTRAP.md`。
- 用 `vcf doctor --json` 确认模式与版本；模式 B 下 CLI 不可用，转手工流程。

## 工具调用
- 用 Codex 内置 shell/exec 工具运行命令；用 apply_patch/编辑工具改文件，不依赖特定 MCP。
- 批量读写、组合命令；禁止重复只读命令、反复搜同文件、每改重扫（见 core/TOOL_EFFICIENCY.md）。
- 框架操作走 `vcf` 子命令；Git 操作走 `vcf git`（唯一出口），不直接拼接不可信输入。
- 沙箱可能限制网络/写权限；越权操作先确认授权，不绕过审批与沙箱。

## Shell 规范
- POSIX（macOS/Linux）：用 sh/bash；Windows：用 PowerShell 或 Codex 配置的 shell。
- 命令用参数数组传递，禁止用 shell 拼接不可信输入；路径规范化，明确超时。
- 不要求安装额外运行时；只用项目自身工具链与系统 Git。
- 失败按退出码与 message 处理，不无限重试。

## 上下文恢复
- 新会话按顺序：AGENTS.md → 框架版本 → Git 分支 → 未完成任务 → task.json → CHECKPOINT → PROGRESS → 核对代码与 Commit → 未提交修改 → 已执行测试 → 恢复状态。
- 用 `vcf task resume --id <TASK>` 接管；禁止无条件重规划/重扫/重跑已通过测试/忽略上次决策。
- 上下文压缩前用 `vcf task checkpoint` 持久化；代码与检查点不一致以实际 Git/文件为准并记录差异。

## Git 要求
- 分支 `vcf/<task-id>-<slug>`，一任务一分支；多任务/多 Agent 用独立 Worktree。
- 模式 A：`vcf git start/commit/push/integrate`；提交只暂存 owned_paths，Conventional Commits 带 [TASK-ID]。
- 禁止 force push / reset --hard / clean / 删除未合并分支（安全底线，`vcf guard check` 硬阻断）。
- push 失败保留本地 Commit、记录错误、不 force push；无远程/凭证继续本地开发并报告。

## 任务交接
- 交接先 `vcf task checkpoint` 再 Commit 与必要 Push；用 `vcf task handoff --id <TASK>` 生成 HANDOFF.md。
- 交接含原/接管 Agent、目标、进度、分支、Commit、已改文件、已完成测试、未解决问题、下一步。
- 接管者先做 heartbeat + 分支 tip 双重校验，租约过期不意味可直接抢占。
- 模式 B 手工维护 task.json 与 Git，显式声明放弃：原子写/锁/状态机强制/权限阻断/缓存复用。