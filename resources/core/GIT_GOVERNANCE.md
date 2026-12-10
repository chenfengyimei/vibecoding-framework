# GIT_GOVERNANCE — Git 治理（S04）

## Purpose
定义分支、Worktree、提交、推送、集成与恢复规则及权限矩阵，对应 SPEC 第八章。开发者不手动管理日常 Git，由 `vcf git` 编排。

## Scope
所有 Git 操作。`vcf git` 是唯一 Git 子进程出口；危险操作经 `vcf guard check` 硬阻断。

## Mandatory Rules
- 基础分支识别顺序：origin/HEAD → origin/main → origin/master → 当前有效开发分支；适配已有工作流，不强制 main+dev。
- 分支命名 `vcf/<task-id>-<slug>`；一任务一分支，非一 Agent 一分支。
- Worktree：单任务干净工作区可复用；多任务/多 Agent 并行必须独立 Worktree；有未提交修改优先独立；同文件不同任务禁止无协调并行。默认目录 `../.vibecoding-worktrees/<repo>/<task-id>/`，必须用 Git 官方 worktree，禁止复制伪造。
- Conventional Commits：`type(scope): message [TASK-ID]`；按逻辑单元提交，不混无关修改，不提交密钥/缓存/产物；提交前检查完整 Diff，只暂存任务归属文件。
- 任务分支默认自动 push；前置检查分支/未提交修改/Commit/远程/凭证/远程更新。
- 集成由指定 Integrator 负责；默认安全 Merge，不对共享分支随意 rebase；受保护分支默认准备 PR/MR。

## Workflow
1. `vcf git status` → 检查用户修改 → fetch → 确认基础分支。
2. `vcf git start --task <TASK>` 创建任务分支与必要 Worktree。
3. 开发 → `vcf git commit --message "type(scope): msg [TASK-ID]"`（只暂存 owned_paths）。
4. `vcf test run` → 审核 → `vcf git push` → 检查差异。
5. `vcf git integrate --target <branch>` → 冲突处理 → 集成验证 → 更新状态 → `vcf git cleanup`。

## Decision Rules
- 是否独立 Worktree：多任务/多 Agent/有未提交修改 → 独立；单任务干净 → 可复用。
- 冲突能否自动解决：能明确判断语义才自动解决；否则停止并生成冲突报告（文件/位置/双方摘要/影响/建议/是否需人工）。
- 无远程/凭证 → 继续本地开发并报告，不 force push、不删本地分支。

## Git 权限矩阵
| 操作 | 默认权限 |
| --- | --- |
| status/diff/log/fetch | 自动 |
| 创建任务分支/Worktree/Commit | 自动 |
| Push 任务分支 | 自动（具备授权时） |
| Pull/同步 | 自动（检查工作区后） |
| 普通分支 Merge | 满足门禁自动 |
| 受保护主分支 Push | 不默认允许 |
| PR/MR 创建 | 按项目授权策略 |
| Force Push / Reset --hard / Git Clean | 禁止默认执行 |
| 删除未合并分支 / 重写共享历史 | 禁止 |
| Release Tag | 按发布授权策略 |

## Forbidden Operations
- 禁止 force push、`git reset --hard`、`git clean`、删除未合并分支、重写共享历史（安全底线编译进二进制，配置只能收紧）。
- 禁止 `git add -A` 暂存非任务归属文件；禁止提交密钥/缓存/产物。
- 禁止覆盖用户未提交修改；禁止用强制重置掩盖问题。

## Failure Handling
- push 失败 → 保留本地 Commit、记录错误、检查远程，返回退出码 4，不 force push、不无意义重试。
- 集成冲突 → 生成报告返回 5，保留原分支，安全终止未完成 Merge，更新状态等待重新集成。
- 误操作风险 → 优先可审计 Revert；操作前保存检查点；失败保留现场与报告（`vcf git recover`）。

## Verification
- `vcf guard check --op force-push|reset-hard|clean|delete-branch` 确认硬阻断。
- `vcf git status`/`vcf validate repo` 核对分支、Diff 与提交归属。

## Related Documents
- [LONG_RUNNING_TASKS.md](LONG_RUNNING_TASKS.md)、[MULTI_AGENT.md](MULTI_AGENT.md)、[SECURITY.md](SECURITY.md)、[TESTING_GOVERNANCE.md](TESTING_GOVERNANCE.md)
- SPEC 第八章；config/default.json(git)；[CLI.md](../../../docs/cli/CLI.md)