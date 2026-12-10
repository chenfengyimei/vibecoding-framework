# examples/javascript — JavaScript 识别示例

最小纯 JavaScript 项目，只用于验证 VCF 的技术栈识别与扫描（S01），不安装依赖、不联网。

## 如何被识别

- marker：`package.json` 命中 → `stack.language=javascript`、`confidence=high`。
- glob：`**/*.js`、`**/*.jsx`、`**/*.mjs`、`**/*.cjs`。
- 本示例刻意不含 `tsconfig.json` 与 `.ts` 文件：`package.json` 同为 typescript 的 marker，扫描结果会同时出现 typescript，按 toolchain 裁决规则（无 tsconfig/大量 .ts 时选用 javascript 描述）本示例代表纯 JS 项目。
- `PROJECT_INDEX.key_files` 角色：`package.json` = manifest，`src/index.js` = entry；`src/index.test.js` 由 toolchain 的 `test.globs`（`**/*.test.js`）供 S05 使用。
- 模块：`src/` 记为 source；`node_modules/`、`dist/`、`coverage/` 被排除。

## 对应 toolchain

[resources/toolchains/javascript.json](../../resources/toolchains/javascript.json)

## 目录结构

```
javascript/
├─ package.json        name/version/scripts，无 dependencies
├─ src/index.js        导出 greet
└─ src/index.test.js   node:test + node:assert
```

## 测试命令候选

- 单元：`npm test`、`jest`、`vitest run`、`mocha`
- 本示例离线可跑：`npm test` → `node --test`（Node 18+ 内置测试运行器，自动发现 `*.test.js`，无需安装任何包）

## 边界说明

- 无 `dependencies`/`devDependencies`，不需要联网下载；示例仅供识别与扫描，不实际构建。
- 不含敏感文件；扫描不读取密钥与环境变量内容。
- 回归验证：仓库根执行 `go test ./tests/integration/...`。