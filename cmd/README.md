# cmd/

- **Purpose**：可执行程序入口。
- **Responsibilities**：解析进程参数并调用 internal/cli，返回退出码。
- **Structure**：`vcf/main.go`。
- **Entry Points**：`go build ./cmd/vcf`。
- **Dependencies**：internal/cli。
- **Ownership**：框架。
- **Rules**：入口不含业务逻辑；新增二进制需同步发布流水线。
- **Related**：[internal/README.md](../internal/README.md)、[docs/cli/CLI.md](../docs/cli/CLI.md)。
