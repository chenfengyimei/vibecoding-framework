# examples/monorepo — 多包仓库识别示例

最小多包仓库：根 npm workspaces + 根 Python 工作区清单 + TypeScript 子包 `packages/a` + Python 子包 `packages/b`。只用于验证 VCF 的技术栈识别与扫描（S01），不安装依赖、不联网。

## 如何被识别

- typescript：根 `package.json` 命中 marker → `confidence=high`（`package.json` 同为 javascript 的 marker，故 javascript 一并命中）。
- python：根 `pyproject.toml` 命中 marker → `confidence=high`。
- monorepo：glob `**/package.json`、`**/pyproject.toml` 命中 → `stack.language=monorepo`、`confidence=medium`。若补 `pnpm-workspace.yaml`、`turbo.json`、`nx.json`、`lerna.json`、`rush.json` 或 `go.work` 任一 marker，则升为 high。
- `PROJECT_INDEX.key_files` 角色：`package.json`、`pyproject.toml` = manifest。子包清单与入口见下方「已知限制」。
- 模块：`packages/` 是 monorepo toolchain 声明的 source/test 目录；`node_modules/`、`dist/`、`.turbo/`、`.nx/`、`target/` 被排除。

## 对应 toolchain

- 编排：[resources/toolchains/monorepo.json](../../resources/toolchains/monorepo.json)
- 子包：[resources/toolchains/typescript.json](../../resources/toolchains/typescript.json)、[resources/toolchains/python.json](../../resources/toolchains/python.json)

## 目录结构

```
monorepo/
├─ package.json                  根 npm 清单，workspaces = ["packages/a"]
├─ pyproject.toml                根 Python 工作区清单，members = ["packages/b"]
├─ packages/a/package.json       TypeScript 子包清单
├─ packages/a/index.ts           TypeScript 子包入口
├─ packages/b/pyproject.toml     Python 子包清单
└─ packages/b/main.py            Python 子包入口
```

## 测试命令候选

- 编排层：`pnpm -r test`、`npm test --workspaces`、`turbo run test`、`nx run-many -t test`
- 本示例根脚本：`npm test` → `npm test --workspaces --if-present`（子包未声明 test 脚本时跳过，不联网）
- 子包按自身 toolchain 选择：`packages/a` 用 typescript 候选（`npm test`/`vitest run`/`jest`），`packages/b` 用 python 候选（`pytest -q`/`python -m unittest discover`）。
- monorepo 只负责范围与编排：按受影响包定向测试，禁止默认全仓全量。

## 已知限制（当前扫描器行为）

`intelligence.ListProjectFiles` 会把**全部** toolchain 的 `exclude` 合并成一份全局排除名单，而 `csharp.json` 的 `exclude` 含 NuGet 的 `packages` 目录，因此本示例 `packages/` 下的子包文件当前被整体跳过：扫描只看到根 `package.json`、根 `pyproject.toml` 与 README。

- 影响：子包清单/入口不会进入 `key_files`，`packages` 模块也不出现在 `modules`；typescript 与 python 仍由根清单识别为 high。
- 本示例的应对：保留任务要求的 `packages/a`、`packages/b` 布局，同时在根补一份 `pyproject.toml`（uv workspace 根清单，成员指向 `packages/b`），使 python 识别不依赖被排除的子包路径。
- 建议的框架修复（不在本示例范围内）：排除名单按已识别技术栈裁剪，或把 `packages` 这类歧义目录限定为 `csharp` 专属排除，避免误伤 monorepo 子包。

## 边界说明

- 所有清单零第三方依赖，不需要联网；示例仅供识别与扫描，不实际构建。
- 不含敏感文件；扫描不读取密钥与环境变量内容。
- 回归验证：仓库根执行 `go test ./tests/integration/...`。