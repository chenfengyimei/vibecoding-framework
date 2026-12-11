# BOOTSTRAP — 初始化与会话启动

## Purpose
定义 `vcf init` 物化流程与每次会话启动的恢复顺序，对应 SPEC 第十四章 14.1 与第二十章。保证幂等、不覆盖用户数据。

## Scope
首次接入项目、重复 init、新会话/换 Agent/换设备接管。模式 A 用 CLI；模式 B 解压规则包后手工执行同等检查。

## Mandatory Rules
- init 幂等：重复执行不重复创建文件、不追加重复规则、不覆盖用户文档/配置/任务状态、不重置 Git、不重跑完整测试。
- AGENTS.md 只维护 `<!-- VCF:BEGIN -->...<!-- VCF:END -->` 区块，保留全部原始内容；无则创建。
- 除 AGENTS.md 的 VCF 区块外，不在用户项目根目录写入任何文件。
- 无 Git 仓库时不擅自 `git init`；是否初始化依创建意图与一次性授权（`--git-init`）。
- 已有资料优先复用，已有目录不强制迁移。

## Workflow
1. 检查版本与项目根 → 读取现有 AGENTS.md → 检查 Git 状态。
2. 识别技术栈（toolchains）→ 扫描 → 分析架构/测试 → 生成 project/ 知识。
3. 生成 config（default/project/local）→ 完整性检查 → 写 MANIFEST 与 VERSION。
4. 会话启动恢复顺序：AGENTS.md → 框架版本 → Git 分支 → 未完成任务 → task.json → CHECKPOINT → PROGRESS → 核对代码与 Commit → 未提交修改 → 已执行测试 → 恢复状态。

## Agent 启动协议
每次新会话按顺序执行，任一必要条件不满足即暂停并报告，不得自行猜测补齐：

1. 读取根 AGENTS.md 与当前目录适用的局部 AGENTS.md。
2. 读取 `.vibecoding/README.md` 与 VERSION，确认框架版本与运行模式。
3. 识别仓库与当前分支（`vcf git status`）。
4. 确认 Worktree 路径；多任务并行时确认自己只在被分配的工作区内。
5. 检查未提交修改，确认不会覆盖他人成果。
6. 查未完成任务（`vcf task list` / `vcf task board`）。
7. 确认 Task ID；无任务分配时停止并请求分配，不自行创建分支。
8. 读 task.json → CHECKPOINT.md → PROGRESS.md → DECISIONS.md。
9. 核对代码与检查点 Commit 是否一致；不一致以实际 Git 与文件为准并记录差异。
10. 确认任务占用与租约（`vcf collab claim`），确认文件修改范围（owned_paths）。
11. 确认已执行测试与证据是否仍然有效，不重跑已通过测试。
12. 输出启动报告，获得许可后开始开发。

## Agent 启动报告
开始任务前统一报告以下字段，缺失项写"未确认"而不是省略：

```text
Agent Identity:
Task ID:
Repository:
Current Branch:
Worktree:
Task Scope:
Assigned Files:
Git Status:
Dependencies:
Permission Status:
```

## Decision Rules
- 模式选择：有 CLI 用 A（`vcf init`）；无 CLI 用 B（`vcf init --mode b` 或解压规则包）。
- 检测到未完成任务 → 先恢复（`vcf task resume`），不无条件重规划/重扫/重跑已通过测试。
- 代码与检查点不一致 → 以实际 Git 与文件为准并记录差异。

## Forbidden Operations
- 禁止整体覆盖 AGENTS.md、project.json、project/、state/。
- 禁止 init 时为发现测试命令而自动跑全部测试。
- 禁止忽略上次决策或未检查工作区就修改代码。

## Failure Handling
- init 中断 → 保留已生成文件，重跑幂等补齐；损坏文件按 MANIFEST 校验后修复。
- 恢复失败 → 记录差异到 PROGRESS.md，进入 BLOCKED，不静默重置。

## Verification
- `vcf doctor --json` / `vcf status --json` 确认目录完整、版本一致、Git 状态。
- `vcf validate repo` 检查八要素 README 与 MANIFEST SHA-256。
- `vcf hooks status` 确认本地门禁已安装；未安装时提示执行 `vcf hooks install`。

## Related Documents
- [PRINCIPLES.md](PRINCIPLES.md)、[PROJECT_INTELLIGENCE.md](PROJECT_INTELLIGENCE.md)、[LONG_RUNNING_TASKS.md](LONG_RUNNING_TASKS.md)、[CONTEXT_MANAGEMENT.md](CONTEXT_MANAGEMENT.md)
- SPEC 第三/十四/二十章；[CLI.md](../../../docs/cli/CLI.md)