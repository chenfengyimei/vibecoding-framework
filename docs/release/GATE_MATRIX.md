# 发布门禁矩阵（GATE-01..12）

判定基线：SPEC 第十九章。每项必须引用可复现证据；未执行项标注 UNVERIFIED，不得以文档完成度代替功能完成度。

- 判定时间：2026-12-10
- 判定环境：Windows 11 x64，Go 1.27.4，git 2.54
- 复现命令：`go vet ./... && go test ./...`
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
| 09 | Windows/macOS 验收 | CONDITIONAL | Windows 本机全绿（含 `tests/compatibility` P01–P05，且以 `GIT_CONFIG_GLOBAL/SYSTEM=/dev/null` + `-count=1` 复现 CI 条件）；CI 已实跑并暴露两类真实问题（测试未设进程级 git 身份、Windows 检出 CRLF 污染 embed.FS），均已修复；四平台全绿记录待最新 run 完成 | 声明未验证 |
| 10 | 升级不覆盖项目数据 | PASS | `TestU01NormalUpgrade`…`TestU07RollbackKeepsProjectData`、`TestUpgradeBackupRetention` | 人工 diff，无冲突检测与回滚 |
| 11 | 安全恢复机制 | PASS | `TestSafetyFloorNotLoosenable`、`TestG10DeleteUnmergedBlocked`、`TestG11ForcePushRefused`、`TestU06FailureRecovery`、`TestP04SensitiveInsideOwnedDir`、e2e 中 `guard check` 返回 6 | 仅规则禁止，无硬阻断 |
| 12 | Agent 行为验收 | 已执行，待人工裁定 | B01–B06 按固定 fixture 与 prompt 执行完毕，六项判定要点均有证据；逐例十节报告见 [evidence/](evidence/README.md)。执行中暴露并修复 9 个真实缺陷 | 同样需人工判定，不因模式降级而免除 |

## 补充证据

| 项 | 证据 |
| --- | --- |
| CLI 契约与退出码 | `internal/cli` 测试：`--json` 形状、2/5/6/9 映射、validate/update/acceptance 正路径与用法错误 |
| 模式 B 规则包可用 | `TestPackRulesUsableWithoutCLI`（无 `bin/`，解压后 docs/config 校验通过） |
| 干净环境无运行时 | `release.yml` 的 `clean-env` job（debian-slim，仅 git/unzip，断言无 go/python/node）——**尚未运行** |
| 六目标交叉编译 | `ci.yml` 的 `cross-compile` job；本机 `dist/` 已产出六二进制 + SHA256SUMS |

## 最终判定

**CONDITIONAL PASS**

- 已满足：GATE-01..08、10、11 在 Windows 本机有自动化证据，且在与 CI 同等的隔离条件（无全局 git 配置、禁用测试缓存）下全绿。
- GATE-12：B01–B06 已执行并取得证据，六项判定要点均支持 PASS，**最终裁定权在所有者**。
- 待补：GATE-09 的四平台 CI 全绿记录（最新 run 进行中）。
- 阻塞发布的条件：CI 四平台未全绿，或所有者未裁定 GATE-12。
- 未经所有者明确授权，不打 tag、不创建 Release。本轮推送 main 已获明确授权。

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