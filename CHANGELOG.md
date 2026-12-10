# Changelog

本文件记录 VibeCoding Framework 的版本变化。格式遵循 Keep a Changelog，版本遵循语义化版本。

## [Unreleased]

### Added
- M0：仓库骨架、Go 模块、`vcf version` / `vcf help` 最小 CLI。
- M0：修订版技术规格书（语言无关 CLI 契约、双模式、两套目录、版本轴、工具链适配）。
- M0：CLI 参考、版本兼容矩阵、架构文档全套、目录导航机制。
- M0：三平台 CI 工作流（windows / ubuntu / macos amd64+arm64）与六目标交叉编译校验。

### Notes
- CLI 版本 `0.1.0-dev`，规则版本 `1.0.0-dev`；正式发布前不承诺接口稳定。
- 退出码 `1` 保留为内部错误（规格书 §15.7 未占用），已在 CLI.md 声明。
