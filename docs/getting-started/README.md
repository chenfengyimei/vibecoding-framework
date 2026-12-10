# 快速开始

## 最终用户（预发布）

1. 从 Releases 下载对应平台二进制（Windows/macOS/Linux × amd64/arm64）。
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
