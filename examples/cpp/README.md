# examples/cpp — C++ 识别示例

最小 CMake 项目，只用于验证 VCF 的技术栈识别与扫描（S01），不引入第三方库、不联网。

## 如何被识别

- marker：`CMakeLists.txt` 命中 → `stack.language=cpp`、`confidence=high`（`Makefile`、`meson.build`、`conanfile.txt`、`vcpkg.json` 同为 marker）。
- glob：`**/*.cpp`、`**/*.cc`、`**/*.cxx`、`**/*.hpp`、`**/*.h`、`**/*.c`。
- `PROJECT_INDEX.key_files` 角色：`CMakeLists.txt` = manifest；`src/main.cpp` 是最小编译单元，`src/` 记为 source 模块。
- 测试目录按 toolchain 声明为 `test/`、`tests/`、`unittest/`；`build/`、`cmake-build-*/`、`out/`、`bin/` 被排除，不计入源指纹。

## 对应 toolchain

[resources/toolchains/cpp.json](../../resources/toolchains/cpp.json)

## 目录结构

```
cpp/
├─ CMakeLists.txt    cmake_minimum_required + project + add_executable + enable_testing
└─ src/main.cpp      greet + main
```

## 测试命令候选

- 单元：`ctest --test-dir build`、`make test`、`./build/tests`
- 集成：`ctest --test-dir build -R integration`
- 构建：`cmake -S . -B build` → `cmake --build build`
- 本示例用 `add_test(NAME greet COMMAND vcf_cpp_demo)` 注册 ctest 用例，不依赖 googletest/catch2，配置与构建全程离线。

## 边界说明

- 无 `find_package`/`FetchContent`/conan/vcpkg 依赖，不需要联网；示例仅供识别与扫描。
- 不含敏感文件；扫描不读取密钥与环境变量内容。
- 回归验证：仓库根执行 `go test ./tests/integration/...`。