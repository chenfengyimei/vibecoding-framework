# PROJECT_INTELLIGENCE — 项目理解（S01）

## Purpose
定义项目识别、扫描、知识地图与增量更新规则，对应 SPEC 第五章。让 Agent 不重读整个项目即可理解架构与测试结构。

## Scope
init 首次扫描、模块/目录/架构/依赖/API/测试结构/构建命令变化时的增量更新。普通变量修改不触发重扫。

## Mandatory Rules
- 初始化必须识别：项目名称用途、技术栈、入口、核心模块、前后端、数据库与模型、API 与公共接口、测试目录与框架、构建运行方式、配置依赖、Git 状态、文档约定。
- 扫描遵循 .gitignore；排除 .git/node_modules/venv/build/dist 等；不读密钥与环境变量内容；不扫大型无关数据；优先读清单与入口。
- 不确定关系标记为推测，只进 `PROJECT_INDEX.unknowns`，不得写成事实。
- 自动生成内容置于 `<!-- VCF:AUTO:BEGIN -->...<!-- VCF:AUTO:END -->`，只替换该区块，保留用户手写内容。
- 知识文件：PROJECT_PROFILE/PROJECT_MAP/DIRECTORY_MAP/ARCHITECTURE_MAP/DEVELOPMENT_GUIDE/TEST_MAP/DEPENDENCY_MAP/INTERFACE_MAP/PROJECT_INDEX.json；大型项目增加 modules/conventions/decisions(ADR)。

## Workflow
1. `vcf scan --full` 首次建立索引与地图（init 内触发）。
2. 命中变化触发条件 → `vcf scan --incremental` 只更新对应地图。
3. 将推测项写入 unknowns，附 resolve_hint。
4. 测试命令由 toolchains 与 TEST_MAP 驱动，写入 PROJECT_INDEX.tests。

## Decision Rules
- 是否重扫：新增模块/目录/架构/依赖/API/测试结构/构建命令变化 → 增量更新；普通变量修改 → 不更新。
- 技术栈命中多个 toolchain → 按 markers/globs 与项目清单裁决（如 TS 优先于 JS，Unity 优先于 C#）。
- 无法确定命令或关系 → 登记 unknowns，不假设。

## Forbidden Operations
- 禁止为发现测试命令而自动跑全部测试。
- 禁止读取或输出密钥/环境变量内容。
- 禁止把推测写成确定事实，禁止覆盖用户手写地图内容。

## Failure Handling
- 扫描超时/失败 → 保留已有索引，记录未完成范围，下次增量补齐。
- 地图与实现不一致 → 以实际代码为准更新地图并记录差异。

## Verification
- `vcf validate repo` 检查 PROJECT_INDEX 结构与 unknowns 边界。
- 抽查地图：自动生成内容是否仅在 VCF:AUTO 区块内。

## Related Documents
- [BOOTSTRAP.md](BOOTSTRAP.md)、[DIRECTORY_STANDARDS.md](DIRECTORY_STANDARDS.md)、[TESTING_GOVERNANCE.md](TESTING_GOVERNANCE.md)、[TOOL_EFFICIENCY.md](TOOL_EFFICIENCY.md)
- SPEC 第五章；schemas/project-index.schema.json；toolchains/*.json