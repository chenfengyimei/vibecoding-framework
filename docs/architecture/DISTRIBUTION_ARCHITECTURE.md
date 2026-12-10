# 发布与接入架构

## 发布物（每个 Release）

| 产物 | 说明 |
| --- | --- |
| vcf-windows-amd64.exe / vcf-windows-arm64.exe | Windows 二进制 |
| vcf-darwin-amd64 / vcf-darwin-arm64 | macOS 二进制 |
| vcf-linux-amd64 / vcf-linux-arm64 | Linux 二进制 |
| SHA256SUMS | 全部产物校验和 |
| vcf-rules-v<规则版本>.zip | 模式 B 规则包（不含 bin） |
| MANIFEST.json | 文件清单与 SHA-256 |

二进制内嵌 resources（embed.FS），与规则包同源。构建期使用 GoReleaser（仅 CI 工具，运行时零依赖）；离线备选 scripts/release。

## 接入路径

- **模式 A**：下载对应平台二进制 → `vcf init` → 物化 .vibecoding/ + AGENTS 区块 → Agent 开发。
- **模式 B**：解压 vcf-rules zip → Agent 按规则手工维护状态与 Git（显式降级）。
- **混合升级**：模式 B 安装 CLI 后 `vcf init --mode a`，task.json 同 schema 不迁移。
- **本地二进制**：可选 `vcf self install-local` 复制到 .vibecoding/bin/，默认不提交。

## 更新通道

`vcf update check` 对比 CLI/规则版本与 Release 清单；`apply` 下载 → SHA-256 校验 → 备份（三次）→ 原子替换 framework-owned → MANIFEST → validate；`rollback` 仅恢复 framework-owned。支持 `--source <目录|zip>` 离线更新。

## 版本与签名

CLI/规则/状态 schema 三轴独立（见 COMPATIBILITY.md）。V1.0 提供 SHA-256；代码签名（cosign/minisign）、scoop/homebrew 留 V1.1。
