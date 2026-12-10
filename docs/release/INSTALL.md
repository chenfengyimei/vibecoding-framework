# 安装与接入

VCF 不要求安装 Go、Python、Node 或任何额外运行时。只需要目标项目自身的开发环境，以及 `git`。

## 一、模式 A：安装 CLI（推荐）

### 1. 下载二进制

从 [GitHub Releases](https://github.com/chenfengyimei/vibecoding-framework/releases/latest) 下载对应平台文件，校验 SHA-256 后放入 `PATH`（当前正式版 `v1.0.1`）：

| 平台 | 文件 |
| --- | --- |
| Windows x64 | `vcf-windows-amd64.exe` |
| Windows ARM64 | `vcf-windows-arm64.exe` |
| macOS Intel | `vcf-darwin-amd64` |
| macOS Apple Silicon | `vcf-darwin-arm64` |
| Linux x64 | `vcf-linux-amd64` |
| Linux ARM64 | `vcf-linux-arm64` |

```bash
# macOS / Linux
sha256sum -c SHA256SUMS --ignore-missing
chmod +x vcf-darwin-arm64
mv vcf-darwin-arm64 /usr/local/bin/vcf
```

```powershell
# Windows（PowerShell）
Get-FileHash .\vcf-windows-amd64.exe -Algorithm SHA256
# 与 SHA256SUMS 中对应行比对后，重命名为 vcf.exe 并放入 PATH
```

### 2. 接入项目

```bash
cd your-project
vcf init --git-init        # 已有 Git 仓库时省略 --git-init
vcf status --json
vcf scan
vcf validate all
vcf acceptance --suite all --record
```

`vcf init` 只做两件事：写入 `.vibecoding/`，以及在 `AGENTS.md` 中维护 `<!-- VCF:BEGIN -->` 区块。原有内容与目录结构不变，重复执行幂等。

`--git-init` 仅在你明确授权时初始化 Git 仓库；不加该参数不会创建仓库。

### 3. 可选：项目内本地二进制

```bash
vcf self install-local     # 复制到 .vibecoding/bin/，已被 .gitignore 排除
```

## 二、模式 B：只用规则包（无 CLI）

下载 `vcf-rules-v<X.Y.Z>.zip`，解压到项目根目录，得到 `.vibecoding/`（不含 `bin/`）。

压缩包内的 `AGENTS.vcf-block.md` 是 AGENTS 区块模板：**把它的内容合并进你自己的 `AGENTS.md`**，不要直接覆盖已有文件。

模式 B 放弃原子写、文件锁与租约、状态机强制、Git 权限阻断、测试缓存复用、MANIFEST 校验、升级冲突检测与回滚。逐项自检见 `.vibecoding/core/MODE_B_CHECKLIST.md`。禁止把模式 B 描述为与模式 A 等价。

安装 CLI 后执行 `vcf init --mode a` 即可升级为混合运行，`task.json` 保持同一 schema，无需迁移。

## 三、升级与回滚（模式 A）

直接从 Release 升级（推荐）：

```bash
vcf update check --release latest          # 先看变更分类，不写入
vcf update apply --release latest          # 下载 → SHA-256 校验 → 备份 → 替换
vcf update apply --release v1.0.0          # 指定版本
vcf update rollback --backup-id <id>
```

离线或自定义来源：

```bash
vcf update check --source /path/to/extracted/.vibecoding
vcf update apply --source /path/to/extracted/.vibecoding
```

- `--release` 从 GitHub Releases 取规则包，按 `SHA256SUMS` 校验 SHA-256 后解压；校验不通过即拒绝，不落盘。`--repo owner/name` 可覆盖默认仓库。
- `update` 只升级规则包，**不替换 CLI 二进制**。修复若落在引擎里（如 1.0.1 的退出码修复），必须按第一节手工下载并覆盖 `PATH` 中的二进制。
- `--release` 与 `--source` 互斥；`--source` 是解压后的规则包目录（含 `MANIFEST.json`）。
- 升级只处理 framework-owned 文件；`config/project.json`、`project/`、`state/` 与项目源码不被覆盖。
- 双方都修改同一框架文件时保留你的版本，新版暂存为 `<file>.new`，并生成冲突报告，命令返回 5。
- 备份保留最近三次，位于 `.vibecoding/runtime/backups/`；升级中途失败会返回备份 ID 供回滚。
- 不带 `--backup-id` 执行 `rollback` 会列出可用备份。

## 四、从源码构建（仅框架开发者）

```bash
go build -o bin/vcf ./cmd/vcf
go run ./scripts/packrules            # 生成 dist/vcf-rules-v<VERSION>.zip
go vet ./... && go test ./...
```

## 五、常见问题

- **`vcf validate repo` 失败**：项目不是 Git 仓库。确认授权后执行 `vcf init --git-init`。
- **`vcf git push` 返回 4**：远程不可达或认证失败，本地 commit 已保留，修复远程后重试。
- **`vcf guard check` 返回 6**：危险操作被安全底线硬阻断，配置无法放宽。
- **`vcf acceptance` 返回 9**：按输出中 FAIL 项修复；MANUAL 项需人工取证，不计入自动化结论。