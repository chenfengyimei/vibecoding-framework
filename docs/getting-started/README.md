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
4. **启用 Git 门禁**：`vcf hooks install`。这一步让安全底线在 Agent 直接用原生 git 时也生效（受保护分支提交、暂存密钥、强推、删远程分支都会被拒）。已有自有钩子不会被覆盖，命令会在 `skipped` 中列出，需要你从自有钩子里调用 `vcf hooks run <name>`。
5. 自检：`vcf acceptance --suite all`。`governance` 套件会告诉你门禁、底线、并发上限是否真的生效。
6. 启动 Agent（Codex/DSH/Claude Code），读取 AGENTS.md 开始开发。

不安装 CLI：解压 `vcf-rules-vX.Y.Z.zip` 到项目，使用纯规则模式（能力降级，见 SPEC 第十九章）。

**本地钩子不等于远程分支保护。** 钩子可被 `--no-verify` 绕过，也可能因换机器缺少 CLI 而失效。受保护分支的最终防线必须在远程仓库（GitHub/GitLab 分支保护规则）配置。

## 接入已有大型项目的建议顺序

1. `vcf init` → `vcf scan`：先让框架理解项目，生成 `project/` 知识地图。此步不跑测试、不改项目结构。
2. `vcf hooks install` → `vcf acceptance --suite all`：确认门禁与底线生效，再开始交给 Agent 开发。
3. 按需在 `config/project.json` 收紧配置（并发上限、重试上限、worktree 策略）。所有键都有读取方，改了就生效；安全底线只能收紧。
4. 开发期：`vcf task new` → `vcf git start` → 开发 → `vcf test plan/run` → `vcf git commit`。Deep 任务收尾 `vcf efficiency report --task <ID> --write`。
5. 收尾/发布前：`vcf audit new` 走终局审计，三轮不同视角挖掘后 `vcf audit report`。结论由数据推导，未闭环 P0/P1 直接 FAIL。

## 框架开发者

```bash
go build ./...
go vet ./...
go test ./...
go build -o bin/vcf ./cmd/vcf
./bin/vcf version --json
```

详见 [../CONTRIBUTING.md](../../CONTRIBUTING.md) 与 [architecture/README.md](../architecture/README.md)。
