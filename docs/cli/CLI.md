# VCF CLI 参考

`vcf` 是 VibeCoding Framework 的独立可执行引擎（Go 纯标准库）。本文是 CLI 契约的权威参考；实现语言可更换，契约不得破坏。

## 全局参数

| 参数 | 说明 |
| --- | --- |
| `--json` | 以统一 JSON 结构输出（Agent 推荐） |
| `--project <path>` | 指定项目根目录，默认当前目录 |
| `--timeout <sec>` | Git 与测试命令超时秒数，默认 60；fetch 固定 300 |
| `--help` / `-h` | 显示帮助 |

输出无 ANSI 颜色、命令无交互确认，因此不提供 `--no-color` 与 `--yes`；传入按未知参数处理（退出码 2）。

## 统一输出结构

```json
{
  "ok": true,
  "command": "version",
  "task_id": "TASK-20261210-001",
  "error_code": 0,
  "message": "",
  "details": {},
  "next_action": ""
}
```

`task_id`、`message`、`details`、`next_action` 按需出现。`ok` 为 true 当且仅当退出码 0 且 error_code 0。

## 退出码

| 码 | 含义 |
| --- | --- |
| 0 | 成功 |
| 1 | 内部错误（规格书未占用，本契约保留） |
| 2 | 参数或配置错误 |
| 3 | 前置条件不满足 |
| 4 | Git 操作失败 |
| 5 | 冲突或需要人工判断 |
| 6 | 权限或认证失败 |
| 7 | 非法任务状态转换 |
| 8 | 任务锁占用 / 资源并发名额占满 |
| 9 | 验证失败 |

## 命令面与实现状态

状态：✅ 已实现（M0）；🚧 计划中（对应里程碑）。模式 B 列标注无 CLI 时是否可用。

| 命令 | 关键参数 | 模式 B | 状态 |
| --- | --- | --- | --- |
| `vcf version` | — | 不可用 | ✅ M0 |
| `vcf help` | — | 不可用 | ✅ M0 |
| `vcf init` | `--mode a\|b --git-init --force` | 不可用 | ✅ M1 |
| `vcf doctor` / `vcf status` | `--json` | 不可用 | ✅ M1 |
| `vcf config get\|set\|validate` | `--key --value` | 仅手改文件 | ✅ M1 |
| `vcf scan` | `--full --incremental` | 不可用 | ✅ M2 |
| `vcf task new\|show\|list\|transition\|checkpoint\|handoff\|resume\|board\|archive` | `--id --level --to --reason --paths --criteria --completed --remaining --phase --test-level` | 不可用 | ✅ M3 |
| `vcf lease acquire\|renew\|release` | `--id --minutes` | 不可用 | ✅ M3 |
| `vcf git status\|start\|preflight\|commit\|push\|sync\|integrate\|recover\|cleanup\|worktree` | `--task --message --target` | 不可用 | ✅ M4 |
| `vcf guard check` | `--op force-push\|reset-hard\|clean\|delete-branch\|rewrite-history\|push-protected\|add-dependency\|production-command\|external-publish` | 不可用 | ✅ M4 |
| `vcf hooks install\|uninstall\|status` | `--json` | 不可用 | ✅ M9 |
| `vcf test plan\|run\|evidence\|invalidate` | `--task --level --scope` | 不可用 | ✅ M5 |
| `vcf collab claim\|release\|check\|integrator` | `--task --holder --tasks --target` | 不可用 | ✅ M6 |
| `vcf efficiency report\|resources` | `--task --write` | 不可用 | ✅ M9 |
| `vcf audit new\|defect\|check\|round\|feature\|status\|report\|list` | `--id --severity --status --regression --check --evidence --reason --focus --findings` | 仅人工清单 | ✅ M9 |
| `vcf validate` | `config\|task\|docs\|repo\|all` | 仅人工 | ✅ M7 |
| `vcf update check\|apply\|rollback` | `--source \| --release --repo --backup-id` | `--source` 手工比对 | ✅ M7 |
| `vcf acceptance` | `--suite smoke\|git\|tasks\|upgrade\|governance\|behavior\|all --record` | 不可用 | ✅ M7 |
| `vcf self path\|install-local` | `--json` | 不可用 | ✅ M1 |

## 命令语义要点

- `init`：幂等物化 `.vibecoding/`、合并 AGENTS.md VCF 区块、识别技术栈、初始扫描、生成配置、完整性检查。`--mode b` 生成规则目录供无 CLI 场景；`--git-init` 仅在明确授权下初始化 Git。
- `task transition`：唯一合法状态变更入口，校验 §7.4 转换表，非法返回 7；写入带 rev 乐观并发。
- `task checkpoint`：生成检查点并只提交 `owned_paths ∩ 已修改`，禁止 `-A`。
- `task new|checkpoint --paths`：设置 `owned_paths` 白名单（逗号分隔，支持目录前缀）；提交按逐文件判定，目录内敏感文件不会被整目录 add 带入。
- `task new --criteria`：写入验收标准（逗号分隔 → AC1..ACn）。
- `task checkpoint --completed --remaining --phase --test-level`：记录长程进度；提供即覆盖对应字段，随后生成 CHECKPOINT.md。
- `test run`：执行项目声明的命令，落证据与缓存键，并把证据 ID 回写 `test_evidence_refs`；默认禁止 L4 全量。复用受 `testing.allow_result_reuse` 控制；同一代码+命令的重复失败超过 `testing.max_retries_same_command` 返回 9（须改变排查方法）；执行前占用测试槽位，占满返回 8。`testing.run_after_change_batch=true`（默认）时必须带 `--task`。
- `collab integrator`：`dirty` 只判定**已跟踪的项目源码**未提交改动；引擎写回的 `.vibecoding/` 与共同管理的 `AGENTS.md` 不计入（检查点提交会把 SHA 写回 task.json）。
- `git integrate`：切换分支前只提交 `.vibecoding/` 引擎状态；已跟踪的项目源码改动会被 checkout 覆盖，原样报错并保留当前分支；未跟踪文件不阻断也不提交，由 git 自身保护。
- 多 worktree 并行：worktree 内只提交**源码归属路径**，框架状态由主工作区统一提交；否则双方都改同一 `task.json` 会在集成时冲突。
- `git push`：失败保留本地 commit，返回 4；不 force push。
- `git integrate`：冲突生成报告并返回 5，保留原分支，安全终止未完成 merge。
- `guard check`：对危险操作做硬阻断裁决，安全底线不可被配置放宽。`add-dependency` 读 `security.allow_dependency_additions`；`production-command`/`external-publish` 是硬底线，配置置 true 也会被钳回。
- `hooks install`：在 `core.hooksPath` 或 Git common directory 下装 pre-commit/commit-msg/pre-push 薄壳，判定逻辑在 CLI 内。已存在的非 VCF 钩子跳过并在 `skipped` 中报告，绝不覆盖；重复安装幂等。`hooks uninstall` 只删带 VCF 标记的文件。`hooks status` 报告每个钩子归属（absent/vcf/foreign）。
- `hooks run <name>`：供钩子调用的判定入口，也可手工调用。pre-commit 拒绝受保护分支提交与暂存密钥（6）；commit-msg 只在任务分支上要求任务 ID（2）；pre-push 拒绝受保护分支推送、删远程分支与非快进推送（6）。**本地钩子可被 `--no-verify` 绕过，不等于远程分支保护。**
- `efficiency report`：从 `runtime/logs/events.jsonl` 聚合真实计数（Agent 数、工具调用、测试/复用/重复、构建、提交、推送、扫描、耗时、阻塞、瓶颈）。`--task` 限定任务，`--write` 追加到该任务 REPORT.md（不覆盖原有内容）。缓存命中不计重复；钩子触发不计工具调用。
- `efficiency resources`：显示生效的并发上限与当前占用（具名 Agent 名额、测试/构建编号槽位）。
- `audit`：终局质量审计。`new` 建立审计并把验收清单初始化为 `not_run`；`defect` 登记/更新缺陷（P0–P3）；`check` 记录验收项（pass 需 `--evidence`，not_run/na 需 `--reason`）；`round` 记录一轮主动挖掘（视角重复会被拒绝）；`feature` 追加功能清单；`status`/`report` 输出机器判定的结论，FAIL 返回 9。`report` 生成六份交付物到 `state/audits/<ID>/`。
- **配置必须被读取**：`tasks.default_level`/`lease_minutes`/`checkpoint_on_phase_end`、`testing.allow_result_reuse`/`max_retries_same_command`/`run_after_change_batch`/`max_parallel_tests`、`git.enabled`/`worktree_policy`/`auto_push_task_branches`/`auto_integrate`、`agents.max_parallel`、`efficiency.incremental_project_scan`/`max_parallel_builds` 均有读取方与行为断言。`agents.require_disjoint_paths` 是反向底线，只能保持 true。
- `test plan`：按 toolchains 与 TEST_MAP 计算 L0–L4 与命令，不内置假设统一命令。
- `update check`：比对当前 MANIFEST 基线与来源，分类 added/updated/kept/conflicts，不写入。
- `update apply`：备份（保留三次）→ SHA-256 分类 → 原子替换 framework-owned → 重写 MANIFEST → validate；双方修改保留原文件并生成冲突报告与 `.new`，返回 5；中途失败返回备份 ID 供回滚。
- 来源二选一：`--source <dir>` 为本地规则包解压目录（含 MANIFEST.json）；`--release <tag|latest>` 从 GitHub Release 下载规则包，按 `SHA256SUMS` 校验 SHA-256 后解压使用，`--repo` 可覆盖默认仓库。拒绝非 HTTPS 资产与越界解压路径。
- `update rollback`：只恢复 framework-owned 与 MANIFEST，不碰项目数据；缺 `--backup-id` 时列出可用备份。
- `validate docs`：检查 `.vibecoding/` 各目录 README 八要素齐全。
- `acceptance`：对当前项目做只读就绪判定（smoke/git/tasks/upgrade/governance），失败返回 9；behavior 套件输出 B01–B06 人工判定项，不计入自动化结论；governance 套件判定治理机制是否真的生效（钩子归属、安全与隔离底线、并发上限、审计阻塞），未装钩子时 GV01 记为待办而非失败；`--record` 把 JSON 与 Markdown 证据写入 `.vibecoding/state/reports/acceptance/<时间戳>/`。里程碑用例 A/G/T/L/M/U/C/H/E/Q 由 `go test` 断言。
- `self install-local`：复制当前平台二进制到 `.vibecoding/bin/` 并提示 gitignore；默认不写入、不提交。

## 模式 B 降级声明

无 CLI 时，Agent 按规则手工维护 task.json 与 Git，放弃：原子写、文件锁与租约、状态机强制、Git 权限阻断、测试缓存复用、MANIFEST 校验、升级冲突检测与回滚。逐项自检清单见 `.vibecoding/core/MODE_B_CHECKLIST.md`。安装 CLI 后 `vcf init --mode a` 可升级为混合运行，task.json 保持同一 schema，不迁移。
