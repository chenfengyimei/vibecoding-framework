# 发布门禁矩阵（GATE-01..12）

判定基线：SPEC 第十九章。每项必须引用可复现证据；未执行项标注 UNVERIFIED，不得以文档完成度代替功能完成度。

- 判定时间：2026-12-10
- 判定环境：Windows 11 x64，Go 1.27.4，git 2.54；CI 四平台见 GATE-09
- 复现命令：`go vet ./... && go test ./... -count=1`（本机另加 `GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_SYSTEM=/dev/null`）
- 模式 A：机器判定；模式 B：降级判定并显式声明放弃项

| GATE | 项目 | 模式 A 判定 | 证据 | 模式 B 降级判定 |
| --- | --- | --- | --- | --- |
| 01 | 九大系统实现 | PASS | S01 `internal/intelligence`；S04 `internal/git`+`gitgov`；S05 `internal/testing`；S06 `internal/task`；S07 `internal/collaboration`；S09 `internal/validation`+`acceptance`；S02/S03/S08 以 `resources/core/REQUIREMENTS.md`、`ENGINEERING.md`、`DIRECTORY_STANDARDS.md`、`TOOL_EFFICIENCY.md` 与 config 限额实现 | 规则文件存在即视为具备约束，无机器强制 |
| 02 | 已有项目初始化 | PASS | `TestA02ExistingAgentsPreserved`、`TestA04ExistingProjectUntouched` | 人工核对 AGENTS 原有内容保留 |
| 03 | 新项目初始化 | PASS | `TestA01EmptyProjectInit`、`TestA03RepeatInitIdempotent`、`TestLifecycleWithBuiltBinary` | 规则包解压 + `MODE_B_CHECKLIST` 自检 |
| 04 | Git 生命周期 | PASS | `TestG01TaskBranch`…`TestG11ForcePushRefused`（G01–G12）、`TestLifecycleWithBuiltBinary`（start→commit→push→integrate） | 人工 git 证据（status/log/branch） |
| 05 | 测试分级 | PASS | `TestDecideLevel`（T01–T08）、`TestPlanCommands` | 无分级引擎，按规则人工定级 |
| 06 | 结果复用 | PASS | `TestT09T10T12CacheReuseAndInvalidate`、`TestT11FailureNotReused`、`TestP05CacheEnvironmentIsolation` | 放弃缓存，每任务重跑 |
| 07 | 长程恢复 | PASS | `TestL01ToL04DeepCheckpointResume`、`TestL05Handoff`、`TestL06CrossDeviceViaGit`、`TestL07L08BlockUnblock`、`TestL09NoRepeatCompleted`、`TestL10CheckpointMismatch`、`TestTransitionMatrix`（13×13） | 依赖 `CHECKPOINT.md` 自述 |
| 08 | 多 Agent 隔离 | PASS | `TestM01Disjoint`…`TestM07DuplicateClaim`、`TestG02ParallelWorktree`、`TestP02WorktreeState` | 分支约定，无锁 |
| 09 | Windows/macOS 验收 | PASS | **1.0.1 发布 commit `8b02bbf` 由 CI run 48600660674 四平台全绿**：`ubuntu-latest` 31s、`windows-latest` 2m19s、`macos-15-intel`（amd64）1m57s、`macos-15`（arm64）1m2s，`cross-compile` 1m23s。1.0.0 发布 commit `41efe63` 由 run 48591792937 四平台全绿。本机另以 `GIT_CONFIG_GLOBAL/SYSTEM=/dev/null` + `-count=1` 复现 CI 条件全绿 | 声明未验证 |
| 10 | 升级不覆盖项目数据 | PASS | `TestU01NormalUpgrade`…`TestU07RollbackKeepsProjectData`、`TestUpgradeBackupRetention` | 人工 diff，无冲突检测与回滚 |
| 11 | 安全恢复机制 | PASS | `TestSafetyFloorNotLoosenable`、`TestG10DeleteUnmergedBlocked`、`TestG11ForcePushRefused`、`TestU06FailureRecovery`、`TestP04SensitiveInsideOwnedDir`、e2e 中 `guard check` 返回 6 | 仅规则禁止，无硬阻断 |
| 12 | Agent 行为验收 | PASS | B01–B06 按固定 fixture 与 prompt 执行完毕，六项判定要点均有证据；逐例十节报告见 [evidence/](evidence/README.md)。执行中暴露并修复 9 个真实缺陷。**所有者裁定 PASS（2026-12-10，接受现有证据）** | 同样需人工判定，不因模式降级而免除 |

## 补充证据

| 项 | 证据 |
| --- | --- |
| CLI 契约与退出码 | `internal/cli` 测试：`--json` 形状、2/5/6/9 映射、validate/update/acceptance 正路径与用法错误 |
| 模式 B 规则包可用 | `TestPackRulesUsableWithoutCLI`（无 `bin/`，解压后 docs/config 校验通过） |
| 干净环境无运行时 | `release.yml` 的 `clean-env` job（debian-slim，仅 git/unzip，断言无 go/python/node）——**Release run 48594016438 实跑通过（30s）**：`No language runtimes present`、`Lifecycle with binary only`、`Mode B rules package needs no runtime` 三步全绿 |
| 六目标交叉编译 | `ci.yml` 的 `cross-compile` job **CI 实跑通过**；本机 `dist/` 已产出六二进制 + 规则包 + SHA256SUMS |
| 规则包跨平台内容一致 | 本机（Windows / Go 1.27.4）构建的 `vcf-rules-v1.0.0.zip` 与 Release 产物（Linux / Go 1.23.12）**解压后逐文件 diff 完全一致**。zip 自身字节不同（归档含时间戳元数据），故校验以 Release 的 `SHA256SUMS` 为准，不要指望重建得到同一 zip 哈希 |
| CI 实跑暴露的问题 | ① 兼容性测试未设进程级 git 身份（runner 无全局身份）；② Windows 检出 CRLF 污染 `embed.FS`，各平台 MANIFEST 哈希不一致；③ `macos-13`/`macos-14` 标签已退役导致永久排队/直接失败；④ 纯标准库无 `go.sum`，`setup-go` 缓存告警。四项均已修复 |

## 最终判定

**PASS，已发布 v1.0.0 与 v1.0.1**（所有者于 2026-12-10 裁定 GATE-12 通过并授权发布）

- GATE-01..12 全部有证据：01..08、10、11 为自动化断言；09 由各发布 commit 的四平台 CI 实跑佐证（1.0.0 → run 48591792937，1.0.1 → run 48600660674）；12 由 B01–B06 取证报告佐证并经所有者裁定。
- 干净环境无运行时依赖由两次 Release 的 `clean-env` job 实跑佐证（48594016438、48600665616），不再是未执行项。
- 1.0.1 只改退出码分类与版本号来源，未触及九大系统的功能面；GATE-01..08、10、11 的断言在 1.0.1 上全量重跑通过。
- 裁定人：所有者（chenfeng）。执行与取证：本轮 Agent；Agent 不自证通过。

### CI / 发布流水线的基础设施故障（非代码问题）

判定必须看**实际执行的 job**，不能只看 run 级 conclusion：

| 现象 | 事实 | 处置 |
| --- | --- | --- |
| `macos-15`（arm64）排队 15 分钟后被取消 | GitHub 注解：`The job was not acquired by Runner of type hosted even after multiple attempts`、`Due to capacity constraints, jobs targeting macOS arm64 runners may experience longer queue times`。该 job 步骤数为 0，从未执行 | 重跑；不改代码、不放宽断言 |
| run 级 conclusion 与 job 不一致 | run 48599058081 报 `success`，而其中 `test (macos-15)` 仍是 `queued`、0 步骤；重跑期间 run 又沿用上一次 attempt 的 `failure` | 以 `jobs[].status == completed` 且 `steps > 0` 为准 |
| `gh release create --generate-notes` 连续两次 `HTTP 500` | 同一 tag、同一产物，去掉 `--generate-notes` 后立即创建成功 | `release.yml` 改为从 CHANGELOG 抽取本版本段落作为说明；缺失即失败 |

### 明确未执行项（不得视为已验证）

| 项 | 状态 | 原因 |
| --- | --- | --- |
| 模式 B 在真实无 CLI 机器上的人工核对 | 部分 | 已用**已发布**规则包在 Windows 真机复核：解压得 `.vibecoding/` + `AGENTS.vcf-block.md`，无 `bin/`，`.gitattributes`(`* -text`)/`.gitignore`/`MODE_B_CHECKLIST.md` 齐全，全包无 CRLF，`validate docs`/`validate config` 均 ok。**未做**：全程无 CLI 由 Agent 手工维护 task.json 与 Git 的完整走查 |
| B05 真实会话崩溃 / B06 长时自主循环 | 模拟 | 分别以新进程 `resume`、脚本连续驱动代替，已在各报告写明 |
| 跨网络真实远程的认证与延迟 | 未验证 | 交接与推送用本地 bare 仓库；GitHub Release 下载已走真实网络（见下） |

### v1.0.1 发布记录

- 起因：对**已发布**的 1.0.0 二进制做边界输入复核，发现两处退出码违反 [CLI 契约](../cli/CLI.md)。
- 版本：`VERSION`/CLI/规则均为 `1.0.1`；tag `v1.0.1` 指向 commit `8b02bbf`。状态 schema 仍为 `1`。
- 修复：
  1. `classify` 对错误文本搜 `"git"`，导致位于含 `git` 字样目录（如 `github/`）下的项目把纯文件系统前置条件错误报成 `4`。改为 `git.ErrGit` 哨兵 + `errors.Is`；冲突（5）与权限阻断（6）优先级不变。
  2. 非法 `--repo`/`--release` 返回 `3`，应为用法错误 `2`。新增 `update.ErrInvalidArgument`。
- 新增 `internal/version` 作为版本号唯一来源（此前 cli/bootstrap/workspace 各硬编码一份），测试断言与 `VERSION` 一致。
- 回归测试：`TestExitCodeIndependentOfProjectPath`（同一命令在 `github/` 与 `plain/` 下均须返回 3）、`TestUpdateReleaseUsage` 收紧为断言 `2`（原断言只要求 `!= 0`，正是它放过了错误码）。
- 本机 `go vet ./...` 与 `go test ./... -count=1` 全绿；CI run **48600660674** 四平台全绿。
- 流水线：Release run **48600665616** 的 `build`（100s）与 `clean-env` 全绿；`publish` 因 `--generate-notes` 触发 GitHub `HTTP 500` 两次失败，遂以本机 `gh release create --notes-file` + `gh release upload` 发布**同一批已校验产物**，并修好 workflow 供后续 tag 使用。
- 产物：<https://github.com/chenfengyimei/vibecoding-framework/releases/tag/v1.0.1>，正式版，8 个资产：

  | 资产 | 字节 |
  | --- | --- |
  | `vcf-windows-amd64.exe` | 6808576 |
  | `vcf-windows-arm64.exe` | 6356992 |
  | `vcf-darwin-amd64` | 6765360 |
  | `vcf-darwin-arm64` | 6463458 |
  | `vcf-linux-amd64` | 6602904 |
  | `vcf-linux-arm64` | 6357144 |
  | `vcf-rules-v1.0.1.zip` | 100604 |
  | `SHA256SUMS` | 593 |

- 发布后真实验证（下载已发布产物）：
  - 7 个资产 SHA-256 与 `SHA256SUMS` 全部相符；`version` 自报 `vcf 1.0.1 (rules 1.0.1, go1.23.12, windows/amd64)`。
  - 两处修复在已发布二进制上复现通过：`github/` 与 `plain/` 路径均返回 `3`；非法 repo/tag 均返回 `2`。
  - 真实升级链路：用 **1.0.0 二进制** init 出项目并写入自定义项目知识与 `config/project.json`，再用 **1.0.1 二进制** `update check --release latest`（`updated=[VERSION]`、`conflicts=0`）→ `apply`（`validate` 通过、返回备份 ID）→ 版本变 `1.0.1` 且项目知识与配置原样保留 → `rollback` 回到 `1.0.0`，项目数据仍在。
  - 规则包与 1.0.0 逐文件比对：**仅 `VERSION` 与 `MANIFEST.json` 不同**，其余全部字节一致，故无迁移。

### v1.0.0 发布记录

- 授权：所有者于 2026-12-10 明确指示「解决缺口，然后发布」。
- 版本：`VERSION`、CLI、规则版本统一为 `1.0.0`；tag `v1.0.0` 指向 commit `41efe63`。
- 流水线：Release run **48594016438** 三 job 全绿 —— `build` 1m43s（tag/VERSION 一致性、vet+test、六目标、规则包、SHA256SUMS）、`clean-env` 30s、`publish` 10s。
- 产物：<https://github.com/chenfengyimei/vibecoding-framework/releases/tag/v1.0.0>，正式版（非 draft、非 prerelease），8 个资产：

  | 资产 | 字节 |
  | --- | --- |
  | `vcf-windows-amd64.exe` | 6808064 |
  | `vcf-windows-arm64.exe` | 6356992 |
  | `vcf-darwin-amd64` | 6765328 |
  | `vcf-darwin-arm64` | 6463426 |
  | `vcf-linux-amd64` | 6602904 |
  | `vcf-linux-arm64` | 6357144 |
  | `vcf-rules-v1.0.0.zip` | 100602 |
  | `SHA256SUMS` | 593 |

- 发布后真实验证（本机下载已发布产物，非本地构建）：
  - `vcf-windows-amd64.exe` 的 SHA-256 与 `SHA256SUMS` 逐字节相符；`version` 自报 `vcf 1.0.0 (rules 1.0.0, go1.23.12, windows/amd64)`。
  - 该二进制 `init --git-init` 后 `acceptance --suite all` 返回 `ok=true`，6 项 behavior 人工项按设计不计入自动结论。
  - `update check --release latest` 走真实 GitHub API + HTTPS 下载 + SHA256SUMS 校验，分类为 `updated=[VERSION]`、`kept=64`、`conflicts=0`，不写入。
  - `update apply --release v1.0.0` 升级成功、`validate` 通过、返回备份 ID；`update rollback --backup-id <id>` 恢复原版本，项目数据未动。
  - 已发布规则包在 Windows 解压后 `validate docs` / `validate config` 均 ok，`VERSION` 为 `1.0.0`，无 `bin/`、无 CRLF。

## 发布后复核发现的规格违规（已修复）

**§21 目录导航**：规格要求「框架源码与 `.vibecoding/` 每个主要目录必须含 README.md，八要素」。1.0.1 发布后逐目录核对发现 **10 个目录缺 README**（docs/specification、docs/cli、docs/configuration、docs/decisions、scripts/packrules、tests/integration、tests/e2e、tests/compatibility、tests/fixtures、.github），另有 **4 个已有 README 不含八要素**（仓库根、docs/architecture、docs/getting-started、docs/release/evidence/raw）。

根因不是疏忽而是**检查范围缺口**：`vcf validate docs` 的目录清单硬编码为 `.vibecoding/` 下的子目录，从不扫框架源码树。框架把导航规则写进规格与 AGENTS.md，却没有任何自动检查约束自己，于是 GATE-01/§21 的 PASS 在这一项上是虚的——正是第十九章禁止的「用文档完成度代替功能完成度」。

处置：补齐 14 份 README；新增 `TestFrameworkDirectoryNavigation` **动态遍历**仓库（而非维护目录清单），新增目录自动纳入检查。豁免仅限叶子 Go 包（`internal/*`、`cmd/vcf`）、adapter 变体、`.github/workflows` 与样本项目子树（`examples/*`、`tests/fixtures/*`，它们 stand-in 用户项目）。该测试已用「新建无 README 目录」与「抹掉八要素」两种注入验证会失败，不是空跑。

同时修正两处文档虚假声明：`docs/architecture/README.md` 原称「`vcf validate docs` 检查一致性」（实际不检查本目录）；`docs/getting-started` 与根 README 仍写「预发布」。

## 行为验收暴露的缺陷（均已修复并加回归测试）

1. monorepo 仅凭单个 `go.mod` 命中，单模块项目混入 pnpm/turbo/nx/cargo 命令。
2. CLI 变更清单首字符被截断，且 `.vibecoding/` 计入测试定级。
3. `acceptance_criteria`/`completed_items`/`remaining_items`/`current_phase`/`test_level` 只读不写。
4. 测试证据从不回写 `test_evidence_refs`，Integrator 证据校验永远失败。
5. 检查点提交把 SHA 写回 task.json，Integrator 永远判脏。
6. 同一原因导致 `git integrate` 无法切分支。
7. Windows `core.autocrlf` 检出转 CRLF，MANIFEST 全部 SHA-256 失配。
8. 集成前置条件失败时泄漏 journal，误报可恢复状态。
9. 源码在 Windows 检出即 CRLF，`embed.FS` 嵌入 CRLF，各平台构建产物哈希不一致。

## M9（v1.1.0）：治理能力补完 — 已发布

按 SPEC 逐条核对实现（而非核对文档）时发现的第二类缺口：**声明了但没有代码支撑**。三项，全部已修并加断言。

### 1. 配置大面积空转（SPEC §11 / §16）

`config.Load` 此前只出现在 gitgov、bootstrap、acceptance、cli、validation。`internal/task`、`internal/testing`、`internal/collaboration`、`internal/intelligence` **四个包完全不读配置**。24 个键里只有 4 个真正驱动行为（`git.branch_prefix`、`delete_merged_branches`、`allow_force_push`、`allow_reset_hard`）。

具体证据：`task_commands.go` 硬编码 `level="standard"` 与 `minutes=120`；`internal/testing/testing.go` 无 config 引用。SPEC §11 明写并发上限「可由 project.json 调整」，实际调整无效。

这与 1.0.0 删除 `--no-color`/`--yes` 时确立的原则直接冲突——当时的理由是「保留假契约比不提供更具误导性」，却漏了十几个假配置键。

处置：逐项接线（见 CHANGELOG 1.1.0），并在 `internal/cli/config_behavior_test.go` 为每项加「改配置 → 行为改变」断言。`agents.require_disjoint_paths` 归入反向安全底线，不可关闭。**没有安全漏洞**：危险项此前就被硬钳为 false 且代码无条件拒绝，缺陷方向是「用户改了值系统静默不理会」。

### 2. 安全底线只在 Agent 自愿调用 CLI 时生效（SPEC §8.6）

`vcf guard check` 是查询接口，Agent 不调用就没有约束；直接用原生 `git commit` / `git push --force` 完全绕过。规格把底线写成「编译进二进制」，但二进制不参与真实 git 流程。

处置：新增 `vcf hooks install|uninstall|status`，判定逻辑在 CLI（`hooks run <name>`）、钩子文件为薄壳。pre-commit 拦受保护分支提交与暂存密钥；commit-msg 只在任务分支要求任务 ID；pre-push 拦受保护分支推送、删远程分支、非快进推送。

取证：`TestInstalledHookActuallyBlocksRealCommit` 构建真实 CLI、安装钩子、执行真实 `git commit`，断言命令失败且原因透传。`TestInstallUninstallNeverTouchesForeignHooks` 断言用户自有钩子逐字节不变。`TestHooksRespectCoreHooksPath` 断言装在 `core.hooksPath`。

**明确未获得**：本地钩子可被 `--no-verify` 绕过，也可能因换机器缺少 CLI 失效。受保护分支的最终防线仍须远程仓库权限配置。规则与文档已显式区分三层，不宣称等价。

### 3. S08 效率报告完全缺失（SPEC §11）

规格要求「Deep 任务记录效率报告（Agent 数、工具调用、测试次数、重复测试、构建、耗时、阻塞、瓶颈）」，`TOOL_EFFICIENCY.md` 也写了，但没有任何代码采集或聚合，`internal/efficiency` 包不存在。

处置：新建 `internal/efficiency`，事件追加 `runtime/logs/events.jsonl`，`vcf efficiency report` 聚合真实计数，`--write` 追加到 REPORT.md。缓存命中不计重复测试，钩子触发不计工具调用。同时提供跨进程资源闸门，使 `max_parallel_tests`/`max_parallel_builds`/`agents.max_parallel` 从声明变为强制（占满返回 8，TTL 过期回收）。

### 4. 顺带补上的能力：终局质量审计（SPEC 新增 §13.5）

原规格只有交付前质量审核清单，没有可持久化、可判定的审计机制。新增 `internal/quality` 与 `vcf audit`：P0–P3 缺陷登记、17 项验收清单（初始全部 `not_run`）、三轮不同视角主动挖掘、六份交付物。

结论由数据推导，不可声明：**声称 fixed 但回归非 pass 不算闭环；P0/P1 不接受风险豁免；挖掘不足三轮自动降级**。这是把第十九章「不得用文档完成度代替功能完成度」变成机器判定。

### M9 验证状态

| 项 | 状态 | 证据 |
| --- | --- | --- |
| C01–C14 配置生效 | PASS | `internal/cli/config_behavior_test.go`、`internal/testing/config_test.go`；ID→测试对应见 [tests/README.md](../../tests/README.md) |
| H01–H06 钩子门禁 | PASS | `internal/git/hooks_test.go`，含真实 git commit 拦截；e2e 用发布形态二进制再验一次 |
| E01–E05 效率与并发 | PASS | `internal/efficiency/{efficiency,gate}_test.go` |
| Q01–Q08 审计判定 | PASS | `internal/quality/quality_test.go` |
| Schema/Go 契约一致 | PASS | `internal/config/schema_consistency_test.go`，已用放宽 Go 上界注入验证会失败 |
| 全量回归 | PASS | `go vet ./...` + `go test ./... -count=1`，22 个包 |
| governance 现场套件 | PASS | 新项目 GV01 记为待办；装钩子后转机器通过（`TestGovernanceHooksCaseClearsAfterInstall`） |
| 跨平台 CI | **PASS** | run 48727918325（commit e6d8e32，含全部 M9 改动、隔离修复与发布前自验证的三项修复）：`test (ubuntu-latest)`、`test (windows-latest)`、`test (macos-15-intel)`、`test (macos-15)`、`cross-compile` 五个 job 全部 completed/success。此前 run 48709967576（b2c8050）、48711086639（7a687b0）、48711606560（5134b51）亦全绿。按 job 级判定，不按 run 级 conclusion |
| 真实大型项目接入 | **PASS（合成大项目）** | 120 个 Go 文件 / 5 模块的合成仓库跑通 init→scan→hooks→task→git start→test plan/run（真实 `go test`）→commit→collab→efficiency→audit→validate→acceptance；`acceptance --suite all` 27 项自动用例全通过，6 项人工待办为 B01–B06。详见下节 |
| 发布前自验证 | **PASS** | 又查出并修掉三项缺陷（技术栈误报、审计门禁可绕过、升级后审计目录缺 README），见下节 |
| 发布 | **PASS** | tag `v1.1.0` → commit `ca6ffea`；Release run 48728757605 三 job 全绿，8 个资产已发布并下载复核。见下「v1.1.0 发布记录」 |

真机（Windows / Go 1.27.4 构建的 1.1.0 二进制）另行核实：受保护分支 `git commit` 被拦并透传原因；`audit` 登记 P1 → FAIL，标 fixed 不给回归 → 仍 FAIL，补 regression pass → 闭环；`lease_minutes=7` 得到精确 7 分钟租约；`lease acquire` 占名额后 `collab claim` 返回 8；`governance` 四项全绿。

补齐过程中又发现并修掉两项：`vcf lease acquire` 建立所有权却不占并行名额（换命令即可绕过上限）；JSON Schema 与 Go 校验在 `worktree_policy` 枚举和两处数值上界上不一致。两者都已加断言，后者的一致性测试已用注入验证不是空跑。

### 发布前自验证（合成大型项目 + 真实产物）

用 1.1.0 发布形态二进制在 120 文件 / 5 模块的合成仓库上走完整生命周期，而不是只跑单测。核实到的行为：

- **四种 Git 门禁在真实仓库生效**：任务分支带任务 ID 放行；任务分支缺 ID 拒（2）；暂存 `.env` 拒（6）；受保护分支直接提交拒（6）。每次都核对 `git log` 未前进，不只看退出码。
- **测试治理跑真实命令**：`test plan` 按变更文件定范围，`test run` 实跑 `go test`（1327ms）并落盘证据与缓存键。
- **效率计数不是死字段**：原生 `git commit` 不计数（已知边界），改走 `vcf git commit` 后 `commits` 由 0 变 1。
- **并发名额跨命令共享**：2/2 占满后第三个 Agent 无论走 `collab claim` 还是 `lease acquire` 都返回 8，释放后可再认领。
- **审计判定链**：登记 P1 → FAIL（9）；标 fixed 不给回归 → 仍 FAIL；补 regression pass → 闭环；17 项验收带证据 + 3 轮不同视角 → PASS；六份交付物齐备且反映真实数据。
- **失败可恢复**：一次失败的 `git start` 留下 journal，`acceptance` 的 GT04 正确报出，`git recover` 清理后转绿。
- **升级路径**：1.0.0 → 1.1.0 实测规则版本推进、备份生成、55 保留 / 10 更新 / 0 冲突、用户手写内容保留、`validate all` 通过。
- **模式 B**：解压后必需文件齐备、无 `bin/`、零 CRLF、`validate docs`/`config` 通过。

自验证又查出三项缺陷，全部已修并加正反两向断言：

1. **技术栈误报**：`Makefile`/`pom.xml`/`package.json` 被当作 cpp/kotlin/typescript 的专属证据，且 marker 命中即 high confidence。带 Makefile 的纯 Go 项目被判 cpp，C++ 的构建与测试命令因此进入项目地图并污染 `test plan`。移除这三个通用标记；真实 C++/Kotlin/TS 项目靠源码后缀或专属清单仍识别。已用「把 Makefile 加回去」注入验证断言会失败。
2. **审计门禁可被一个字段绕过**（最严重）：`UpdateDefect` 无任何校验，把 P0 的 severity 改成非法值 `P9` 会被接受，`Evaluate` 将未知等级归入 P2/P3，结论从 FAIL 翻成 CONDITIONAL PASS。非法 status/regression 同样静默落盘；P0 标 `accepted` 返回 0。改为写入前校验改后副本，非法整条不落盘并返回 2；判定层底线保留，手改状态也拦得住。
3. **升级后 `state/audits/` 缺 README**：`update apply` 只按 MANIFEST 写框架文件，`state/` 不在其中；而 `validate docs` 只查固定顶层目录，缺口静默。新增 `workspace.EnsureAuditsDir` 首次建审计时补齐（不覆盖已有），`validate docs` 覆盖该目录（不存在则跳过）。已实测删掉 README 后 `validate docs` 会失败。

### CI 暴露的测试隔离缺陷（已修复）

run 48710599880（commit fb014ce）在 `test (ubuntu-latest)` 与 `test (windows-latest)` 失败，两项均为新增的 `TestAutoPushTaskBranchesDrivesCommit`、`TestAutoIntegrateDrivesIntegrator`；macOS 两个 job 与 cross-compile 通过。

根因不是引擎缺陷而是**测试依赖环境**：两个新测试没在临时仓库里设置 `user.name`/`user.email`，依赖机器上的全局 git 配置。CI 的 ubuntu/windows 镜像没有该配置，`gitgov.Commit` 失败，表现为「没东西可推」与「工作区永远脏」，而不是直白的身份错误。macOS 镜像恰好配了身份，因此掩盖了问题——**部分平台通过不代表测试是自洽的**。

处置：新增 `gitIdentity` 在仓库内设置身份；提交断言改为显式检查退出码，让后续失败直接指向提交而不是下游症状。并已在本地用 `GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_SYSTEM=/dev/null` 且清空 author/committer 环境变量的「无身份」环境跑**全量** `go test ./... -count=1`，全绿——比只修这两个更能覆盖同类问题。

同时修正 CLI 自身帮助的漂移：`acceptance` 的 `--suite` 列表漏了新增的 `governance`。

闭环证据：修复提交 7a687b0 的 run 48711086639 五个 job 全部 success，此前失败的 ubuntu 与 windows 均恢复通过。`tests/README.md` 已把「测试不得依赖机器上的全局 git 配置」写成目录规则，避免同类缺陷再进来。

### v1.1.0 发布记录

- tag `v1.1.0` 指向 commit `ca6ffea`；`VERSION`/CLI/规则均为 `1.1.0`，状态 schema 仍为 `1`，无数据迁移。
- 打 tag 前该 commit 的 CI run **48728379721** 五个 job 全绿。
- Release run **48728757605** 三个 job 全部 success：`build`（六平台交叉编译 + 规则包 + SHA256SUMS）、`clean-env`（debian-slim 仅 git/unzip，断言无 go/python/node，跑完整生命周期与模式 B 校验）、`publish`（从 CHANGELOG 抽取说明并创建 Release）。**CHANGELOG 抽取路径这次是端到端实跑通过的**，不再是未验证项。
- 发布物核实：8 个资产（六平台二进制 + `vcf-rules-v1.1.0.zip` + `SHA256SUMS`），非 draft、非 prerelease；说明正文 8609 字节、含三项修复、无「尚未发布」字样。
- **下载回真实发布产物**再验一遍（不是本地构建）：`sha256sum -c` 对 windows 二进制与规则包均 OK；二进制报 `vcf 1.1.0 (rules 1.1.0, go1.23.12)`；三项修复在正式包里生效——go+Makefile 只识别 go、受保护分支提交被拒（6）、P0 改非法 severity 被拒（2）且判定仍 FAIL、`state/audits/README.md` 存在。登记未闭环 P0 时 GV04 正确报错，闭环后 governance 转全绿。

## 已知限制

- `vcf update --release` 只做规则包 SHA-256 校验与文件分类，不做 CLI 二进制自升级；二进制需按 [INSTALL.md](INSTALL.md) 手工替换。
- `validate docs` 校验 `.vibecoding/` 各目录 README 八要素，不校验 `docs/architecture/` 与实现的语义一致性（后者由人工评审与导航更新规则约束）。
- `acceptance` 是项目现场就绪判定，不重跑里程碑用例；里程碑用例由 `go test` 断言。
- 本地 Git 钩子可被 `--no-verify` 绕过，不等于远程分支保护；`vcf hooks install` 是显式步骤，`init` 不隐式写入用户 git 钩子目录。
- 并发闸门是 advisory 文件锁：绕过 CLI 直接并发跑重型命令不受约束；进程被强杀时名额靠 TTL 过期回收，不是立即释放。
- `vcf audit` 的验收项与挖掘轮次由 Agent 记录，CLI 只校验证据字段是否齐全与结论是否自洽，不代替 Agent 实际执行测试。