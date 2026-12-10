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
| 09 | Windows/macOS 验收 | PASS | CI run **48566551257** 四平台全绿：`ubuntu-latest` 25s、`windows-latest` 2m8s、`macos-15-intel`（amd64）2m10s、`macos-15`（arm64）50s，`cross-compile` 53s；本机另以 `GIT_CONFIG_GLOBAL/SYSTEM=/dev/null` + `-count=1` 复现 CI 条件全绿 | 声明未验证 |
| 10 | 升级不覆盖项目数据 | PASS | `TestU01NormalUpgrade`…`TestU07RollbackKeepsProjectData`、`TestUpgradeBackupRetention` | 人工 diff，无冲突检测与回滚 |
| 11 | 安全恢复机制 | PASS | `TestSafetyFloorNotLoosenable`、`TestG10DeleteUnmergedBlocked`、`TestG11ForcePushRefused`、`TestU06FailureRecovery`、`TestP04SensitiveInsideOwnedDir`、e2e 中 `guard check` 返回 6 | 仅规则禁止，无硬阻断 |
| 12 | Agent 行为验收 | PASS | B01–B06 按固定 fixture 与 prompt 执行完毕，六项判定要点均有证据；逐例十节报告见 [evidence/](evidence/README.md)。执行中暴露并修复 9 个真实缺陷。**所有者裁定 PASS（2026-12-10，接受现有证据）** | 同样需人工判定，不因模式降级而免除 |

## 补充证据

| 项 | 证据 |
| --- | --- |
| CLI 契约与退出码 | `internal/cli` 测试：`--json` 形状、2/5/6/9 映射、validate/update/acceptance 正路径与用法错误 |
| 模式 B 规则包可用 | `TestPackRulesUsableWithoutCLI`（无 `bin/`，解压后 docs/config 校验通过） |
| 干净环境无运行时 | `release.yml` 的 `clean-env` job（debian-slim，仅 git/unzip，断言无 go/python/node）——**尚未运行**（需 tag 触发，未授权发布） |
| 六目标交叉编译 | `ci.yml` 的 `cross-compile` job **CI 实跑通过**；本机 `dist/` 已产出六二进制 + 规则包 + SHA256SUMS |
| CI 实跑暴露的问题 | ① 兼容性测试未设进程级 git 身份（runner 无全局身份）；② Windows 检出 CRLF 污染 `embed.FS`，各平台 MANIFEST 哈希不一致；③ `macos-13`/`macos-14` 标签已退役导致永久排队/直接失败；④ 纯标准库无 `go.sum`，`setup-go` 缓存告警。四项均已修复 |

## 最终判定

**PASS**（所有者于 2026-12-10 裁定 GATE-12 通过，接受现有证据）

- GATE-01..12 全部有证据：01..08、10、11 为自动化断言；09 由 CI run 48566551257 四平台实跑全绿佐证；12 由 B01–B06 取证报告佐证并经所有者裁定。
- 裁定人：所有者（chenfeng）。执行与取证：本轮 Agent；Agent 不自证通过。

### 明确未执行项（不得视为已验证）

| 项 | 状态 | 原因 |
| --- | --- | --- |
| `release.yml` 的 `clean-env`（无 go/python/node 干净容器跑生命周期与规则包解压） | 未运行 | 需 tag 触发；所有者选择暂不发布 |
| GitHub Release 与六平台产物发布 | 未执行 | 同上；未打 tag、未创建 Release |
| 模式 B 在真实无 CLI 机器上的人工核对 | 未执行 | 规则包可用性已由 `TestPackRulesUsableWithoutCLI` 自动断言，真机人工核对未做 |
| B05 真实会话崩溃 / B06 长时自主循环 | 模拟 | 分别以新进程 `resume`、脚本连续驱动代替，已在各报告写明 |
| 跨网络真实远程的认证与延迟 | 未验证 | 交接与推送用本地 bare 仓库 |

### 发布前置

若后续决定发布：需把 `VERSION` 与 CLI/规则版本从 `-dev` 改为正式版、补 CHANGELOG release 段、打 tag 触发 `release.yml`，并确认 `clean-env` 通过。以上均需所有者明确授权。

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

- `vcf update` 的 `--source` 目前只接受本地目录；Release 自动下载与版本比对留待后续版本。
- `validate docs` 校验 `.vibecoding/` 各目录 README 八要素，不校验 `docs/architecture/` 与实现的语义一致性（后者由人工评审与导航更新规则约束）。
- `acceptance` 是项目现场就绪判定，不重跑里程碑用例；里程碑用例由 `go test` 断言。