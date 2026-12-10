# examples/rust — Rust 识别示例

最小 Rust crate（lib + bin），只用于验证 VCF 的技术栈识别与扫描（S01），不拉取 crate、不联网。

## 如何被识别

- marker：`Cargo.toml` 命中 → `stack.language=rust`、`confidence=high`（`Cargo.lock` 同为 marker，本示例零依赖故不生成）。
- glob：`**/*.rs`。
- `PROJECT_INDEX.key_files` 角色：`Cargo.toml` = manifest，`src/lib.rs` 与 `src/main.rs` = entry。
- 模块：`src/` 记为 source，`tests/`、`benches/` 为 toolchain 声明的测试目录；`target/` 被排除，不计入源指纹。

## 对应 toolchain

[resources/toolchains/rust.json](../../resources/toolchains/rust.json)

## 目录结构

```
rust/
├─ Cargo.toml      [package] name/version/edition，[dependencies] 为空
├─ src/lib.rs      pub fn greet + #[cfg(test)] 单元测试
└─ src/main.rs     bin 入口，调用 lib
```

## 测试命令候选

- 单元：`cargo test --lib`、`cargo test`
- 集成：`cargo test --test '*'`（本示例未附带 `tests/` 目录）
- 快速门禁：`cargo check`、`cargo clippy`（不替代行为测试）
- 本示例零依赖，可离线执行：`cargo test --offline`

## 边界说明

- `[dependencies]` 为空且 `publish = false`，不需要访问 crates.io；示例仅供识别与扫描。
- 不含敏感文件；扫描不读取密钥与环境变量内容。
- 回归验证：仓库根执行 `go test ./tests/integration/...`。