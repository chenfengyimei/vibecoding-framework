# core/ — 核心规则

## Purpose
存放 VCF 九大系统的核心工程规则（中文 Markdown），是 Agent 行为的统一约束来源，对应 SPEC 第四章 4.1。由 `vcf init` 物化到用户 `.vibecoding/core/`。

## Responsibilities
- 定义原则、启动、项目理解、需求规划、工程规范、目录标准、开发工作流。
- 定义 Git 治理（含权限矩阵）、智能测试（L0–L4 与缓存复用）、长程任务（13 状态机）。
- 定义多 Agent 协作、工具效率、上下文管理、安全底线、质量与验收。
- 每个规则文件统一九节，写明触发条件、Agent 行为、禁止行为、失败恢复、验证方法。

## Structure
```
core/
├─ README.md                  本导航（八要素）
├─ PRINCIPLES.md              核心设计原则
├─ BOOTSTRAP.md               初始化与会话启动
├─ PROJECT_INTELLIGENCE.md    S01 项目理解
├─ REQUIREMENTS.md            S02 需求与规划
├─ ENGINEERING.md             S03 工程规范
├─ DIRECTORY_STANDARDS.md     目录与导航规范
├─ DEVELOPMENT_WORKFLOW.md    统一开发工作流
├─ GIT_GOVERNANCE.md          S04 Git 治理与权限矩阵
├─ TESTING_GOVERNANCE.md      S05 智能测试 L0–L4
├─ LONG_RUNNING_TASKS.md      S06 长程任务 13 状态机
├─ MULTI_AGENT.md             S07 多 Agent 协作
├─ TOOL_EFFICIENCY.md         S08 工具与资源效率
├─ CONTEXT_MANAGEMENT.md      上下文管理
├─ SECURITY.md                安全底线
├─ QUALITY_ASSURANCE.md       S09 质量与验收
└─ MODE_B_CHECKLIST.md        模式 B 自检清单与放弃项
```

## Entry Points
- 会话启动先读 [PRINCIPLES.md](PRINCIPLES.md) 与 [BOOTSTRAP.md](BOOTSTRAP.md)，再按当前任务加载相关规则。
- 不一次性注入全部规则；按需加载（见 CONTEXT_MANAGEMENT.md）。

## Dependencies
- 引用 schemas/（task/config/test-result 等）与 toolchains/ 数据。
- 引用 templates/（REPORT/VALIDATION/CHECKPOINT 等）与 config/default.json。
- 执行层依赖 `vcf` CLI（模式 A）；模式 B 手工执行同等规则。

## Ownership
框架所有（framework-owned），提交 Git，随升级更新；不得被用户覆盖语义。见 FILE_OWNERSHIP。

## Rules
- 每个文件统一九节：Purpose / Scope / Mandatory Rules / Workflow / Decision Rules / Forbidden Operations / Failure Handling / Verification / Related Documents。
- 内容必须具体可执行，禁止只写抽象原则；引用对应 vcf 命令。
- 安全底线不可被普通配置放宽；规则不得引入 Python 依赖或要求额外运行时。
- 规则以中文为主；JSON 字段名与代码标识符用英文。

## Related
- [../README.md](../README.md)、[../adapters/README.md](../adapters/README.md)、[../schemas/README.md](../schemas/README.md)
- SPEC 第四章；docs/architecture/FILE_OWNERSHIP.md、docs/cli/CLI.md