# VibeCoding Framework（VCF）

面向 AI 编码 Agent 的语言无关工程框架。

把 VCF 接入任意项目——Python、TypeScript、Rust、Java、Go、C#、C++、Unity 等——你的 Agent（Codex、DSH、Claude Code 或通用 Agent）即可获得统一的工程体系：项目理解、需求规划、Git 治理、智能测试、长程任务恢复、多 Agent 协作与质量保障。

用户不需要安装 Go 或 Python，也不需要自己管理 Git。

## 核心特性

- **语言无关**：不要求任何额外语言运行时；只依赖项目自身工具链与系统 Git。
- **双模式**：完整 CLI 模式（确定性自动化与安全门禁）与纯规则模式（显式降级）。
- **源码与接入分离**：用户只接入 `.vibecoding/` 与 `AGENTS.md`，不导入框架源码。
- **Git 自动化**：任务分支、Worktree、检查点提交、推送、集成、冲突报告与恢复。
- **长程任务**：`task.json` 唯一权威状态源、13 状态机、租约、检查点与跨会话恢复。
- **智能测试**：L0–L4 分级、影响分析、缓存键复用、证据落盘。
- **安全升级**：MANIFEST + SHA-256、冲突报告、备份与回滚，不覆盖项目数据。

## 快速开始

```bash
# 从 Releases 下载对应平台二进制，然后：
cd 你的项目
vcf init
vcf hooks install          # 启用 Git 层门禁（不覆盖已有钩子）
vcf acceptance --suite all # 自检治理机制是否真的生效
```

VCF 会创建 `.vibecoding/` 并在 `AGENTS.md` 中维护专属区块。启动 Agent 即可开始开发。

**本地钩子不等于远程分支保护**：钩子可被 `--no-verify` 绕过，受保护分支的最终防线须在远程仓库配置。

不安装 CLI 时，可解压规则包 `vcf-rules-vX.Y.Z.zip` 使用纯规则模式（能力降级，见规格书）。

## 文档导航

- [技术规格书](docs/specification/SPEC.md)
- [CLI 参考](docs/cli/CLI.md)
- [版本兼容矩阵](docs/configuration/COMPATIBILITY.md)
- [架构文档](docs/architecture/README.md)
- [贡献指南](CONTRIBUTING.md)

## 状态

V1.0 里程碑 M0–M8 已实现，**当前已发布版本为 v1.0.1**：六平台二进制、模式 B 规则包与 `SHA256SUMS` 见 [Releases](https://github.com/chenfengyimei/vibecoding-framework/releases/tag/v1.0.1)。规则内容与 1.0.0 相同，无需迁移；但 1.0.1 修的是二进制里的退出码契约，升级须替换可执行文件，不能只跑 `vcf update`。

**M9（v1.1.0）已实现，尚未发布。** 它补上了按规格逐项核对实现时发现的三个缺口：配置键可设置会校验却无人读取、安全底线只在 Agent 自愿调用 CLI 时生效、SPEC 要求的 S08 效率报告完全缺失。新增 `vcf hooks`（Git 层强制，已用真实 `git commit` 验证被拦下）、`vcf efficiency`（真实事件计数 + 跨进程并发闸门）、`vcf audit`（终局质量审计，结论由缺陷与证据数据推导，不可声明）。详见 [CHANGELOG.md](CHANGELOG.md) 与 [docs/release/GATE_MATRIX.md](docs/release/GATE_MATRIX.md)。

## 仓库导航

- **Purpose**：VCF 引擎、规则与规格的源码仓库，不是用户项目。
- **Responsibilities**：构建 `vcf` 二进制、发布内嵌规则、定义 CLI 契约、证明发布门禁。
- **Structure**：`cmd/` 入口、`internal/` 引擎、`resources/` 内嵌规则、`docs/` 规格与架构、`tests/` 验收套件、`examples/` 九栈样本、`scripts/` 构建期工具、`.github/` 流水线。
- **Entry Points**：[docs/specification/SPEC.md](docs/specification/SPEC.md) 是唯一基线；[docs/cli/CLI.md](docs/cli/CLI.md) 是契约；[AGENTS.md](AGENTS.md) 约束在本仓库内的工作。
- **Dependencies**：运行时仅 Go 标准库；目标机器需 git。无 Python/Node 层。
- **Ownership**：框架。用户项目的 `.vibecoding/` 与 `AGENTS.md` 由 `vcf init` 生成，与本目录树无关。
- **Rules**：每个主要目录含八要素 README（由 `tests/integration` 导航测试强制）；所有写入可审计可回滚；安全底线编译进二进制，配置只能收紧。
- **Related**：[CONTRIBUTING.md](CONTRIBUTING.md)、[docs/architecture/README.md](docs/architecture/README.md)、[docs/release/GATE_MATRIX.md](docs/release/GATE_MATRIX.md)。

## 许可证

[MIT](LICENSE)
