<!-- 模板：本文件由 vcf init 物化为用户项目的 .vibecoding/README.md（导航入口）。按需加载，不复制全部规范。 -->
# .vibecoding/ — VibeCoding Framework 接入导航

## Purpose
本目录是 VCF 在你项目中的接入点。开发前先读本文件，再按当前任务按需加载相关规则。框架不替代 Agent 推理，只统一工程行为、持久化状态、约束安全底线。

## Responsibilities
- 提供核心规则、Agent 适配、模板、共享 Schema、技术栈描述与配置。
- 保存项目知识（project/）、任务状态（state/）与本地运行时（runtime/）。
- 支持两种运行模式：A（有 `vcf` CLI，机器判定）与 B（无 CLI，手工维护并显式降级）。

## Structure
```
.vibecoding/
├─ README.md VERSION MANIFEST.json .gitignore
├─ core/            核心规则（九大系统）
├─ adapters/        codex/ dsh/ claude-code/ generic/
├─ templates/       TASK PLAN PROGRESS CHECKPOINT HANDOFF DECISION VALIDATION REVIEW BLOCKER REPORT
├─ schemas/         config task checkpoint manifest project-index test-result handoff toolchain
├─ toolchains/      generic python javascript typescript rust go java kotlin csharp cpp swift dart unity monorepo
├─ config/          default.json（框架）project.json（项目）local.json（设备，不提交）
├─ project/         项目知识中心（地图与 PROJECT_INDEX.json）
├─ state/           tasks/ integrations/ reports/ archive/ WORKBOARD.md
├─ runtime/         cache/ locks/ logs/ temporary/ backups/ downloads（不提交）
└─ bin/             可选本地 CLI（默认不提交）
```

## Entry Points
- 会话启动顺序：根 AGENTS.md 的 VCF 区块 → 本文件 → 框架版本（VERSION）→ Git 分支 → 未完成任务 → task.json → CHECKPOINT → PROGRESS → 核对代码与 Commit → 恢复状态。
- 按需加载：先读 core/PRINCIPLES.md 与 core/BOOTSTRAP.md，再按当前任务加载相关 core 规则与当前 Agent 的 adapters/<agent>/INSTRUCTIONS.md，不一次性注入全部。
- 模式 A：用 `vcf doctor`/`vcf status` 确认环境；框架操作走 `vcf` 子命令。
- 模式 B：无 CLI，按规则手工维护 task.json 与 Git，并显式声明放弃项。

## Dependencies
- 仅需项目自身工具链与系统 Git；不要求安装 Python/Go 等额外运行时。
- core/ 规则引用 schemas/、toolchains/、templates/、config/。
- 模式 A 依赖 `vcf` 二进制（可选 `vcf self install-local` 复制到 bin/）。

## Ownership
- 框架所有（可升级）：core/ adapters/ templates/ schemas/ toolchains/ config/default.json README VERSION MANIFEST。
- 用户/Agent（不覆盖）：config/project.json、project/、state/。
- 设备本地（不提交）：config/local.json、runtime/、bin/。
- 根 AGENTS.md 共同管理，仅维护 VCF 区块。

## Rules
- 双模式：A 机器判定；B 降级判定（规则存在+自检、人工 git 证据、无缓存、依赖 CHECKPOINT 自述、无锁、声明未验证、人工 diff、仅规则禁止）。B 必须显式声明放弃项，禁止宣称与 A 等价。
- 安全底线不可被普通配置放宽：禁止 force push/reset --hard/clean/删除未合并分支；配置只能收紧。
- 按任务测试，不按每次文件修改测试；不无理由重复已通过测试。
- 升级不覆盖 project/state/project.json；AGENTS.md 只更新 VCF 区块。
- 每个主要目录含 README 八要素；目录结构变化同步导航。

## Related
- core/PRINCIPLES.md、core/BOOTSTRAP.md、core/DEVELOPMENT_WORKFLOW.md
- adapters/<agent>/INSTRUCTIONS.md、schemas/、toolchains/、templates/
- 框架规格：docs/specification/SPEC.md（随源码分发，不在用户项目内）