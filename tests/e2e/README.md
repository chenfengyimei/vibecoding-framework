# tests/e2e/

- **Purpose**：用真实编译出的二进制自举验证全生命周期，覆盖进程内测试测不到的 CLI 边界。
- **Responsibilities**：`TestLifecycleWithBuiltBinary` 编译 `cmd/vcf`，在临时项目上串起 init→scan→task→git start/commit/push→checkpoint→integrate→validate→acceptance，并断言退出码与 JSON 形状。
- **Structure**：lifecycle_test.go。
- **Entry Points**：`go test ./tests/e2e/ -count=1`。
- **Dependencies**：`cmd/vcf`（构建）、本机 git 与 Go 工具链；远程用本地 bare 仓库。
- **Ownership**：框架。
- **Rules**：必须调用真实二进制而非直接调 `cli.Run`，否则测不到参数解析与退出码映射；只在临时目录操作；CI 上与本机同样使用 `-count=1`，不依赖热缓存。
- **Related**：[../README.md](../README.md)、[../integration/README.md](../integration/README.md)、[../../docs/cli/CLI.md](../../docs/cli/CLI.md)。