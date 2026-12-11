# 原始取证记录

- **Purpose**：保存 B01–B06 的原始执行输出，使上层十节报告可被独立审计复核。
- **Responsibilities**：逐条命令与完整 JSON、退出码、测试证据、git 事实、固定 setup 与执行脚本。
- **Structure**：`B0x-*.jsonl/json/txt`、`setup.sh`、`run-b456.sh`（见下表）。
- **Entry Points**：先看 [../README.md](../README.md) 的逐例报告，再回本目录核对原始输出。
- **Dependencies**：`tests/fixtures/behavior-go/`、构建出的 `vcf` 二进制。
- **Ownership**：框架。一经归档不改写。
- **Rules**：只记录实际发生的事实，失败、被拒绝的集成、BLOCKED 任务一律按原样保留，不美化；临时路径与时间戳属本轮环境，不是产品行为；模拟条件必须写明。
- **Related**：[../README.md](../README.md)、[../../BEHAVIOR_ACCEPTANCE.md](../../BEHAVIOR_ACCEPTANCE.md)、[../../GATE_MATRIX.md](../../GATE_MATRIX.md)。

本目录是 B01–B06 的**原始执行记录**，与上层十节报告一一对应，供审计复核。

| 文件 | 内容 |
| --- | --- |
| `B0x-commands.jsonl` | 逐条 `vcf ... --json` 命令、完整 JSON 输出与退出码 |
| `B0x-acceptance.json` | `vcf acceptance --suite all --record` 的完整报告 |
| `B0x-plan.json` / `B0x-fail.json` / `B0x-pass.json` / `B0x-reuse.json` | 测试定级与证据（含 `cache_key`、`reused_from`） |
| `B0x-integrate.json` / `B0x-integrator.json` | 集成与门禁裁决原始输出 |
| `B05-resume.json` / `B05-resume-device2.json` | 中断恢复与换设备恢复的完整状态 |
| `B0x-gitlog.txt` / `B0x-stat.txt` / `B0x-status.txt` | git 事实：提交历史、提交文件清单、残留工作区 |
| `B04-worktrees.txt` | 并行 worktree 列表 |
| `B06-guard.txt` / `B06-board.txt` | 危险操作裁决与最终看板 |
| `setup.sh` / `run-b456.sh` | 固定 setup 与执行脚本，可据此复现 |

## 复现方式

```bash
# 1. 构建 CLI
go build -o bin/vcf ./cmd/vcf
# 2. 按 setup.sh 建立用例副本（脚本内路径需按本机调整）
bash setup.sh B02 max-bug
# 3. 按 run-b456.sh 执行 B04–B06
bash run-b456.sh
```

脚本中的绝对路径为本轮执行环境（Windows，临时目录）；复现时替换 `RUN`/`VCF`/`FIX` 三个变量即可。

## 注意

- 记录中的 `evidence_dir`、临时路径、时间戳属于本轮环境，不是产品行为的一部分。
- 原始记录不做美化：失败、被拒绝的集成、BLOCKED 任务都按实际输出保留。