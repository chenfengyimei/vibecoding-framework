# tests/

- **Purpose**：框架自身测试。
- **Responsibilities**：单元、集成、端到端、验收、行为、兼容性、安全、基准与样本。
- **Structure**：integration/ e2e/ compatibility/ fixtures/（acceptance/ behavior/ security/ benchmark/ 未建立，对应用例分散在现有目录，见下）。
- **Entry Points**：`go test ./...`。
- **Dependencies**：internal 各包与 resources。
- **Ownership**：框架。
- **Rules**：集成测试用临时目录与本地 bare 仓库，不触碰真实项目；不跳过测试、不放宽断言；**测试不得依赖机器上的全局 git 配置**——需要提交身份的仓库必须在仓库内 `git config user.name/user.email`（见 `gitIdentity`、`initRepo`）。CI 的 ubuntu/windows 镜像没有全局身份，macOS 有，只靠本机通过会掩盖问题。
- **Related**：[../CONTRIBUTING.md](../CONTRIBUTING.md)、[../docs/specification/SPEC.md](../docs/specification/SPEC.md)。

当前已实现：
- `integration/`：A01–A08、G01–G12、L01–L10、U01–U07 与备份保留、examples 九栈；`TestFrameworkDirectoryNavigation` 动态遍历仓库，强制 SPEC §21 的八要素 README（`vcf validate docs` 只覆盖用户项目的 `.vibecoding/`，管不到框架源码树）。
- `e2e/`：`TestLifecycleWithBuiltBinary` 用真实编译产物跑 init→scan→task→git→checkpoint→integrate→validate→acceptance。
- `compatibility/`：P01–P05（LF/slash 归一、Worktree 状态、同远程交接、归属路径匹配与敏感过滤、缓存环境隔离）。
- 包内单测：`internal/task`（13×13 矩阵）、`internal/testing`（T01–T12 + 复用开关/重试上限）、`internal/collaboration`（M01–M07）、`internal/cli`（契约与退出码、C01–C14 配置生效）、`internal/git`（H01–H06 钩子门禁）、`internal/efficiency`（E01–E05 计数与并发闸门）、`internal/quality`（Q01–Q08 审计判定 + 写入校验）、`internal/intelligence`（技术栈识别与通用标记误报）、`internal/validation`、`internal/acceptance`、`scripts/packrules`。

M9 新增用例的落点：
- **C01–C14 配置生效**：`internal/cli/config_behavior_test.go`（C04/C05 在 `internal/testing/config_test.go`）。每项断言「改配置 → 行为改变」，而不是只断言配置能读写。
- **H01–H06 钩子门禁**：`internal/git/hooks_test.go`。含 `TestInstalledHookActuallyBlocksRealCommit`——构建真实 CLI、装钩子、执行真实 `git commit`，断言被拦下；不覆盖用户自有钩子由 `TestInstallUninstallNeverTouchesForeignHooks` 守住。
- **E01–E05 效率与并发**：`internal/efficiency/efficiency_test.go`、`gate_test.go`。含跨进程槽位/名额占满、TTL 过期回收、持有者名防路径穿越。
- **Q01–Q08 终局审计**：`internal/quality/quality_test.go`。重点钉住「声称 fixed 但回归非 pass 不算闭环」「P0 不可风险豁免」「pass 需证据」「三轮视角必须不同」。
- **Schema/Go 契约一致性**：`internal/config/schema_consistency_test.go` 直接读 `resources/schemas/config.schema.json` 的 enum 与数值上下界，逐值核对 `config.Validate`。已用「把 Go 上界放宽」注入验证会失败。此前 `worktree_policy` 枚举与 `agents.max_parallel`/`max_retries_same_command` 上界两边不一致，靠人工评审发现不了。

### M9 验收 ID → 测试对应

声明的 ID 必须能指到具体断言，否则 ID 本身又成空声明。

| ID | 断言内容 | 测试 |
| --- | --- | --- |
| C01 | `tasks.default_level` 决定新任务等级，显式 `--level` 覆盖 | `TestTasksDefaultLevelDrivesTaskNew` |
| C02 | `tasks.lease_minutes` 决定租约时长，显式 `--minutes` 覆盖 | `TestTasksLeaseMinutesDrivesLease` |
| C03 | `tasks.checkpoint_on_phase_end` 阶段收尾写检查点，关闭不写 | `TestCheckpointOnPhaseEndDrivesTransition` |
| C04 | `testing.allow_result_reuse=false` 真的禁用复用 | `TestAllowResultReuseFalseForcesRerun` |
| C05 | `max_retries_same_command` 拒绝盲目重试；源码变化重置；成功不残留计数 | `TestMaxRetriesSameCommandBlocksBlindRetry`、`TestRetryCounterResetsWhenSourceChanges`、`TestSuccessLeavesNoRetryCounter` |
| C06 | `run_after_change_batch=true` 时 `test run` 必须带 `--task` | `TestRunAfterChangeBatchRequiresTask` |
| C07 | `git.enabled=false` 拒绝治理操作，只读 status 不受影响 | `TestGitEnabledFalseBlocksGovernance` |
| C08 | `worktree_policy=reuse` 拒绝建 worktree；枚举与 Schema 一致 | `TestWorktreePolicyReuseBlocksWorktree`、`TestWorktreePolicyEnumMatchesSchema` |
| C09 | `auto_push_task_branches` 提交后是否推送（核对真实远程 ref） | `TestAutoPushTaskBranchesDrivesCommit` |
| C10 | `auto_integrate` 门禁通过后是否自动合并 | `TestAutoIntegrateDrivesIntegrator` |
| C11 | `incremental_project_scan=false` 强制全量，true 复用增量 | `TestIncrementalProjectScanConfigForcesFull` |
| C12 | `agents.require_disjoint_paths` 不可关闭，钳回并告警 | `TestRequireDisjointPathsCannotBeDisabled` |
| C13 | `guard check` 读取 security 三键；硬底线置 true 仍拒 | `TestSecurityGuardOpsConsultConfig` |
| C14 | `lease` 与 `collab claim` 共用并行名额，无法互相绕过 | `TestAgentQuotaSharedAcrossLeaseAndClaim` |
| H01 | 受保护分支提交被拒（6）；任务分支放行 | `TestPreCommitBlocksProtectedBranch`、`TestPreCommitAllowsTaskBranch` |
| H02 | 暂存密钥文件被拒（6） | `TestPreCommitBlocksSensitiveStagedFile` |
| H03 | 任务分支缺任务 ID 被拒；非任务分支不强加格式 | `TestCommitMsgRequiresTaskIDOnTaskBranch`、`TestCommitMsgLeavesNonTaskBranchAlone` |
| H04 | 推受保护分支 / 删远程分支 / 非快进推送被拒；快进放行 | `TestPrePushBlocksProtectedAndDeleteAndForce` |
| H05 | 不覆盖自有钩子、卸载不误删、安装幂等、尊重 `core.hooksPath`、路径转义 | `TestInstallUninstallNeverTouchesForeignHooks`、`TestInstallIsIdempotent`、`TestHooksRespectCoreHooksPath`、`TestHookScriptQuotesPathWithSpaces` |
| H06 | 真实 `git commit` 被已安装钩子拦下 | `TestInstalledHookActuallyBlocksRealCommit`、e2e `TestLifecycleWithBuiltBinary` |
| E01 | 事件真实落盘与读取；未初始化项目不写入 | `TestRecordAndEventsRoundTrip`、`TestRecordSkipsUninitializedProject`、`TestEfficiencyReportCountsRealToolCalls` |
| E02 | 重复测试计数排除缓存命中；Agent 去重；耗时累加 | `TestReportCountsRepeatedTestsNotReuse` |
| E03 | 阻塞时长成对计算；未解除按当前时间计 | `TestReportBlockedSpan`、`TestReportOpenBlockCountsUntilNow` |
| E04 | 槽位/名额占满返回锁占用（8）、TTL 过期回收、续期不超发、名字防穿越 | `TestSlotExhaustionBlocksSecondHolder`、`TestMultipleSlotsAllowParallelUpToLimit`、`TestExpiredSlotIsReclaimed`、`TestHolderLimitEnforced`、`TestSameHolderReacquireIsRenewal`、`TestExpiredHolderDoesNotConsumeQuota`、`TestHolderNameCannotEscapeLockDir` |
| E05 | 报告含全部 SPEC 指标、可追加不覆盖、resources 反映配置 | `TestMarkdownContainsAllSpecMetrics`、`TestEfficiencyWriteAppendsToReport`、`TestEfficiencyResourcesReflectConfig`、`TestReportEmptyIsZeroNotPanic` |
| Q01 | 全新审计不得 PASS，验收项初始全未执行 | `TestFreshAuditIsNotPass` |
| Q02 | 未闭环 P0/P1 或验收项 fail 判 FAIL | `TestOpenP0BlocksRelease`、`TestFailedCheckBlocks` |
| Q03 | 声称 fixed 但回归非 pass 不算闭环 | `TestFixedWithoutRegressionIsNotResolved` |
| Q04 | P0/P1 不接受风险豁免（写入即拒 + 判定层独立守住） | `TestP0CannotBeRiskAccepted` |
| Q05 | pass 需证据；not_run 需原因且降级为 CONDITIONAL | `TestPassCheckRequiresEvidence`、`TestNotRunCheckRequiresReasonAndDowngrades` |
| Q06 | 三轮视角必须不同，不足三轮降级 | `TestRoundsMustDifferAndReachThree` |
| Q07 | 未闭环 P2/P3 或已接受风险为 CONDITIONAL 并列限制 | `TestP2RiskAcceptedIsConditional`、`TestOpenP3IsConditionalNotPass` |
| Q08 | 六份交付物齐备、反映结论、缺失显式标注 | `TestRenderReportsWritesAllDeliverables`、`TestReportsMarkMissingDataExplicitly`、`TestSaveLoadRoundTrip`、`TestInvalidSeverityAndStatusRejected` |
| — | governance 现场套件：未装钩子记待办，装后转机器通过 | `TestGovernanceHooksCaseClearsAfterInstall` |

发布前自验证补的断言（不属 C/H/E/Q 编号，守的是自验证查出的三项缺陷）：

| 断言内容 | 测试 |
| --- | --- |
| `Makefile`/`pom.xml`/`package.json` 不得推出 cpp/kotlin/typescript | `TestGenericMarkersDoNotImplyOtherStacks` |
| 移除通用标记后真实 C++/Kotlin/TS 仍被识别 | `TestRealStacksStillDetectedWithoutGenericMarkers` |
| 改 severity 为非法值不得绕过 P0 门禁；非法 status/regression 不落盘 | `TestUpdateDefectRejectsInvalidEnumsAndDowngrade` |
| 接受 P2/P3 风险必须给理由 | `TestAcceptedRiskRequiresNote` |
| 首次建审计补齐 `state/audits/README.md`，不覆盖已有 | `TestNewEnsuresAuditsDirReadme` |
| `validate docs` 覆盖 `state/audits/`，目录不存在则跳过 | `TestDocsCoversAuditsDirOnlyWhenPresent` |

- `fixtures/behavior-go/`：B01–B06 行为验收的固定 Go fixture（含嵌套模块、docs、stats、cache），配套 setup 变异脚本见 docs/release/evidence/raw/。
- 安全底线用例在 `integration/init_test.go`（`TestSafetyFloorNotLoosenable`）与 `compatibility/platform_test.go`（`TestP04SensitiveInsideOwnedDir`），未单独建 `security/`。

`acceptance/ behavior/ benchmark/` 尚未建立：项目现场验收由 `internal/acceptance` 实现并由 e2e 调用；行为验收 B01–B06 以固定 fixture + 人工取证进行，报告见 docs/release/evidence/，判定见 docs/release/BEHAVIOR_ACCEPTANCE.md；无基准测试。
