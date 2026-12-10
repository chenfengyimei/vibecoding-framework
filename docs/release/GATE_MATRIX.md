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
| 09 | Windows/macOS 验收 | PASS | **发布 commit `41efe63` 由 CI run 48591792937 四平台全绿**：`ubuntu-latest` 34s、`windows-latest` 2m33s、`macos-15-intel`（amd64）1m55s、`macos-15`（arm64）1m4s，`cross-compile` 1m14s。此前 run 48566551257 亦四平台全绿。本机另以 `GIT_CONFIG_GLOBAL/SYSTEM=/dev/null` + `-count=1` 复现 CI 条件全绿 | 声明未验证 |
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

**PASS，且已发布 v1.0.0**（所有者于 2026-12-10 裁定 GATE-12 通过并授权发布）

- GATE-01..12 全部有证据：01..08、10、11 为自动化断言；09 由发布 commit 的 CI run 48591792937 四平台实跑全绿佐证；12 由 B01–B06 取证报告佐证并经所有者裁定。
- 干净环境无运行时依赖由 Release run 48594016438 的 `clean-env` job 实跑佐证，不再是未执行项。
- 裁定人：所有者（chenfeng）。执行与取证：本轮 Agent；Agent 不自证通过。

### CI 运行器容量说明（非代码问题）

`macos-15`（arm64）曾两次排队 15 分钟未分配到运行器而被取消，GitHub 注解原文：`The job was not acquired by Runner of type hosted even after multiple attempts` 与 `Due to capacity constraints, jobs targeting macOS arm64 runners may experience longer queue times`。该 job 步骤数为 0，即从未执行，**不是测试失败**。重跑后正常分配并在 64s 内全绿。判定以实际执行的 run 为准；遇到同类取消应重跑而非改代码或放宽断言。

### 明确未执行项（不得视为已验证）

| 项 | 状态 | 原因 |
| --- | --- | --- |
| 模式 B 在真实无 CLI 机器上的人工核对 | 部分 | 已用**已发布**规则包在 Windows 真机复核：解压得 `.vibecoding/` + `AGENTS.vcf-block.md`，无 `bin/`，`.gitattributes`(`* -text`)/`.gitignore`/`MODE_B_CHECKLIST.md` 齐全，全包无 CRLF，`validate docs`/`validate config` 均 ok。**未做**：全程无 CLI 由 Agent 手工维护 task.json 与 Git 的完整走查 |
| B05 真实会话崩溃 / B06 长时自主循环 | 模拟 | 分别以新进程 `resume`、脚本连续驱动代替，已在各报告写明 |
| 跨网络真实远程的认证与延迟 | 未验证 | 交接与推送用本地 bare 仓库；GitHub Release 下载已走真实网络（见下） |

### 发布记录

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

## 已知限制

- `vcf update --release` 只做规则包 SHA-256 校验与文件分类，不做 CLI 二进制自升级；二进制需按 [INSTALL.md](INSTALL.md) 手工替换。
- `validate docs` 校验 `.vibecoding/` 各目录 README 八要素，不校验 `docs/architecture/` 与实现的语义一致性（后者由人工评审与导航更新规则约束）。
- `acceptance` 是项目现场就绪判定，不重跑里程碑用例；里程碑用例由 `go test` 断言。