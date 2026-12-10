# 贡献指南

## 环境要求

- Go 1.23+（仅框架开发者需要；最终用户不需要）。
- Git 2.30+（Worktree 与 porcelain 输出依赖）。
- 可选：GoReleaser（仅发布构建期使用）。

## 构建与测试

```bash
go build ./...
go vet ./...
go test ./...
go build -o bin/vcf ./cmd/vcf
./bin/vcf version --json
```

- 小范围验证：`go test ./internal/<pkg>/...`。
- 集成测试位于 `tests/`，使用临时目录与本地 bare 仓库，不触碰真实项目。
- 不跳过测试、不放宽断言、不缩短被测超时来换取通过。

## 代码规范

- 纯 Go 标准库；禁止第三方运行时依赖。
- 包按九大系统划分（见 docs/architecture/MODULE_BOUNDARIES.md）；只为实际功能建包。
- 默认不写注释；仅在 WHY 非显而易见时写一行。
- 文件写入统一走 `internal/platform` 的原子写；Git 调用统一走 `internal/git`。

## 文档规范

- 中文为主；代码标识符、提交信息用英文。
- 每个主要目录维护 README.md 八要素。
- 目录结构变化时同步 `docs/architecture/DIRECTORY_STRUCTURE.md`。

## 分支与提交

- 主干 `main`；任务分支 `vcf/<task-id>-<slug>`。
- Conventional Commits：`feat(scope): ...`、`fix(scope): ...`、`docs(scope): ...`。
- 一个提交一个完整逻辑单元；不混入无关修改。

## 提交 PR

1. 本地通过 `go vet ./... && go test ./...`。
2. 更新相关文档与 CHANGELOG。
3. 使用 PR 模板说明动机、改动、测试证据与风险。
4. 未经所有者授权，不推送、不发布 Release。

## 安全

发现安全问题请按 [SECURITY.md](SECURITY.md) 私下报告，不要公开提 Issue。
