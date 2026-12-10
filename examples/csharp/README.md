# examples/csharp — C# 识别示例

最小 .NET 控制台项目，只用于验证 VCF 的技术栈识别与扫描（S01），无 PackageReference、不联网还原。

## 如何被识别

- glob：`**/*.csproj` 与 `**/*.cs` 命中 → `stack.language=csharp`、`confidence=medium`。
- marker 为 `global.json`、`Directory.Build.props`、`nuget.config`；本示例不含这三者，因此是 glob 命中（medium）而非 high。补任一 marker 即可升为 high。
- `PROJECT_INDEX.key_files` 角色：`Program.cs` = entry；`Demo.csproj` 是识别依据，当前不在 manifest 名单内。
- 模块：根目录文件计入统计；`bin/`、`obj/`、`artifacts/`、`.vs/`、`packages/` 被排除。
- Unity 项目（含 `Assets/`、`ProjectSettings/`）应优先选用 unity 描述，本示例不是 Unity 项目。

## 对应 toolchain

[resources/toolchains/csharp.json](../../resources/toolchains/csharp.json)

## 目录结构

```
csharp/
├─ Demo.csproj    Project Sdk="Microsoft.NET.Sdk"，net8.0，Exe
└─ Program.cs     Greet + Main 入口
```

## 测试命令候选

- 单元：`dotnet test`、`dotnet test --filter Category=Unit`
- 集成：`dotnet test --filter Category=Integration`
- 本示例未附带测试项目（无 xunit/nunit/mstest 依赖）；离线自检可执行 `dotnet run`，输出 `Hello, VCF!`。
- 命令为候选，须按解决方案实际测试框架与 filter 约定选择。

## 边界说明

- 无 `<PackageReference>`，不需要访问 NuGet；示例仅供识别与扫描，不实际构建。
- 不含敏感文件；扫描不读取密钥与环境变量内容。
- 回归验证：仓库根执行 `go test ./tests/integration/...`。