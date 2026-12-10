# toolchains/ — 技术栈描述

## Purpose
存放各技术栈的声明式描述文件，对应 SPEC 第四章 4.5 与第十二章。供 S01 识别与 S05 测试影响分析使用，不要求安装对应语言。

## Responsibilities
- 描述识别依据、常见目录、依赖管理、构建命令识别、测试框架识别、静态分析、生成目录排除、测试影响分析方法。
- 纯声明式数据：只有实际开发/构建/测试时才需要项目自身工具链。
- generic 为未知技术栈回退；禁止内置假设所有项目使用同一命令。

## Structure
```
toolchains/
├─ README.md       本导航（八要素）
├─ generic.json    未知技术栈回退（命令为空，须从项目发现）
├─ python.json     javascript.json   typescript.json
├─ rust.json       go.json           java.json
├─ kotlin.json     csharp.json       cpp.json
├─ swift.json      dart.json         unity.json
└─ monorepo.json   多包/工作区编排（按受影响包定向测试）
```
每个 JSON 字段：name、detect{markers[],globs[]}、dirs{source[],test[],build[]}、dependency_managers[]、build_commands[]、test{frameworks[],commands{unit,integration,e2e},dirs[],globs[]}、static_analysis[]、exclude[]、impact_hints[]。

## Entry Points
- 识别：intelligence 按 detect.markers/globs 命中选择 toolchain，写入 PROJECT_INDEX.tech_stack。
- 测试：`vcf test plan` 按 toolchains + TEST_MAP 计算 L0–L4 与命令。

## Dependencies
- 结构受 schemas/toolchain.schema.json 约束。
- 被 core/PROJECT_INTELLIGENCE.md、core/TESTING_GOVERNANCE.md 引用。
- 无运行时依赖；命令为候选，按项目实际清单选择。

## Ownership
框架所有（framework-owned），提交 Git，随升级更新。新增技术栈只增 JSON，不改框架。

## Rules
- 纯声明式，不要求安装对应语言或额外运行时。
- 命令为候选列表，禁止假设统一命令；generic 命令为空，须从项目清单/README/CI 发现。
- 多栈命中按 markers/globs 裁决（TS 优先 JS，Unity 优先 C#，Kotlin 优先 Java）。
- exclude 必须覆盖生成目录（build/dist/target/node_modules 等），不计入源指纹。
- JSON 字段名用英文；impact_hints 用中文。

## Related
- [../README.md](../README.md)、[../schemas/README.md](../schemas/README.md)、[../core/README.md](../core/README.md)
- SPEC 第四/五/九/十二章；schemas/toolchain.schema.json