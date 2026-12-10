# ENGINEERING — 工程规范（S03）

## Purpose
定义通用工程规范与技术栈适配规则，对应 SPEC 第十二章。保证代码组织一致，且不把某一语言规范强加于其他技术栈。

## Scope
命名、目录职责、模块边界、依赖方向、公共接口、数据模型、配置、环境变量、异常、日志、类型、并发安全、资源生命周期、迁移、第三方依赖、构建部署。

## Mandatory Rules
- 初始化按 toolchains 识别技术栈并建立专属规范；不得将 Python 项目规范强制应用到其他技术栈。
- 新增文件前判断：是否已有同职责目录/同功能模块/应入现有模块/需新模块/是否破坏依赖方向。
- 依赖方向必须单向、可审计；公共接口变化视为高风险（触发 L3）。
- 配置与密钥分离；不硬编码凭证；异常与日志遵循项目既有约定。
- 第三方依赖先判断现有依赖是否满足，再评估必要性/兼容性/锁文件/理由/审批（见 SECURITY.md）。

## Workflow
1. 读 DEVELOPMENT_GUIDE 与相关模块地图，确认既有规范。
2. 新增/修改代码前做归属判断，确定落入哪个模块与目录。
3. 实现后做整体 Diff 审查，检查命名/边界/依赖方向/类型/异常。
4. `vcf validate repo` 校验工程与目录规范一致性。

## Decision Rules
- 是否新建模块：已有同职责模块优先复用；确需新模块才创建，并更新地图。
- 是否重构：禁止为整齐随意重构整个目录；只在任务范围内做必要调整。
- 公共接口/数据模型/迁移变化 → 标记高风险，提升测试等级。

## Forbidden Operations
- 禁止跨技术栈套用统一规范（如强制 Python 风格到 Go/Rust）。
- 禁止破坏依赖方向或引入循环依赖。
- 禁止为整齐而大规模无关重构。

## Failure Handling
- 规范冲突 → 记录到 DECISIONS.md，按项目既有约定优先，必要时阻塞。
- 校验失败 → 按 `vcf validate` 输出针对性修复，不放宽断言。

## Verification
- `vcf validate repo` / `vcf validate docs` 检查规范与导航一致性。
- 整体 Diff 审查确认无无关修改、无依赖方向破坏。

## Related Documents
- [DIRECTORY_STANDARDS.md](DIRECTORY_STANDARDS.md)、[SECURITY.md](SECURITY.md)、[QUALITY_ASSURANCE.md](QUALITY_ASSURANCE.md)、[PROJECT_INTELLIGENCE.md](PROJECT_INTELLIGENCE.md)
- SPEC 第十二章；toolchains/*.json；project/DEVELOPMENT_GUIDE