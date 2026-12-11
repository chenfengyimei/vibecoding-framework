# Changelog

本文件记录 VibeCoding Framework 的版本变化。格式遵循 Keep a Changelog，版本遵循语义化版本。

## [Unreleased]

暂无未发布变更。

## [1.1.0] - 2026-12-11

治理能力补完。CLI 与规则版本均为 `1.1.0`，状态 schema 仍为 `1`，无迁移。新增 `vcf hooks`、`vcf efficiency`、`vcf audit` 三个命令与 `acceptance --suite governance`；既有命令面与退出码语义不变（8 的含义扩展到资源名额占满）。

### Fixed
- **配置大面积空转（SPEC §11/§16 违规）**：24 个配置键中只有 4 个真正驱动行为，其余可设置、会校验、会落盘，却没有任何代码读取。`internal/task`、`internal/testing`、`internal/collaboration`、`internal/intelligence` 四个包完全不读配置。这与 1.0.0 删除假参数时确立的原则冲突——保留假契约比不提供更具误导性。本版逐项接线并补「改配置 → 行为改变」断言：
  - `tasks.default_level` → `task new` 默认等级（此前硬编码 `standard`）
  - `tasks.lease_minutes` → `lease`/`collab claim` 默认租约（此前硬编码 `120`）
  - `tasks.checkpoint_on_phase_end` → 阶段收尾状态自动写检查点
  - `testing.allow_result_reuse` → 真正禁用缓存复用
  - `testing.max_retries_same_command` → 同一代码+命令重复失败超限返回 9，源码变化后计数自然重置
  - `testing.run_after_change_batch` → 批量模式下 `test run` 必须带 `--task`
  - `git.enabled` → 关闭时拒绝治理操作，只读 `status` 不受影响
  - `git.worktree_policy` → `isolated` 时 `git start` 连带建 worktree，`reuse` 时拒绝创建；非法取值验证失败
  - `git.auto_push_task_branches` → 提交后自动推送，推送失败不影响本地提交
  - `git.auto_integrate` → 门禁通过后自动合并，关闭时只出裁决
  - `efficiency.incremental_project_scan` → 关闭时 `scan` 强制全量
  - `agents.max_parallel` → 认领任务时占用具名名额，跨进程强制
  - `security.allow_dependency_additions`/`allow_production_commands`/`allow_external_publish` → `guard check` 新增对应 op 并读取配置
- **`agents.require_disjoint_paths` 可被关闭**：路径隔离是安全底线，此前置 false 会被接受。新增反向底线 `security.SafetyFloorTrueKeys`，`Load`/`SetProjectOverride`/`Validate` 三处一致钳回 true 并告警。
- **`vcf lease acquire` 绕过并行 Agent 上限**：`lease` 与 `collab claim` 都建立所有权，但只有后者占名额，换用 `lease` 即可超限。两条路径改为共用同一份名额，续期不额外占用，释放时归还。
- **JSON Schema 与 Go 校验是两套契约**：`worktree_policy` Schema 声明 `auto|reuse|isolated`，Go 无校验；`agents.max_parallel` Schema 上界 2、`max_retries_same_command` 上界 1，Go 只校验下界。以 Schema 为准对齐，并新增 `schema_consistency_test.go` 直接读 Schema 逐值核对（已用放宽 Go 上界的注入验证会失败）。
- **终局审计门禁可被一个字段绕过**：`audit defect --bug <ID>` 走 `UpdateDefect`，而该函数不做任何校验。把 P0 的 `--severity` 改成非法值（如 `P9`）会被接受并落盘，`Evaluate` 把未知等级归入 P2/P3，结论从 **FAIL 翻成 CONDITIONAL PASS**；非法 `status`/`regression` 同样静默写入。P0/P1 的 `--status accepted` 也被接受（判定仍 FAIL，但记录里写着「已接受风险」，且返回 0，Agent 得不到拒绝反馈）。改为在写入前校验改后副本：等级/状态/回归三个枚举非法即拒，P0/P1 拒绝风险豁免，接受 P2/P3 风险必须给理由；非法修改整条不落盘，返回 2。判定层的同一条底线保留，状态被手工编辑也拦得住。
- **通用构建文件被当成语言专属证据**：`Makefile` 是 cpp 标记、`pom.xml` 是 kotlin 标记、`package.json` 是 typescript 标记，且 marker 命中即 high confidence。结果是带 Makefile 的纯 Go 项目被判 cpp、Maven Java 项目被判 kotlin、纯 JS 项目被判 typescript，把别族的构建与测试命令灌进项目地图并污染 `test plan` 候选。移除这三个非专属标记；真实 C++/Kotlin/TS 项目靠源码后缀或专属清单（`CMakeLists.txt`/`build.gradle.kts`/`tsconfig.json`）仍被识别，已补正反两向断言。
- **升级后新增审计目录缺 README**：`update apply` 只按 MANIFEST 写框架文件，而 `state/` 不在 MANIFEST 中，因此从 1.0.x 升级的项目首次 `audit new` 会建出没有 README 的 `state/audits/`，违反 SPEC §21；`validate docs` 只查固定顶层目录，缺口静默。新增 `workspace.EnsureAuditsDir` 在首次建审计时补齐目录文档（不覆盖已有内容），`validate docs` 覆盖 `state/audits/`（目录不存在则跳过，不影响未用过审计的旧项目）。
- **`config.SetProjectOverride` 硬编码 `schema_version=1`**：改用 `persistence.CurrentSchemaVersion`，避免 schema 升版时写出过期版本号。

### Added
- **`vcf hooks install|uninstall|status`（SPEC §8.8）**：把安全底线从「Agent 自愿调用 CLI」变成 Git 层强制。pre-commit 拒绝受保护分支提交与暂存密钥；commit-msg 只在任务分支上要求任务 ID；pre-push 拒绝受保护分支推送、删远程分支与非快进推送。判定逻辑在 CLI（`hooks run <name>`）以便测试覆盖，钩子文件只是薄壳。装在 `core.hooksPath` 或 Git common dir，多 worktree 共享。**已存在的非 VCF 钩子一律保留并报告，绝不覆盖**；卸载只删带 VCF 标记的文件；重复安装幂等。已用真实 `git commit` 验证被拦下。
- **`internal/efficiency`（SPEC §11）**：工程事件追加到 `runtime/logs/events.jsonl`，`vcf efficiency report` 聚合真实计数（Agent 数、工具调用、测试/复用/重复、构建、提交、推送、扫描、耗时、阻塞、瓶颈），`--write` 追加到任务 REPORT.md。缓存命中不计重复，钩子触发不计工具调用。此前 SPEC 要求的 Deep 任务效率报告完全没有实现。
- **跨进程资源闸门**：编号槽位用于重型测试/构建，具名名额用于并行 Agent，使 `max_parallel_*` 真正生效而非声明。占满返回 8；名额靠 TTL 过期回收，进程崩溃不会永久占用；持有者名收敛为安全文件名，防路径穿越。
- **`internal/quality` 与 `vcf audit`（SPEC §13.5）**：终局质量审计。缺陷按 P0–P3 登记（位置、复现、预期、实际、根因、修复、回归），17 项验收清单覆盖功能/代码/安全/稳定性/发布且初始全部 `not_run`，三轮不同视角主动挖掘。结论由数据推导：**声称 fixed 但回归不是 pass 不算闭环，P0/P1 不接受风险豁免**，挖掘不足三轮自动降级。生成六份交付物，未记录内容显式标注。
- **`acceptance --suite governance`**：判定治理机制是否真的在这个项目生效（钩子归属、安全与隔离底线、并发上限、审计阻塞）。未装钩子时 GV01 记为待办而非失败——安装是显式加固动作，`init` 不隐式写入用户 git 钩子目录。
- `state/audits/` 目录与其八要素 README；`workspace.LockDir` 统一共享锁位置。
- 规则层：BOOTSTRAP 增 12 步 Agent 启动协议与启动报告；MULTI_AGENT 增 17 种特殊情况的确定处理；GIT_GOVERNANCE 增本地钩子门禁与「本地钩子 ≠ 远程分支保护」三层区分；TOOL_EFFICIENCY 说明效率数据来源；QUALITY_ASSURANCE 增终局审计流程与分级。
- SPEC 新增第十八章 C01–C14 / H01–H06 / E01–E05 / Q01–Q08 验收用例与 M9 里程碑；§16 明确「每个声明的配置键必须有读取方」。

### Notes
- 规则内容有变更（core/ 五份文件），升级到本版需 `vcf update` **并**替换可执行文件。
- 本地钩子可被 `--no-verify` 绕过，也可能因缺少 CLI 失效；受保护分支的最终防线仍须由远程仓库权限提供。
- 跨平台 CI 已核实：run 48727918325（commit e6d8e32）五个 job（ubuntu / windows / macos-15-intel / macos-15 / cross-compile）全部成功。中途 run 48710599880 曾在 ubuntu/windows 失败——两个新增 git 测试依赖机器全局 git 身份，已改为在临时仓库内设置身份；详见 [docs/release/GATE_MATRIX.md](docs/release/GATE_MATRIX.md)。
- 发布前自验证用真实二进制在合成大型项目上跑完整生命周期，又查出并修掉三项缺陷（审计门禁可绕过、技术栈误报、升级后审计目录缺 README），详见 Fixed 与 GATE_MATRIX。
- SPEC 第十八章的 C/H/E/Q 验收 ID 与具体测试的对应表见 [tests/README.md](tests/README.md)，表中 64 个测试名已逐个核对存在。

## [1.0.1] - 2026-12-11

退出码契约修复。CLI 与规则版本均为 `1.0.1`，状态 schema 仍为 `1`；规则内容与 1.0.0 相同，无迁移。

### Fixed
- **退出码随项目路径漂移**：`classify` 对错误文本搜 `"git"` 判定 Git 失败，导致位于任何含 `git` 字样目录下的项目（如 `D:\github\myproj`）把纯文件系统前置条件错误报成 `4`（Git 操作失败）而非 `3`。改为按错误来源判定：`internal/git` 的子进程错误统一包装 `git.ErrGit`，分类用 `errors.Is`。`gitgov`/`guard` 的冲突（5）与权限阻断（6）优先级不变。
- **非法 `--repo`/`--release` 取值返回 3 而非 2**：这是用法错误，Agent 应改参数而不是重试。新增 `update.ErrInvalidArgument` 哨兵，CLI 映射为 `2`。
- 发布流水线不再用 `gh release create --generate-notes`：该参数在本次发布连续两次触发 GitHub API `HTTP 500`，去掉后同一 tag 立即创建成功。改为按 `## [<version>]` 从 CHANGELOG 抽取本版本段落作为 Release 说明，段落缺失即失败，不静默发空说明。

### Added
- `internal/version`：CLI 与规则版本号的唯一来源。此前 `internal/cli`、`internal/bootstrap`、`internal/workspace` 各硬编码一份，发版易漂移；新增测试断言 `VERSION` 文件与两个常量相等。

### Notes
- 1.0.0 的 `--repo`/路径相关退出码不符合 docs/cli/CLI.md 契约，建议升级到 1.0.1。其余命令面、目录布局、状态 schema 与 1.0.0 完全一致。
- **已发布**：<https://github.com/chenfengyimei/vibecoding-framework/releases/tag/v1.0.1>，8 个资产。CI run 48600660674 四平台全绿；Release run 48600665616 的 `build` 与 `clean-env` 全绿，`publish` 因上述 `HTTP 500` 失败后以同一批已校验产物手工发布。
- 规则包与 1.0.0 逐文件比对仅 `VERSION` 与 `MANIFEST.json` 不同，其余字节一致；已用 1.0.0 项目实测 `apply --release latest` → `rollback` 全链路，项目知识与 `config/project.json` 均保留。
- 修复在二进制里，`vcf update` 只升级规则包，**须手工替换可执行文件**。

## [1.0.0] - 2026-12-10

V1.0 首个正式版。CLI 与规则版本均为 `1.0.0`，状态 schema 为 `1`。M0–M8 全部内容随本版发布。

### Added
- `vcf update check|apply --release <tag|latest> [--repo owner/name]`：从 GitHub Release 下载规则包，按 `SHA256SUMS` 校验 SHA-256 后解压使用；拒绝非 HTTPS 资产与越界解压路径。与 `--source` 互斥。
- `--timeout` 真正生效：作用到常规 Git 命令与测试执行（fetch 固定 300s）。
- 行为验收 B01–B06 已执行：固定 fixture `tests/fixtures/behavior-go`、固定 setup 变异、逐例十节取证报告 `docs/release/evidence/`；六项判定要点均有证据，所有者已裁定 PASS。
- M8：发布流水线 `release.yml`（tag 与 VERSION 一致性校验、六目标构建、规则包、SHA256SUMS、干净容器无运行时验证、GitHub Release）；`scripts/packrules` 生成模式 B 规则包（不含 bin/，附 AGENTS 区块模板）；`docs/release/` 安装说明、GATE-01..12 判定矩阵、B01–B06 行为取证套件；`tests/e2e` 真实二进制全生命周期自举验证；`tests/compatibility` P01–P05；L09 恢复不重复已完成项。
- M8：`vcf task new|checkpoint --paths` 设置 owned_paths 白名单（此前无法通过 CLI 设置）。
- M7：统一验证引擎（validation）config/task/docs/repo/all；升级与回滚（update）MANIFEST 基线 + SHA-256 分类 + 备份保留三次 + 冲突报告与 `.new` + 失败返回备份 ID；项目现场验收（acceptance）smoke/git/tasks/upgrade 自动判定与 behavior 人工项分离、`--record` 证据落盘；`vcf validate`/`vcf update`/`vcf acceptance`；模式 B 自检清单规则；U01–U07 通过。
- M6：多 Agent 协作（collaboration）Git common dir 共享锁、claim/release、路径不相交检查、同文件冲突检测、Integrator 门禁（依赖/审核/落后/未提交）；`vcf collab`；M01–M07 通过。
- M5：智能测试治理 L0–L4 决策、影响分析、候选命令选择（toolchain 驱动）、sha256 缓存键复用与失效、证据落盘、失败不重复用；`vcf test plan|run|evidence|invalidate`；T01–T12 通过。
- M4：Git 治理（gitgov）start/preflight/commit/push/sync/integrate/recover/cleanup/worktree；权限矩阵 guard、journal、冲突报告；只提交归属路径、排除敏感文件、push 失败保留本地；`vcf git`/`vcf guard`；集成验收 G01–G12 通过。
- M3：task.json 权威状态、13 状态机与转换表、rev 乐观并发与文件锁、租约、检查点、交接、恢复、看板、归档；`vcf task`/`vcf lease` 命令；集成验收 L01–L10 通过。
- M2：intelligence 技术栈识别（14 工具链）、扫描器、PROJECT_INDEX、八张项目地图（AUTO 区块保留手写）、增量复用；`vcf scan`；init 初始扫描；集成验收 A05–A08 通过。
- M1：resources 全套（core 15 规则、adapters 4、templates 10、schemas 8、toolchains 14、config、entrypoints）。
- M1：`vcf init` 物化 .vibecoding、AGENTS 幂等合并、MANIFEST、doctor/status。
- M1：config 四级合并与安全底线收紧、`vcf config get|set|validate`、`vcf validate config`、`vcf self path|install-local`。
- M1：platform 原子写与跨平台锁、persistence JSON/schema 校验、security 敏感路径与危险操作分级。
- M1：集成验收 A01–A04 与安全底线测试通过；端到端冒烟通过。
- M0：仓库骨架、Go 模块、`vcf version` / `vcf help` 最小 CLI。
- M0：修订版技术规格书（语言无关 CLI 契约、双模式、两套目录、版本轴、工具链适配）。
- M0：CLI 参考、版本兼容矩阵、架构文档全套、目录导航机制。
- M0：三平台 CI 工作流（windows / ubuntu / macos amd64+arm64）与六目标交叉编译校验。

### Removed
- 移除 `--no-color` 与 `--yes`：输出无 ANSI 颜色、命令无交互确认，二者只被解析而不产生任何效果。保留假契约比不提供更具误导性；传入按未知参数处理（退出码 2）。

### Fixed
- 规则包解压的绝对路径判定在 Windows 上失效（`filepath.IsAbs` 对根相对路径返回 false）；改为按规范化路径元素判定，并覆盖盘符前缀。
- CI 标签退役：`macos-13`（2025-12-08 停止支持）导致 job 永久排队、`macos-14`（2026-11-02 移除）直接报 configuration not supported；改用 `macos-15-intel`（最后一个 x86_64 镜像）+ `macos-15`（arm64），保住双架构覆盖。
- CI action 主版本过旧触发 Node 20 弃用告警：checkout/setup-go/upload-artifact 升 v7、download-artifact 升 v8；纯标准库无 `go.sum` 却开启依赖缓存，改为关闭；CI 测试统一 `-count=1`，不依赖热缓存。
- CI Windows 暴露：源码检出即被转成 CRLF，`embed.FS` 嵌入 CRLF，各平台构建产出的 MANIFEST 哈希不一致；新增仓库根 `.gitattributes`（`eol=lf`）并在物化时把 `.md/.json/.txt` 归一为 LF 后再写入与计算哈希。
- CI ubuntu/windows 暴露：兼容性测试只给子进程设置 git 身份，而 gitgov 在进程内调用 git；改用 `t.Setenv`，全量在 `GIT_CONFIG_GLOBAL/SYSTEM=/dev/null` 下通过。
- 集成前置条件失败时泄漏 journal，误报可恢复状态（acceptance GT04）；journal 改为前置检查之后写入，checkout 失败即清除。
- 集成/门禁的脏判定语义定稿：已跟踪的项目源码改动阻断（会被 checkout 覆盖），未跟踪文件不阻断也不提交，`AGENTS.md` 共同管理不计入。
- 行为验收 B01–B03 暴露：`monorepo` 仅凭单个 `go.mod` 即命中，单模块项目被误判并混入 pnpm/turbo/nx/cargo 测试命令；toolchain detect 新增 `min_matches`，monorepo 设为 2。
- 行为验收 B01 暴露：CLI 变更清单沿用被 TrimSpace 破坏的 porcelain 首行，路径首字符被截断（`docs/` → `ocs/`）；改用逐文件清单，并排除 `.vibecoding/` 以免框架自身文件抬高测试等级。
- 行为验收 B03 暴露：`acceptance_criteria`、`completed_items`、`remaining_items`、`current_phase`、`test_level` 只读不写，长程进度无法记录；新增 `task.Update` 与 `--criteria/--completed/--remaining/--phase/--test-level`。
- 行为验收 B03 暴露：测试证据从不回写 `test_evidence_refs`，Integrator 证据校验永远失败；`testing.Record` 现回写并去重。
- 行为验收 B03 暴露：检查点提交把 SHA 写回 task.json，导致 Integrator 永远判脏、`git integrate` 无法切分支；门禁只判定项目源码，集成前只提交引擎状态，遇未提交用户改动仍拒绝。
- 行为验收 B03 暴露：Windows `core.autocrlf=true` 检出时把框架文件转为 CRLF，MANIFEST 全部 SHA-256 失配；物化 `.vibecoding/.gitattributes`（`* -text`）固定 LF。
- 归属白名单只做精确文件匹配，目录归属在增量修改下失效；改为逐文件判定 + 目录前缀匹配，分隔符归一，大小写按平台放宽。
- 未跟踪目录被整体 `git add` 会绕过敏感文件过滤；改用 `status --porcelain -z --untracked-files=all` 展开到文件后逐个过滤。
- `git.run` 的 TrimSpace 会破坏 porcelain 首字段前导空格；新增不裁剪的原始输出通道。
- `git worktree` 无法复用 `git start` 已创建的分支；分支已存在时改为检出而非新建。
- `validate docs` 强制要求可选目录 `bin/README.md`，导致模式 B 规则包永远校验失败；改为按目录存在性检查。
- 备份 ID 为秒级时间戳，同秒两次升级会覆盖同一恢复点；改为冲突时追加序号。

### Notes
- CLI 与规则版本自 1.0.0 起为正式版；`-dev` 后缀仅用于开发期构建，不作为发布物。
- 退出码 `1` 保留为内部错误（规格书 §15.7 未占用），已在 CLI.md 声明。
- 发布判定为 **PASS**：GATE-01..12 全部有证据（GATE-09 由发布 commit 的 CI run 48591792937 四平台全绿佐证；GATE-12 由所有者于 2026-12-10 裁定接受 B01–B06 取证）。
- **已发布**：tag `v1.0.0` 触发 Release run 48594016438，`build`/`clean-env`/`publish` 三 job 全绿；干净容器（仅 git/unzip，无 go/python/node）跑通生命周期与模式 B 规则包解压。产物 8 个资产见 <https://github.com/chenfengyimei/vibecoding-framework/releases/tag/v1.0.0>。剩余未执行项（真机模式 B 人工核对、真实会话崩溃与长时循环、跨网络远程认证）清单见 docs/release/GATE_MATRIX.md。