# MODE_B_CHECKLIST — 模式 B 校验清单

## Purpose
定义纯规则模式（模式 B）的自检清单与显式放弃项。模式 B 只用规则文件工作，不安装 CLI，因此**不具备**模式 A 的机器强制能力。对应 SPEC 第十九章门禁按模式区分。

## Scope
解压 `vcf-rules-vX.Y.Z.zip` 得到 `.vibecoding/`（不含 bin/）的用户；以及安装 CLI 前的过渡期项目。

## Mandatory Rules
- 每次会话启动逐项核对下方清单，核对结果写入 `.vibecoding/state/reports/`。
- 交付声明必须写明"模式 B"，并列出本次未获得的机器保障。
- 禁止把模式 B 的规则约束描述为已强制执行的门禁。
- 需要机器保障时安装 CLI 并执行 `vcf init --mode a`；task.json schema 不变，无需迁移。

## Workflow
1. 确认目录齐全：`core/ adapters/ templates/ schemas/ toolchains/ config/ project/ state/`。
2. 确认 `AGENTS.md` 含唯一 `<!-- VCF:BEGIN -->` 区块，且原有内容未被破坏。
3. 确认 `config/project.json` 未放宽安全底线（四项危险操作均为 false 或缺省）。
4. Git 操作前后手工取证：`git status --porcelain`、`git log --oneline -5`、`git branch --show-current` 贴入报告。
5. 每任务手工维护 `templates/CHECKPOINT.md` 与 `state/WORKBOARD.md`，记录已完成/剩余项。
6. 测试手工执行项目自身命令，把命令、范围、结果写入 `templates/VALIDATION.md`。
7. 升级手工 diff：比对新版规则与本地规则，保留本地修改，记录冲突文件。

## Decision Rules
| 能力 | 模式 A | 模式 B（本模式） |
| --- | --- | --- |
| 原子写与文件锁 | 引擎保证 | 放弃：无锁，串行手工操作 |
| 任务状态机强制 | 非法转换返回 7 | 放弃：仅规则约定 |
| Git 危险操作阻断 | guard 硬阻断 | 放弃：仅规则禁止，需人工自律 |
| 测试结果复用 | sha256 缓存键 | 放弃：每任务重跑 |
| MANIFEST 校验 | SHA-256 比对 | 放弃：人工 diff |
| 升级冲突检测与回滚 | 备份 + .new + 报告 | 放弃：手工备份与合并 |
| 长程恢复 | resume 自动恢复 | 降级：依赖 CHECKPOINT.md 自述 |
| 跨平台验收 | CI 四平台 | 声明未验证 |

## Forbidden Operations
- 禁止 force push、`reset --hard`、`git clean`、删除未合并分支（无 guard 兜底，必须人工遵守）。
- 禁止 `git add -A`；只提交本任务归属路径。
- 禁止宣称模式 B 与模式 A 等价，或宣称已通过机器门禁。
- 禁止跳过清单直接宣布交付完成。

## Failure Handling
- 清单任一项不满足 → 停止交付，先修复目录/配置/取证缺口。
- 误改框架规则 → 从规则包原文恢复，冲突处保留本地版本并记录。
- 会话中断 → 新会话先读 CHECKPOINT.md 与 WORKBOARD.md，不重复已完成项。

## Verification
- 清单七步逐项留痕；报告含模式声明与放弃项列表。
- 安装 CLI 后执行 `vcf validate all` 与 `vcf acceptance --suite all --record` 复核。
- 模式 B 人工证据不得替代模式 A 自动化结果，反之亦然。

## Related Documents
- [QUALITY_ASSURANCE.md](QUALITY_ASSURANCE.md)、[BOOTSTRAP.md](BOOTSTRAP.md)、[GIT_GOVERNANCE.md](GIT_GOVERNANCE.md)、[SECURITY.md](SECURITY.md)
- SPEC 第十九章；docs/cli/CLI.md 模式 B 列