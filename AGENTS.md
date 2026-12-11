# AGENTS.md — VCF 框架自身开发规范

本文件约束在 VibeCoding Framework 源码仓库内工作的 AI Agent 与开发者。用户项目中的 AGENTS.md 由 `vcf init` 生成，与本文件无关。

## 必读

1. [docs/specification/SPEC.md](docs/specification/SPEC.md) — 唯一规格基线。
2. [docs/architecture/README.md](docs/architecture/README.md) — 架构与目录导航。
3. [CONTRIBUTING.md](CONTRIBUTING.md) — 构建、测试与提交规范。

## 强制规则

- 引擎使用 Go 纯标准库，禁止引入第三方运行时依赖；构建期工具（如 GoReleaser）不受此限。
- 不引入 Python 脚本层，不要求用户安装任何额外语言运行时。
- `internal/` 按九大系统划分；只为实际功能建包，不建空壳。
- 每个主要目录维护 `README.md`，包含八要素：Purpose、Responsibilities、Structure、Entry Points、Dependencies、Ownership、Rules、Related。目录结构变化时同步更新导航文档。
- 所有文件写入必须可审计、可回滚；禁止静默覆盖用户数据。
- 安全底线（force push、reset --hard、clean、删除未合并分支）编译进二进制，配置只能收紧不能放宽。
- 文档以中文为主；代码标识符与提交信息使用英文。

## 测试纪律

- 每个小步骤只运行相关测试：`go test ./internal/<pkg>/...`。
- 跨包改动覆盖调用方；里程碑收尾运行 `go vet ./... && go test ./...`。
- 集成测试使用临时目录与本地 bare 仓库，不触碰真实项目。
- 不跳过测试、不放宽断言来换取通过。

## Git 规范

- 分支：`main` 为主干；任务分支 `vcf/<task-id>-<slug>`。
- 提交：Conventional Commits，`type(scope): message`。
- 未经所有者明确授权，不推送、不创建远程仓库、不发布 Release。

## 当前里程碑

M0–M9 已实现。当前**已发布**版本为 **v1.0.1**（退出码契约修复；规则内容同 1.0.0，无迁移）。**v1.1.0（M9）已实现但尚未发布**：配置全量接线、Git 钩子门禁、效率报告与并发闸门、终局质量审计；规则内容有变更，升级需同时替换二进制。待接入真实大型项目验证后再打 tag。进度见 CHANGELOG.md 与 [docs/release/GATE_MATRIX.md](docs/release/GATE_MATRIX.md)。

新增配置键时必须同时落地读取方与「改配置 → 行为改变」的测试。只校验不消费的键是假契约。
