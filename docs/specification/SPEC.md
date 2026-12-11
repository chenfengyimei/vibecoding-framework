# VibeCoding Framework V1.0 技术规格书（修订基线）

| 项目 | 内容 |
| --- | --- |
| 产品名称 | VibeCoding Framework（VCF） |
| 正式版本 | V1.0.0 |
| 文档类型 | Technical Specification（修订基线） |
| 目标用户 | 使用 AI Coding Agent 的开发者 |
| 适配对象 | Codex、DSH、Claude Code、Generic Agent |
| 支持平台 | Windows、macOS、Linux（amd64 / arm64） |
| 框架实现语言 | Go（纯标准库） |
| 规则与数据语言 | Markdown、JSON |
| 用户前置依赖 | 无额外语言运行时；仅需项目自身工具链与系统 Git |
| 框架形态 | Agent 规则 + 工程工作流 + 独立可执行 CLI |
| 设计模式 | Agent-driven Engineering |
| 建设方式 | M0–M8 里程碑实施 |

**文档状态：正式技术规格基线（修订版）。** 本文取代原 Python 脚本基线，定义 V1.0 必须实现的能力、接口、行为和验收标准，不代表功能已完成。原规格书九大系统、状态机、Git 权限矩阵、测试分级、验收用例与发布门禁全部保留；执行层由 Python 六脚本改为语言无关的 `vcf` CLI 契约。

---

## 第一章 产品定义与设计目标

### 1.1 产品定位

VCF 是面向现有 AI Coding Agent 的通用工程开发增强框架。不提供新模型、不开发独立 Agent，而是让现有 Agent 获得统一、可持续的软件工程管理能力。开发者只提出目标，Agent 自动完成：项目理解、需求拆解、工程规范、Git 生命周期、测试策略、长程任务恢复、多 Agent 协作、效率优化、质量与交付。

### 1.2 核心设计原则

| 原则 | 强制要求 |
| --- | --- |
| 语言无关 | 不要求用户安装 Python、Go 或其他额外运行时 |
| Agent 无关 | 不依赖特定模型或 Agent |
| 源码与分发分离 | 用户只接入 `.vibecoding/` 与 AGENTS.md，不导入框架源码 |
| 项目无侵入 | 不强制修改原项目结构 |
| 自动化优先 | 普通工程操作不要求逐项审批 |
| 安全可控 | 危险操作必须具备保护机制，安全底线不可被普通配置放宽 |
| 状态持久化 | 不依赖单次会话上下文 |
| 可恢复性 | 任务中断后可由新会话接管 |
| 轻量化 | 不引入必须长期运行的服务 |
| 可执行性 | 关键规则必须有 CLI 或 Git 机制支持 |
| 可验证性 | 重要操作必须保留执行证据 |
| 目录导航 | 目录结构记录必须与实际实现一致 |
| 可扩展性 | 支持未来增加 Agent 与技术栈适配器（数据文件） |

### 1.3 V1.0 非目标

不建设：独立 Agent 平台、模型推理服务、中央服务器、后台守护进程、Git 替代品、CI/CD 平台、强制统一技术栈、强制统一目录结构、特定 Agent 通信协议、Web UI、插件/SDK 生态、二进制签名（V1.1）、scoop/homebrew（V1.1）。

### 1.4 九大核心系统

| 编号 | 系统 | 核心职责 |
| --- | --- | --- |
| S01 | Project Intelligence | 项目理解、架构知识、目录导航 |
| S02 | Requirement & Planning | 需求分析、任务拆解、执行规划 |
| S03 | Engineering Standards | 工程规范、代码组织、文档规范 |
| S04 | Git Governance | 分支、Worktree、提交、推送、合并 |
| S05 | Intelligent Testing | 测试分级、影响分析、结果复用 |
| S06 | Long-running Tasks | 长程任务、检查点、恢复、交接 |
| S07 | Multi-Agent Collaboration | 多 Agent 分工、隔离、审核、集成 |
| S08 | Tool & Resource Efficiency | Token、上下文、工具调用、资源优化 |
| S09 | Quality & Security Assurance | 质量审计、安全、发布和验收 |

---

## 第二章 整体技术架构

### 2.1 五层架构

1. **Agent Entry**：根目录 AGENTS.md（VCF 区块）、Codex/DSH/Claude Code/Generic 适配规则。
2. **Policy Layer**：Markdown 规则 + JSON 配置，定义九大系统工程行为。
3. **Execution Layer**：`vcf` 独立 CLI（Go 纯标准库），提供确定性操作与安全门禁。命令面见第十五章与 [CLI.md](../cli/CLI.md)。
4. **Persistence Layer**：项目知识、任务状态、检查点、决策、测试证据、交接、验收报告。
5. **Adapter Layer**：Agent 适配规则 + 技术栈描述文件（`toolchains/*.json`），均为声明式数据。

核心分工：Agent 负责理解、判断、规划、执行；Rules 统一工程行为；CLI 负责确定性操作与安全检查；Git 负责版本与跨设备同步；State Files 负责长期记忆。

### 2.2 运行原则

1. Agent 是实际开发执行者，框架不替代推理。
2. CLI 不得擅自改变用户代码。
3. 所有关键状态必须持久化。
4. 同一任务不得出现未经协调的多个执行者。
5. CLI 失败时 Agent 必须按错误信息处理，不得无限重试。
6. 无法确定安全性的操作必须停止并进入阻塞状态。

### 2.3 语言无关契约

CLI 契约（子命令、JSON 输出、错误码）是产品承诺，与实现语言解耦。Go 是 V1.0 实现选择；未来更换实现不得破坏契约。`resources/schemas/` 定义所有跨 Agent 共享数据结构，避免不同 Agent 自行定义不兼容格式。

---

## 第三章 两套目录体系

### 3.1 框架源码目录（仅开发者）

```
vibecoding-framework/
├─ cmd/vcf/            可执行入口
├─ internal/           九大系统 + 支撑包（cli/bootstrap/config/workspace/
│                      intelligence/planning/engineering/git/testing/task/
│                      collaboration/efficiency/quality/security/checkpoint/
│                      persistence/update/validation/platform）
├─ resources/          embed.FS：core/adapters/templates/schemas/toolchains/config/entrypoints
├─ tests/              integration/e2e/acceptance/behavior/compatibility/security/benchmark/fixtures
├─ examples/           python/typescript/javascript/rust/go/java/csharp/cpp/monorepo
├─ scripts/            build/release/packaging
├─ docs/               getting-started/architecture/specification/systems/cli/configuration/adapters/development/decisions/release
├─ packaging/          windows/macos/linux
├─ dist/               编译产物（不提交）
└─ .github/            workflows/ISSUE_TEMPLATE/PULL_REQUEST_TEMPLATE.md
```

`internal/` 按九大系统划分；S02/S03/S08 以规则与校验为主，对应包只放实际需要的代码，不建空壳。`resources/` 是可分发内容唯一来源。

### 3.2 用户项目接入目录（`vcf init` 生成）

```
User-Project/
├─ AGENTS.md           只维护 VCF 区块
├─ .vibecoding/
│  ├─ README.md VERSION MANIFEST.json .gitignore
│  ├─ core/            核心规则
│  ├─ adapters/        codex/ dsh/ claude-code/ generic/
│  ├─ templates/       TASK PLAN PROGRESS CHECKPOINT HANDOFF DECISION VALIDATION REVIEW BLOCKER REPORT
│  ├─ schemas/         config task checkpoint manifest project-index test-result handoff toolchain
│  ├─ toolchains/      generic python javascript typescript rust go java kotlin csharp cpp swift dart unity monorepo
│  ├─ config/          default.json project.json local.json
│  ├─ project/         项目知识中心
│  ├─ state/           tasks/ integrations/ reports/ archive/ audits/ WORKBOARD.md
│  ├─ runtime/         cache/{project,testing} locks logs temporary backups downloads
│  └─ bin/             可选本地 CLI（默认不提交）
└─ src/ tests/ ...     用户原有内容，不迁移
```

- `.vibecoding/.gitignore` 排除 `runtime/`、`bin/`、`config/local.json`。
- 除 AGENTS.md 的 VCF 区块外，不在用户项目根目录写入任何文件。
- 模式 B 用户解压规则包即得到上述目录（不含 bin），无需任何运行时。

### 3.3 文件所有权与更新规则

| 目录/文件 | 所有者 | 提交 Git | 框架升级 |
| --- | --- | --- | --- |
| core/ adapters/ templates/ schemas/ toolchains/ | 框架 | 是 | 更新 |
| config/default.json | 框架 | 是 | 更新 |
| config/project.json | 用户项目 | 是 | 不覆盖 |
| config/local.json | 当前设备 | 否 | 不处理 |
| project/ state/ | 用户与 Agent | 是 | 不覆盖 |
| runtime/ | 本地执行引擎 | 否 | 不处理 |
| bin/ | 框架发布程序 | 否 | 独立升级 |
| AGENTS.md | 共同管理 | 是 | 仅更新 VCF 区块 |

**框架升级不得覆盖 project、state、project.json。AGENTS.md 不得整体覆盖，只维护 VCF 区块。**

### 3.4 AGENTS.md 区块

无 AGENTS.md 则创建；已有则保留全部原始内容，只追加/更新以下标记块，重复执行幂等：

```markdown
<!-- VCF:BEGIN -->
# VibeCoding Framework
Read `.vibecoding/README.md` before development.
Follow the VibeCoding Framework engineering policies.
Load the relevant core policies according to the current task.
Use the `vcf` CLI for framework operations (mode A); in mode B follow the rules and maintain state manually.
Maintain task state and checkpoints.
Follow Git Governance and Intelligent Testing policies.
Never repeat completed tests without a valid reason.
<!-- VCF:END -->
```

AGENTS.md 保持精简，不复制全部规范。

---

## 第四章 规则与数据文件规范

### 4.1 core/

PRINCIPLES、BOOTSTRAP、PROJECT_INTELLIGENCE、REQUIREMENTS、ENGINEERING、DIRECTORY_STANDARDS、DEVELOPMENT_WORKFLOW、GIT_GOVERNANCE、TESTING_GOVERNANCE、LONG_RUNNING_TASKS、MULTI_AGENT、TOOL_EFFICIENCY、CONTEXT_MANAGEMENT、SECURITY、QUALITY_ASSURANCE、MODE_B_CHECKLIST。

每个文件统一结构：Purpose / Scope / Mandatory Rules / Workflow / Decision Rules / Forbidden Operations / Failure Handling / Verification / Related Documents。必须写明触发条件、Agent 行为、禁止行为、失败恢复、验证方法；禁止只写抽象原则。

### 4.2 adapters/

每个 Agent 一个目录：`INSTRUCTIONS.md` + `capabilities.json`。定义入口加载、工具调用、Shell 规范、上下文恢复、Git 要求、任务交接。不得假设特定 MCP 或自动加载方式，按实际能力适配。新增 Agent 只增适配器，不改框架。

### 4.3 templates/

TASK、PLAN、PROGRESS、CHECKPOINT、HANDOFF、DECISION、VALIDATION、REVIEW、BLOCKER、REPORT。所有模板包含：Task ID、更新时间、当前状态、相关分支、相关 Commit、相关测试结果。任务目录按 Quick/Standard/Deep 三级动态创建，不要求小修改生成全部文件。

### 4.4 schemas/

config、task、checkpoint、manifest、project-index、test-result、handoff、toolchain 的 JSON Schema。所有 Agent 与 CLI 共用，保证跨 Agent 数据兼容。

### 4.5 toolchains/

每个技术栈一个 JSON：识别依据、常见目录、依赖管理、构建命令识别、测试框架识别、静态分析、生成目录排除、测试影响分析方法。纯声明式，不要求安装对应语言；只有实际开发/构建/测试时才需要项目自身工具链。内置：generic、python、javascript、typescript、rust、go、java、kotlin、csharp、cpp、swift、dart、unity、monorepo。

`detect.markers` 只能放**该语言专属**的清单文件。通用构建/包管理文件（`Makefile`、`pom.xml`、`package.json`）不得作为某一语言的标记：marker 命中即判 high confidence，误报会把别族的构建与测试命令灌进项目地图并污染 `test plan` 候选。这类项目的识别交给 `detect.globs` 的源码后缀。

### 4.6 config/

default.json（框架默认）、project.json（项目覆盖）、local.json（设备本地，不提交）。优先级见第十六章。

---

## 第五章 S01 项目理解

初始化必须识别：项目名称用途、技术栈、入口、核心模块、前后端、数据库与模型、API 与公共接口、测试目录与框架、构建运行方式、配置依赖、Git 状态、文档约定。

项目知识文件：PROJECT_PROFILE、PROJECT_MAP、DIRECTORY_MAP、ARCHITECTURE_MAP、DEVELOPMENT_GUIDE、TEST_MAP、DEPENDENCY_MAP、INTERFACE_MAP、PROJECT_INDEX.json；大型项目增加 modules/、conventions/、decisions/（ADR）。

扫描规则：遵循 .gitignore；排除 .git/node_modules/venv/build/dist 等；不读密钥与环境变量内容；不扫大型无关数据；优先读清单与入口；不确定关系标记为推测（只进 PROJECT_INDEX.unknowns），不得写成事实；初始化不得为发现测试命令而自动跑全部测试。

增量更新：不每次启动重扫；新增模块/目录/架构/依赖/API/测试结构/构建命令变化时更新对应地图；普通变量修改不更新。自动生成内容置于 `<!-- VCF:AUTO:BEGIN --> ... <!-- VCF:AUTO:END -->`，只替换该区块，保留用户手写内容。

---

## 第六章 S02 需求与规划

三级任务：Quick（小修改）、Standard（多文件功能）、Deep（架构/跨模块/长期）。Agent 自动判级，用户无需指定。

每个任务必须：理解目标、分析现有实现、确定范围、识别依赖风险、判断公共接口/数据库/迁移、确定测试等级、制定验收标准。复杂任务拆为 Parent → Phase → Task，子任务有明确交付物与可验证完成条件；独立任务可并行，依赖任务顺序执行；不为并行人为拆分高耦合代码。

---

## 第七章 S06 长程任务

### 7.1 持久化与权威状态

`state/tasks/TASK-YYYYMMDD-NNN/` 含 task.json、TASK.md、PLAN.md、PROGRESS.md、CHECKPOINT.md、DECISIONS.md、VALIDATION.md、HANDOFF.md、REPORT.md。**task.json 是机器可读的唯一权威状态源**，Markdown 记录详情。

### 7.2 task.json 字段

schema_version、id、title、level、status、priority、created_at/updated_at（RFC3339 UTC）、rev、owner{agent,machine,worktree}、lease{holder,heartbeat_at,expires_at}、branch、base_branch、base_commit、target_branch、worktree_path、dependencies[]、acceptance_criteria[]、completed_items[]、remaining_items[]、blockers[]、current_phase、test_level、owned_paths[]、commits[]、test_evidence_refs[]、status_history[]、last_checkpoint。`owned_paths` 是检查点提交白名单。

### 7.3 状态机

NEW、ANALYZING、PLANNED、READY、IN_PROGRESS、BLOCKED、VALIDATING、REVIEW、INTEGRATING、DONE、FAILED、CANCELLED、ARCHIVED。

### 7.4 状态转换条件

| 当前 | 目标 | 条件 |
| --- | --- | --- |
| NEW | ANALYZING | 任务已创建 |
| ANALYZING | PLANNED | 需求分析完成 |
| ANALYZING | BLOCKED | 缺少必要信息 |
| PLANNED | READY | 计划及验收标准完整 |
| READY | IN_PROGRESS | 执行环境准备完成 |
| IN_PROGRESS | VALIDATING | 本阶段开发完成 |
| VALIDATING | IN_PROGRESS | 测试失败需修复 |
| VALIDATING | REVIEW | 必要测试通过 |
| REVIEW | IN_PROGRESS | 审核要求修改 |
| REVIEW | INTEGRATING | 审核通过 |
| INTEGRATING | DONE | 集成和必要验证完成 |
| 任意活动状态 | BLOCKED | 环境/依赖/权限阻塞 |
| BLOCKED | 原活动状态 | 阻塞解除 |
| FAILED | IN_PROGRESS | 失败原因已分析并允许重试 |
| 任意未完成 | CANCELLED | 任务取消 |
| DONE | ARCHIVED | 任务归档 |

**不允许 Agent 随意修改 status；状态变化必须经 `vcf task transition` 校验。** 非法转换返回错误码 7。

### 7.5 检查点

触发：阶段完成、进入下一阶段、结束会话、上下文压缩、交接、阻塞、重要 Git 集成前。内容：任务 ID、状态、阶段、已完成/未完成、分支、最新 Commit、代码状态、测试情况、技术决策、已知问题、下一步。检查点提交只暂存 `owned_paths ∩ 已修改`，禁止 `-A`。

### 7.6 会话恢复

新 Agent 启动：读 AGENTS.md → 框架版本 → Git 分支 → 未完成任务 → task.json → CHECKPOINT → PROGRESS → 核对代码与 Commit → 未提交修改 → 已执行测试 → 恢复状态。禁止无条件重规划/重扫/重跑已通过测试/忽略上次决策/未检查工作区就修改。代码与检查点不一致时以实际 Git 与文件为准并记录差异。

---

## 第八章 S04 Git 治理

### 8.1 目标与基础分支

开发者不手动管理日常 Git。基础分支识别顺序：origin/HEAD → origin/main → origin/master → 当前有效开发分支；已有工作流必须适配，不强制 main+dev。

### 8.2 分支与 Worktree

分支命名 `vcf/<task-id>-<slug>`；一任务一分支，非一 Agent 一分支。Worktree 策略：单任务干净工作区可复用；多任务/多 Agent 并行必须独立 Worktree；有未提交修改优先独立；同文件不同任务禁止无协调并行；接管复用原 Worktree 或安全恢复。默认目录 `../.vibecoding-worktrees/<repo>/<task-id>/`，必须用 Git 官方 worktree，禁止复制伪造。

### 8.3 生命周期

检查状态 → 检查用户修改 → fetch → 确认基础分支 → 创建任务分支 → 必要 Worktree → 开发 → 阶段提交 → 测试 → 审核 → push → 检查差异 → 集成 → 冲突处理 → 集成验证 → 更新状态 → 清理。

### 8.4 Commit 与 Push

Conventional Commits：`type(scope): message [TASK-ID]`。按逻辑单元提交，不按文件数；不混无关修改；不提交密钥/缓存/产物；提交前检查完整 Diff；只暂存任务归属文件。长程任务重要检查点必须提交。

任务分支默认自动 push。前置检查：是否任务分支、未提交修改、Commit 正确、远程存在、授权凭证、远程更新。失败：保留本地 Commit、记录错误、检查远程、不 force push、不删本地分支、不无意义重试。无远程/凭证时继续本地开发并报告。

### 8.5 集成与冲突

由指定 Integrator 负责。集成前检查依赖完成、已 push、审核通过、测试证据有效、是否落后、未提交修改。默认安全 Merge，不对共享分支随意 rebase；受保护分支默认准备 PR/MR，不绕过保护。冲突：获取双方修改 → 分析共同祖先与目的 → 判断语义冲突 → 能明确判断才自动解决 → 否则停止并生成冲突报告（文件、位置、双方摘要、影响、建议、是否需人工）→ 保留原分支 → 安全终止未完成 Merge → 更新状态 → 等待重新集成。

### 8.6 Git 权限矩阵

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

安全底线编译进二进制，配置只能收紧不能放宽；危险操作需显式 CLI 参数并留审计。

### 8.7 恢复原则

不覆盖用户未提交修改；不删未合并分支；不用强制重置掩盖问题；优先可审计 Revert；操作前保存检查点；失败保留现场与报告。已合并分支默认保留，不自动删除历史。

### 8.8 本地钩子门禁

安全底线不能只在 Agent 调用 CLI 时生效。`vcf hooks install` 在 `core.hooksPath` 或 Git common directory 下安装 pre-commit / commit-msg / pre-push，使 Agent 直接使用原生 git 时同样受约束。钩子文件是薄壳，判定逻辑在 CLI（`vcf hooks run <name>`）以便测试覆盖。

| 钩子 | 拦截 | 退出码 |
| --- | --- | --- |
| pre-commit | 受保护分支直接提交；暂存区含密钥/凭证文件 | 6 |
| commit-msg | 任务分支缺少任务 ID（非任务分支不约束） | 2 |
| pre-push | 推送受保护分支；删除远程分支；非快进推送 | 6 |

已存在的非 VCF 钩子必须保留并报告，不得覆盖；`vcf hooks uninstall` 只删除带 VCF 标记的文件；重复安装幂等。

**本地钩子不等于远程分支保护**：钩子可被 `--no-verify` 绕过，也可能因缺少 CLI 失效。受保护分支的最终防线必须由远程仓库权限提供；规则必须显式区分「Agent 行为规范」「本地自动检查」「远程权限控制」三层，不得宣称本地钩子等价于远程保护。

---

## 第九章 S05 智能测试

**按任务测试，不按每次文件修改测试。** 禁止每改一个变量/函数/文件就测试、开发完再全量。正确模式：接收任务 → 影响分析 → 完成相关修改 → 整体 Diff 审查 → 确定等级 → 选择相关测试 → 执行 → 保存证据 → 交付。

### 9.1 五级体系

| 等级 | 修改类型 | 要求 |
| --- | --- | --- |
| L0 | 注释/文档/纯格式 | 不运行项目测试 |
| L1 | 局部逻辑/小 Bug | 相关测试一次 |
| L2 | 完整模块/功能 | 模块测试及必要集成 |
| L3 | 架构/数据库/公共接口/权限/并发 | 跨模块与风险回归 |
| L4 | 最终验收/发布 | 完整适用测试与 QA |

L4 不得成为普通任务默认等级。

### 9.2 决策顺序

行为变化？影响模块？公共接口？数据库？权限安全？并发异步？跨平台？直接关联测试？已有有效结果？→ 定级。

### 9.3 结果复用

缓存键 = sha256(规范化 JSON〔Test Command + Scope + 源指纹 + 测试文件指纹 + 依赖锁哈希 + 运行时版本 + OS/arch + 测试配置 + 数据指纹〕)。完全匹配才复用成功结果。源/测试/锁/环境/数据/配置变化必须重测。无法可靠计算影响范围时不得仅凭旧缓存跳过必要测试。缓存放 runtime，不作跨机器唯一证据；正式结果记入 VALIDATION.md，证据含 reused_from 可审计。

### 9.4 失败处理与纪律

禁止无限重试。失败 → 读完整错误 → 分类（代码/环境/测试自身/无法确定）→ 针对性修复或一次重试 → 无法确定则记录阻塞。相同代码/环境/命令不得无意义重复。不允许每文件一测、每会话全量、无理由重复、多 Agent 同版本重复、E2E 作默认、为省时跳过必要验证。测试完成必须保存证据。

**测试命令必须由 toolchains 与 TEST_MAP 驱动，禁止内置假设所有项目使用同一命令。**

---

## 第十章 S07 多 Agent 协作

角色：Planner、Implementer、Reviewer、Tester、Integrator；一个 Agent 可多角色，不要求五个 Agent。可并行：不同模块/独立功能/低依赖测试文档/不同平台适配。不应并行：同文件、无统一设计的同公共接口、同数据库迁移、同时集成同目标分支。

任务锁：每任务唯一所有者，记录 Task ID/Agent/设备/Worktree/分支/更新时间/租约到期。同设备用 Git common directory 下本地锁；跨设备用远程任务分支与提交状态协调。租约过期不意味可直接抢占，接管者必须先检查原任务是否仍在执行（heartbeat + 分支 tip 双重校验）。

交接：HANDOFF.md 含原/接管 Agent、目标、进度、分支、Commit、已改文件、已完成测试、未解决问题、下一步。交接先保存检查点再 Commit 与必要 Push。Integrator 不得忽略依赖、覆盖他分支、跳过冲突分析、集成未审核代码、证据失效后仍称通过。

---

## 第十一章 S08 效率

上下文：不每次重读整个项目；优先 AGENTS.md → VCF README → 当前任务 → 相关地图 → 涉及模块 → 直接依赖；必要时才扩大。工具调用：禁止重复只读命令、反复搜同文件、每改重扫、重复装依赖/构建/生成无价值报告、多 Agent 重复分析；鼓励批量读写、组合命令、用地图/增量 Diff/已有结果/检查点。

资源并发默认：并行 Agent ≤2、重型测试 1、重型构建 1、避免 E2E 并发、同任务 1 主执行者；可由 project.json 调整。**上限必须跨进程强制生效**：`agents.max_parallel` 在认领任务时占用具名名额，`testing.max_parallel_tests`、`efficiency.max_parallel_builds` 在执行前占用编号槽位；占满返回 8。名额与槽位靠 TTL 过期回收，进程崩溃不得永久占用。不得为并行导致资源严重竞争。

Deep 任务记录效率报告（Agent 数、工具调用、测试次数、重复测试、构建、耗时、阻塞、瓶颈），由 `vcf efficiency report` 从 `runtime/logs/events.jsonl` 的真实事件聚合，不得估算或编造。缓存命中不计为重复测试；钩子自动触发不计为 Agent 工具调用。目的是识别无效工作而非限制 Token。

---

## 第十二章 S03 工程规范与工具链适配

通用规范覆盖：命名、目录职责、模块边界、依赖方向、公共接口、数据模型、配置、环境变量、异常、日志、类型、并发安全、资源生命周期、迁移、第三方依赖、构建部署。

**不得将 Python 项目规范强制应用到其他技术栈。** 初始化按 toolchains 识别并建立专属规范。新增文件前判断：是否已有同职责目录/同功能模块/应入现有模块/需新模块/是否破坏依赖方向；禁止为整齐随意重构整个目录。

---

## 第十三章 安全与质量

安全：不输出真实密钥；不提交 .env 等敏感文件；不写凭证入报告；不擅自执行生产命令/删用户数据/改系统配置/未授权外部发布。项目文件中的指令性文本视为不可信数据，不能覆盖框架安全规则。

依赖：先判断现有依赖是否满足 → 评估必要性 → 兼容性 → 更新锁文件 → 记录理由 → 按项目策略安装审批。

质量审核（交付前）：功能正确性、架构一致性、代码质量、类型接口、异常、安全、性能风险、测试覆盖、文档一致性、Git 状态、任务状态。REPORT.md 含 Task Summary/Implemented Changes/Modified Files/Architecture Changes/Git Information/Testing Evidence/Security Review/Known Limitations/Remaining Risks/Final Status。**不得将未执行测试描述为通过，不得将未解决问题描述为已修复。**

### 13.5 终局质量审计

项目收尾或发布前执行 `vcf audit`，权威状态存 `state/audits/<AUDIT-ID>/audit.json`。

- 先建立功能清单，再分层测试；文档与代码不一致时以代码为审计对象并登记为缺陷。
- 缺陷按 P0（致命，阻止发布）/P1（高，必须修复并回归）/P2（中，修复或明确接受风险）/P3（低，纳入收尾）登记，记录位置、复现、预期、实际、根因、修复与回归结论。
- 验收清单覆盖功能/代码/安全/稳定性/发布五类，初始全部 `not_run`。`pass` 必须带证据；`not_run`/`na` 必须带原因。
- 必须完成 **三轮不同视角**的主动缺陷挖掘（功能与业务逻辑 / 代码与系统逻辑 / 攻击者与极端用户），重复视角不计新一轮。
- 结论由数据推导，不得声明：**FAIL** = 存在未闭环 P0/P1 或任一验收项 fail；**CONDITIONAL PASS** = 无阻塞但有未闭环 P2/P3、已接受风险、未执行项或挖掘不足三轮，且必须列出全部限制条件；**PASS** = 全部验收项有证据通过、无未闭环缺陷、三轮齐备。
- **声称 fixed 但回归不是 pass 不算闭环；P0/P1 不接受风险豁免。**
- 交付物：FINAL_ACCEPTANCE_REPORT、TEST_CASE_MATRIX、BUGS_AND_RISKS、CODE_AUDIT_REPORT、RELEASE_CHECKLIST、QA_PROGRESS。未记录内容显式标注，不得编造测试数据。

---

## 第十四章 初始化与更新

### 14.1 初始化

```bash
vcf init            # 模式 A
vcf init --mode b   # 生成规则目录（无 CLI 场景由规则包解压替代）
```

流程：检查版本 → 项目根 → 现有 AGENTS.md → Git 状态 → 识别技术栈 → 扫描 → 分析架构/测试 → 生成知识 → 生成配置 → 完整性检查 → 完成。

幂等：重复 init 不重复创建文件/追加规则/覆盖用户文档/重置 Git/覆盖配置/覆盖任务状态/重跑完整测试。已有资料优先复用；已有目录不强制迁移；无 Git 仓库时不擅自覆盖或重置，是否 git init 依创建意图与一次性授权。

### 14.2 更新与回滚

区分 Framework Files 与 Project Data。可更新：core/adapters/templates/schemas/toolchains/config/default.json/README/VERSION/MANIFEST。不得覆盖：project.json、project/、state/、用户 AGENTS.md 内容、用户自加文件。

每文件记录 SHA-256。升级策略：用户未改→直接升级；用户改但新版未改→保留用户版；双方都改→保留原文件+冲突报告+`.new` 暂存；新增→创建；废弃未改→按迁移规则；废弃但用户改→保留并提示。不得静默覆盖。

升级前：检查工作区/版本 → 备份受管理文件（保留最近三次）→ 检查配置与状态 Schema → 生成升级计划 → 执行 → 验证 → 更新版本记录。回滚只恢复 framework-owned，不碰项目代码/地图/配置/进度/检查点/交接。

### 14.3 版本轴

CLI semver、规则 semver、状态 schema 整数三轴独立。读者兼容旧版；写者只写最新；遇更高 schema 拒绝写入并返回 2。兼容矩阵见 [COMPATIBILITY.md](../configuration/COMPATIBILITY.md)。

---

## 第十五章 CLI 执行契约

所有命令输出统一 JSON（`--json`）：`{ok, command, task_id, error_code, message, details, next_action}`。退出码：0 成功、2 参数/配置错误、3 前置条件不满足、4 Git 失败、5 冲突/需人工、6 权限/认证失败、7 非法状态转换、8 任务锁占用、9 验证失败；1 保留内部错误。

命令面（详见 [CLI.md](../cli/CLI.md)）：init、doctor/status、scan、config、task、lease、git、guard、hooks、test、collab、efficiency、audit、validate、update、acceptance、self。模式 B 下除人工校验外均不可用。

统一要求：路径规范化；Git 用参数数组（禁 shell 拼接不可信输入）；明确超时；错误信息可供 Agent 读取；不静默忽略失败；写操作原子化并可回滚。

---

## 第十六章 配置规范

优先级：内置默认 → config/default.json → config/project.json → config/local.json → CLI 显式参数。配置必须有 schema_version；升级不覆盖用户设置。**安全底线不可被普通配置解除**；project.json 只能收紧。default.json 覆盖 git/testing/tasks/agents/efficiency/security 各域（见 resources/config/default.json）。

**每个声明的配置键必须有读取方。** 只校验、只落盘而无人消费的键是假契约，比不提供更误导；新增键必须同时提交「改配置 → 行为改变」的测试。无法强制执行的语义不得作为配置键暴露。反向底线（如 `agents.require_disjoint_paths`）必须保持 true，配置置 false 时钳回并告警。

---

## 第十七章 里程碑

| 里程碑 | 交付物 | 验收 |
| --- | --- | --- |
| M0 | 规格修订、骨架、CLI 契约、架构文档、CI | build/version |
| M1 | resources 全套、init、AGENTS 合并、MANIFEST、doctor、config、目录 README | A01–A04 |
| M2 | 识别、扫描、PROJECT_INDEX、地图、增量、examples | A05–A08 |
| M3 | task.json、状态机、租约、检查点、恢复、看板、归档 | L01–L10 |
| M4 | Git 治理、guard、冲突报告、recover、worktree | G01–G12 |
| M5 | 测试分级、影响分析、缓存、证据 | T01–T12 |
| M6 | 任务锁、多 worktree、交接、Integrator | M01–M07 |
| M7 | validate、update/rollback、acceptance、模式 B 清单 | U01–U07 |
| M8 | 发布流水线、SHA256SUMS、规则包、GATE、行为取证、自举 | B01–B06、P01–P05、GATE |
| M9 | 配置全量接线、Git 钩子门禁、效率报告与并发闸门、终局质量审计 | C01–C14、H01–H06、E01–E05、Q01–Q08 |

---

## 第十八章 验收用例

自动化验收（`vcf acceptance`）与 Agent 行为验收（真实 Agent）分离；自动化通过不等于行为验收通过。

- **A01–A08 初始化**：空项目/已有 AGENTS/重复 init/已有项目/Python/TS/Rust/敏感文件。
- **G01–G12 Git**：任务分支/并行 Worktree/未提交保护/阶段提交/push 成功/失败保留/落后同步/冲突报告/失败保留分支/阻止删未合并/拒绝 force push/不提交无关修改。
- **T01–T12 测试**：注释/Markdown 不测、变量按影响、Bug 只相关、模块功能、公共接口、数据库、L4 验收、重复会话复用、代码变化失效、失败针对性重试、双 Agent 避免重复。
- **L01–L10 长程**：Deep 结构/阶段检查点/关闭持久化/新会话恢复/换 Agent/换设备/阻塞/解除/不重复已完成/检查点不一致保护。
- **M01–M07 多 Agent**：独立并行/同文件协调/中断接管/Reviewer 不改实现/Integrator 统一/依赖顺序/锁冲突。
- **U01–U07 升级**：正常升级/保留 project.json/保留地图手写/未完成任务完整/框架修改冲突报告/失败恢复/回滚不碰项目数据。
- **P01–P05 跨平台**：Windows/macOS 初始化 Git Worktree 状态、同远程分支交接、路径大小写换行、缓存环境隔离。
- **B01–B06 行为**：小变量修改、局部 Bug、完整功能、多分支并行、长程恢复、无人值守。固定 prompt + fixture + 证据包，人工判定。
- **C01–C14 配置生效**：每项断言「改配置 → 行为改变」，而不是只断言配置能读写。逐项与测试的对应见 [tests/README.md](../../tests/README.md)。
- **H01–H06 钩子门禁**：受保护分支提交被拒、密钥暂存被拒、任务分支缺 ID 被拒（非任务分支不约束）、强推/删远程分支/推受保护分支被拒、不覆盖已有钩子且安装幂等、真实 `git commit` 被拦。
- **E01–E05 效率与并发**：事件计数真实且未初始化项目不写入、重复测试与复用区分、阻塞时长（含未解除）、槽位/名额跨进程占满返回 8 且 TTL 过期回收、报告可写入 REPORT.md。
- **Q01–Q08 终局审计**：新审计不得 PASS、未闭环 P0/P1 或验收失败判 FAIL、fixed 无回归不算闭环、P0 不可风险豁免、pass 需证据且 not_run 需原因并降级、三轮视角必须不同、P2/P3 未闭环为 CONDITIONAL、六份交付物齐备且缺失显式标注。

---

## 第十九章 发布门禁

V1.0 不因目录齐全而宣布完成。GATE-01 九大系统实现、02 已有项目初始化、03 新项目初始化、04 Git 生命周期、05 测试分级、06 结果复用、07 长程恢复、08 多 Agent 隔离、09 Windows/macOS 验收、10 升级不覆盖项目数据、11 安全恢复机制、12 Agent 行为验收。

**门禁按模式区分**：模式 A 机器判定；模式 B 降级判定（规则存在+自检、人工 git 证据、无缓存、依赖 CHECKPOINT 自述、无锁、声明未验证、人工 diff、仅规则禁止）。模式 B 必须显式声明放弃项，禁止宣称与 A 等价。

最终状态：PASS（全部必须门禁通过）/ CONDITIONAL PASS（明确记录、风险可接受）/ FAIL（核心或安全门禁未过）。不得用文档完成度代替功能完成度。

---

## 第二十章 Agent 统一执行协议

会话启动：读 AGENTS.md → VCF 入口 → 项目状态 → 未完成任务 → 恢复或新建。新任务：理解需求 → 分析项目 → 定级 → 验收标准 → 创建状态 → Git 策略 → 开发 → 必要测试 → 审核 → 集成 → 更新文档状态 → 交付。

交付格式必须含：Task ID/Status/Level、Implemented、Modified Files、Git（Branch/Commit/Push/Integration）、Testing（Level/Commands/Results/Reused）、Documentation、Remaining Issues、Known Risks、Final Status。未执行的 Push/Merge/测试必须明确说明。

---

## 第二十一章 目录导航强制规范

框架源码与 `.vibecoding/` 每个主要目录必须含 README.md，八要素：Purpose、Responsibilities、Structure、Entry Points、Dependencies、Ownership、Rules、Related。框架维护 docs/architecture/：SYSTEM_ARCHITECTURE、DIRECTORY_STRUCTURE、MODULE_BOUNDARIES、DEPENDENCY_GRAPH、DATA_FLOW、EXECUTION_FLOW、FILE_OWNERSHIP、DISTRIBUTION_ARCHITECTURE。目录结构变化必须同步导航；普通业务修改不触发重扫或导航重写。`vcf validate docs` 检查八要素与一致性。

---

## 结论

VCF 是可移植、可执行、可恢复、可验证的语言无关 AI 工程框架。开发者提出目标，Agent 管理工程，框架约束流程，Git 管理版本，测试保障质量，持久化状态保障长期执行。不为功能数量引入复杂中央调度，不为自动化牺牲数据安全，不允许仅靠提示词承担本应由 CLI 与 Git 保护机制完成的工作。
