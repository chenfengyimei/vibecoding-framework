# examples/ — 各语言接入示例

- **Purpose**：为 S01 项目理解提供九个最小、合法、可识别的示例项目，作为技术栈识别、扫描、PROJECT_INDEX 与地图生成的真实样本与回归 fixture（SPEC 第三章 3.1、第五章、第十七章 M2）。
- **Responsibilities**：以真实清单（manifest）+ 入口/测试文件覆盖 python/typescript/javascript/rust/go/java/csharp/cpp/monorepo；验证 marker 与 glob 两级识别、confidence 判定、生成目录排除与敏感文件不入库；不承担构建、发布或运行职责。
- **Structure**：

```
examples/
├─ README.md            本导航（八要素）
├─ python/              pyproject.toml + src/demo/{__init__,main}.py + tests/test_main.py
├─ typescript/          package.json + tsconfig.json + src/{index.ts,index.test.ts}
├─ javascript/          package.json + src/{index.js,index.test.js}
├─ rust/                Cargo.toml + src/{lib.rs,main.rs}
├─ go/                  go.mod + main.go + main_test.go（独立嵌套 module）
├─ java/                pom.xml + src/main/java/App.java + src/test/java/AppTest.java
├─ csharp/              Demo.csproj + Program.cs
├─ cpp/                 CMakeLists.txt + src/main.cpp
└─ monorepo/            package.json + pyproject.toml + packages/a/{package.json,index.ts} + packages/b/{pyproject.toml,main.py}
```

每个子目录另有中文 `README.md`，说明识别依据、对应 toolchain 与测试命令候选。

- **Entry Points**：示例自身不作为服务运行；识别入口是 `internal/intelligence.Scan` / `DetectStacks`（读取 `resources/toolchains/*.json`）；回归入口是 [tests/integration/examples_test.go](../tests/integration/examples_test.go)，命令 `go test ./tests/integration/...`。
- **Dependencies**：只依赖嵌入资源 `resources/toolchains/*.json` 与 `internal/intelligence`、`internal/security`；示例本身零第三方依赖、不联网下载。`examples/go` 是独立 module，不被仓库根 `go build ./...` / `go test ./...` 计入。
- **Ownership**：框架所有（framework-owned），随仓库提交。示例目录只保留清单、源码、测试与 README；扫描产生的 `.vibecoding/` 属于本地生成物，测试结束后清理，不提交。
- **Rules**：清单必须合法（`go.mod` 含 module 与 go 版本；`Cargo.toml` 含 `[package]` name/version/edition；`package.json` 含 name/version；`pom.xml` 含基本坐标；`CMakeLists.txt` 含 `cmake_minimum_required` 与 `project`；`Demo.csproj` 含 `Project Sdk`）；不引入需要联网的依赖；不放置 `.env`、`*.key`、`credentials` 等敏感文件；命令一律是候选，按各子目录 README 与 toolchain 选择，禁止假设统一命令；新增或调整示例必须同步本 README、子目录 README 与 `tests/integration/examples_test.go`。
- **Related**：[SPEC 第五章 S01 项目理解](../docs/specification/SPEC.md)、[resources/toolchains/README.md](../resources/toolchains/README.md)、[internal/README.md](../internal/README.md)、[tests/README.md](../tests/README.md)、[docs/architecture/DIRECTORY_STRUCTURE.md](../docs/architecture/DIRECTORY_STRUCTURE.md)。

## 九个示例与预期识别结果

| 目录 | 预期技术栈 | 识别依据 | 对应 toolchain |
| --- | --- | --- | --- |
| [python/](python/README.md) | python（high） | marker `pyproject.toml`；glob `**/*.py` | python.json |
| [typescript/](typescript/README.md) | typescript（high，伴随 javascript） | marker `tsconfig.json` + `package.json`；glob `**/*.ts` | typescript.json |
| [javascript/](javascript/README.md) | javascript（high，伴随 typescript） | marker `package.json`；glob `**/*.js`；无 tsconfig/`.ts` | javascript.json |
| [rust/](rust/README.md) | rust（high） | marker `Cargo.toml`；glob `**/*.rs` | rust.json |
| [go/](go/README.md) | go（high） | marker `go.mod`；glob `**/*.go` | go.json |
| [java/](java/README.md) | java（high） | marker `pom.xml`；glob `**/*.java` | java.json |
| [csharp/](csharp/README.md) | csharp（medium） | glob `**/*.csproj`、`**/*.cs`；无 global.json 等 marker | csharp.json |
| [cpp/](cpp/README.md) | cpp（high） | marker `CMakeLists.txt`；glob `**/*.cpp` | cpp.json |
| [monorepo/](monorepo/README.md) | typescript + python（high）、monorepo（medium） | 根 marker `package.json` + `pyproject.toml`；monorepo glob `**/package.json`、`**/pyproject.toml` | monorepo.json + typescript.json + python.json |

`package.json` 同为 typescript 与 javascript 的 marker，`pyproject.toml`/`Cargo.toml`/`go.mod`/`pom.xml` 同时命中 monorepo 的 glob，因此单栈示例的扫描结果可能包含相邻栈；裁决优先级见 [resources/toolchains/README.md](../resources/toolchains/README.md)（TS 优先 JS、Unity 优先 C#、Kotlin 优先 Java）。断言只要求上表中的预期栈存在，不排斥其他命中。

## 已知限制

`intelligence.ListProjectFiles` 把全部 toolchain 的 `exclude` 合并为一份全局排除名单，而 `csharp.json` 的 `exclude` 含 NuGet 的 `packages` 目录，因此 `monorepo/packages/` 下的子包文件当前被整体跳过（子包清单与入口不进 `key_files`）。monorepo 示例保留要求的子包布局，并在根补一份 `pyproject.toml`（uv workspace 根清单，成员指向 `packages/b`）以保证 python 仍被识别为 high；细节与框架修复建议见 [monorepo/README.md](monorepo/README.md)。