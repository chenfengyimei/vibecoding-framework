# Generic Agent 适配规则

本文件定义任意其他 Agent（Generic）接入 VCF 的行为。不假设特定 MCP、工具名或自动加载方式，按实际能力适配。运行模式 A（有 `vcf` CLI）优先用 CLI；模式 B（无 CLI）按规则手工维护并显式声明降级。

## 入口加载
- VCF 入口是仓库根 `AGENTS.md` 的 `<!-- VCF:BEGIN -->...<!-- VCF:END -->` 区块。
- 若 Agent 自动读取 AGENTS.md，按区块指引先读 `.vibecoding/README.md`，再按当前任务加载相关 `core/` 规则。
- 若不自动读取，手动读取 `.vibecoding/README.md` 与 `core/PRINCIPLES.md`、`core/BOOTSTRAP.md`，不一次性注入全部规则。
- 有 CLI 时用 `vcf doctor --json` 确认模式与版本；无 CLI 即模式 B，转手工流程并声明降级。

## 工具调用
- 用 Agent 实际可用的 shell/命令工具运行命令，用其文件读写/编辑工具改代码，不依赖特定 MCP 或工具名。
- 批量读写、组合命令；禁止重复只读命令、反复搜同文件、每改重扫、重复装依赖/构建。
- 有 CLI 时框架操作走 `vcf` 子命令、Git 走 `vcf git`；无 CLI 时按规则手工执行同等步骤。
- 不关闭 Agent 自身的审批与沙箱；越权操作先确认授权。

## Shell 规范
- 先检测平台：POSIX（macOS/Linux）用 sh/bash；Windows 用 PowerShell 或 Git Bash（POSIX sh）。
- 命令用参数数组传递，禁止拼接不可信输入；路径规范化，明确超时。
- 不要求安装额外运行时；只用项目自身工具链与系统 Git；失败按退出码/错误信息处理，不无限重试。

## 上下文恢复
- 新会话按顺序：AGENTS.md → 框架版本 → Git 分支 → 未完成任务 → task.json → CHECKPOINT → PROGRESS → 核对代码与 Commit → 未提交修改 → 已执行测试 → 恢复状态。
- 有 CLI 用 `vcf task resume --id <TASK>`；无 CLI 手工读取 task.json 与检查点恢复。
- 禁止无条件重规划/重扫/重跑已通过测试/忽略上次决策；压缩前保存检查点；不一致以实际 Git/文件为准并记录差异。

## Git 要求
- 分支 `vcf/<task-id>-<slug>`，一任务一分支；多任务/多 Agent 用独立 Worktree（Git 官方 worktree）。
- 模式 A：`vcf git start/commit/push/integrate`；模式 B：手工 git，提交只暂存 owned_paths，Conventional Commits 带 [TASK-ID]。
- 禁止 force push / reset --hard / clean / 删除未合并分支（安全底线，模式 B 仅规则禁止，无机器阻断）。
- push 失败保留本地 Commit、记录错误、不 force push；无远程/凭证继续本地开发并报告。

## 任务交接
- 交接先保存检查点再 Commit 与必要 Push；有 CLI 用 `vcf task handoff`，无 CLI 手工填写 HANDOFF.md。
- 交接含原/接管 Agent、目标、进度、分支、Commit、已改文件、已完成测试、未解决问题、下一步。
- 接管者先做 heartbeat + 分支 tip 双重校验，租约过期不意味可直接抢占。
- 模式 B 显式声明放弃：原子写/文件锁与租约/状态机强制/Git 权限阻断/测试缓存复用/MANIFEST 校验/升级冲突检测与回滚。