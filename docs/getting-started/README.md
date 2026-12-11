# 快速开始

- **Purpose**：让最终用户与框架开发者各自最短路径跑起来。
- **Responsibilities**：用户侧安装与接入四步；开发者侧构建、校验、测试命令。
- **Structure**：README.md（本文）。
- **Entry Points**：最终用户看下一节；开发者看「框架开发者」节与 [../../CONTRIBUTING.md](../../CONTRIBUTING.md)。
- **Dependencies**：用户只需 git 与项目自身环境；开发者需 Go 工具链。
- **Ownership**：框架。
- **Rules**：不要求用户安装 Go/Python/Node；模式 B 必须显式声明降级，不得宣称与模式 A 等价；命令必须与 [../cli/CLI.md](../cli/CLI.md) 一致。
- **Related**：[../release/INSTALL.md](../release/INSTALL.md)、[../architecture/README.md](../architecture/README.md)、[../README.md](../README.md)。

## 最终用户

1. 从 [Releases](https://github.com/chenfengyimei/vibecoding-framework/releases/latest) 下载对应平台二进制（Windows/macOS/Linux × amd64/arm64）。
2. 校验 SHA256SUMS。
3. 进入项目：`cd your-project && vcf init`。
4. 启动 Agent（Codex/DSH/Claude Code），读取 AGENTS.md 开始开发。

不安装 CLI：解压 `vcf-rules-vX.Y.Z.zip` 到项目，使用纯规则模式（能力降级，见 SPEC 第十九章）。

## 框架开发者

```bash
go build ./...
go vet ./...
go test ./...
go build -o bin/vcf ./cmd/vcf
./bin/vcf version --json
```

详见 [../CONTRIBUTING.md](../../CONTRIBUTING.md) 与 [architecture/README.md](../architecture/README.md)。
