# examples/typescript — TypeScript 识别示例

最小 TypeScript 项目，只用于验证 VCF 的技术栈识别与扫描（S01），不安装依赖、不联网。

## 如何被识别

- marker：`tsconfig.json` 与 `package.json` 同时命中 → `stack.language=typescript`、`confidence=high`。
- glob：`**/*.ts`、`**/*.tsx`。
- `package.json` 也是 javascript 的 marker，因此扫描会同时列出 javascript；按 toolchain 裁决规则，存在 `tsconfig.json` 与 `.ts` 时优先选用 typescript 描述。
- `PROJECT_INDEX.key_files` 角色：`package.json` = manifest，`src/index.ts` = entry，`src/index.test.ts` = test（`.test.ts` 后缀）。`tsconfig.json` 是识别 marker，当前不单独记为 key file。
- 模块：`src/` 记为 source；`node_modules/`、`dist/`、`coverage/` 被排除。

## 对应 toolchain

[resources/toolchains/typescript.json](../../resources/toolchains/typescript.json)

## 目录结构

```
typescript/
├─ package.json         name/version/scripts，无 dependencies
├─ tsconfig.json        strict + NodeNext + noEmit
├─ src/index.ts         导出 greet
└─ src/index.test.ts    node:test + node:assert
```

## 测试命令候选

- 单元：`npm test`、`vitest run`、`jest`
- 类型门禁：`tsc --noEmit`（不替代行为测试）
- 本示例脚本：`npm test` → `node --test src/index.test.ts`，使用 Node 内置测试运行器与类型剥离（Node 22.6+ 需 `--experimental-strip-types`，Node 23+ 默认开启），不引入第三方测试框架。

## 边界说明

- `devDependencies` 为空，`npm install` 不需要联网下载包；示例仅供识别与扫描，不实际构建。
- 不含敏感文件；扫描不读取密钥与环境变量内容。
- 回归验证：仓库根执行 `go test ./tests/integration/...`。