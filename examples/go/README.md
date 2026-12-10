# examples/go — Go 识别示例

最小 Go module，只用于验证 VCF 的技术栈识别与扫描（S01），无第三方依赖、不联网。

## 如何被识别

- marker：`go.mod` 命中 → `stack.language=go`、`confidence=high`（`go.sum`、`go.work` 同为 marker）。
- glob：`**/*.go`。
- `PROJECT_INDEX.key_files` 角色：`go.mod` = manifest，`main.go` = entry，`main_test.go` = test（`_test.go` 后缀）。
- Go 测试与源码同目录，toolchain 的测试目录为 `.`；`bin/`、`dist/`、`vendor/` 被排除。
- 本目录是独立嵌套 module，仓库根的 `go build ./...` / `go test ./...` 不会把它计入父 module 的包列表。

## 对应 toolchain

[resources/toolchains/go.json](../../resources/toolchains/go.json)

## 目录结构

```
go/
├─ go.mod         module example.com/vcf-go-demo + go 1.23
├─ main.go        package main，greet + main
└─ main_test.go   标准库 testing
```

## 测试命令候选

- 单元：`go test ./...`、`go test -short ./...`
- 定向：`go test .`（按受影响包定向，避免默认全量）
- 门禁：`go vet ./...`（不替代行为测试）
- 本示例离线可跑：在本目录执行 `go test ./...`（无 require，不需要下载模块）

## 边界说明

- `go.mod` 不含任何 require，不需要联网；示例仅供识别与扫描。
- 不含敏感文件；扫描不读取密钥与环境变量内容。
- 回归验证：仓库根执行 `go test ./tests/integration/...`。