# examples/java — Java 识别示例

最小 Maven 项目，只用于验证 VCF 的技术栈识别与扫描（S01），不声明第三方依赖、不联网。

## 如何被识别

- marker：`pom.xml` 命中 → `stack.language=java`、`confidence=high`（`build.gradle`、`settings.gradle`、`gradlew`、`mvnw` 同为 marker）。
- glob：`**/*.java`。
- `PROJECT_INDEX.key_files` 角色：`pom.xml` = manifest，`src/main/java/App.java` = entry。
- 测试目录按 toolchain 声明为 `src/test/java`，`AppTest.java` 由 `test.globs`（`**/*Test.java`）供 S05 影响分析使用。
- 模块：`src/` 下的文件计入模块统计；`target/`、`build/`、`out/`、`.gradle/` 被排除。

## 对应 toolchain

[resources/toolchains/java.json](../../resources/toolchains/java.json)

## 目录结构

```
java/
├─ pom.xml                        groupId/artifactId/version/packaging + 编译属性
├─ src/main/java/App.java         入口
└─ src/test/java/AppTest.java     main 方法自检（无 JUnit 依赖）
```

## 测试命令候选

- 单元：`mvn test`、`./gradlew test`
- 集成：`mvn verify -DskipUnitTests`
- 本示例离线可跑（无需 Maven 仓库）：`javac -encoding UTF-8 -d out src/main/java/App.java src/test/java/AppTest.java` 后 `java -cp out AppTest`（源码含中文注释，Windows 默认 GBK 需显式指定 UTF-8；`out/` 属生成目录，已被扫描排除）
- 若要真正使用 `mvn test`，需自行补 JUnit 依赖与 surefire 配置；本示例刻意不声明，避免联网下载。

## 边界说明

- `pom.xml` 无 `<dependencies>`，不访问 Maven Central；示例仅供识别与扫描，不实际构建。
- 不含敏感文件；扫描不读取密钥与环境变量内容。
- 回归验证：仓库根执行 `go test ./tests/integration/...`。