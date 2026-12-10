# resources/ — 可分发框架资源

## Purpose
VCF 可分发内容的唯一来源，对应 SPEC 第三章 3.1 与第四章。通过 `embed.FS` 内嵌进 `vcf` 二进制，由 `vcf init` 物化到用户项目 `.vibecoding/`；与模式 B 规则包同源，避免 CLI 与规则漂移。

## Responsibilities
- 提供核心规则、Agent 适配、文档模板、共享 Schema、技术栈描述、默认配置与入口模板。
- 作为 framework-owned 内容的权威源，供初始化、升级与 MANIFEST 校验使用。
- 不承载用户数据（project/state/config/project.json 等由 init/Agent 生成，不在本目录）。

## Structure
```
resources/
├─ embed.go         embed.FS 声明（core adapters templates schemas toolchains config entrypoints）
├─ README.md        本导航（八要素）
├─ config/          default.json（框架默认配置，安全底线为 false）
├─ core/            15 个核心规则 + 模式 B 清单 + README（九大系统，统一九节）
├─ adapters/        codex/ dsh/ claude-code/ generic/（INSTRUCTIONS.md + capabilities.json）+ README
├─ templates/       10 个文档模板 + README（统一占位字段）
├─ schemas/         8 个 JSON Schema（draft-07）+ README
├─ toolchains/      14 个技术栈描述 + README（纯声明式）
└─ entrypoints/     AGENTS.md 区块模板 + VIBECODING_README.md 导航模板 + README
```

## Entry Points
- 引擎入口：[embed.go](embed.go) 的 `resources.FS`（`//go:embed core adapters templates schemas toolchains config entrypoints`）。
- 物化入口：`vcf init` 读取 FS 写入 `.vibecoding/`；入口模板见 [entrypoints/README.md](entrypoints/README.md)。
- 阅读入口：各子目录 README（八要素）；规则从 [core/README.md](core/README.md) 开始。

## Dependencies
- 仅 Go 标准库 `embed`；不引入第三方运行时依赖，不要求用户安装额外语言。
- 内部一致性：core/ 引用 schemas/、toolchains/、templates/、config/；adapters/ 引用 core/。
- 契约对齐：docs/specification/SPEC.md、docs/cli/CLI.md、docs/architecture/。

## Ownership
框架所有（framework-owned），提交 Git，随升级更新。每文件 SHA-256 记入 MANIFEST；升级不得覆盖用户 project/state/project.json。

## Rules
- 所有规则/文档用中文；JSON 字段名与代码标识符用英文。
- JSON 必须合法（可被 encoding/json 解析）；Schema 用 draft-07。
- 安全底线：default.json 中 allow_force_push/allow_reset_hard/delete_merged_branches/allow_production_commands/allow_external_publish 必须 false，配置只能收紧。
- 不引入 Python 依赖或要求用户安装额外运行时；toolchains 纯声明式。
- 每个子目录 README 含八要素：Purpose、Responsibilities、Structure、Entry Points、Dependencies、Ownership、Rules、Related。
- 本目录只放可分发资源；不修改 internal/cmd/docs/go.mod/根目录文件。

## Related
- [config/default.json](config/default.json)、[core/README.md](core/README.md)、[adapters/README.md](adapters/README.md)
- [templates/README.md](templates/README.md)、[schemas/README.md](schemas/README.md)、[toolchains/README.md](toolchains/README.md)、[entrypoints/README.md](entrypoints/README.md)
- SPEC 第三/四章；docs/architecture/DIRECTORY_STRUCTURE.md、DISTRIBUTION_ARCHITECTURE.md、FILE_OWNERSHIP.md