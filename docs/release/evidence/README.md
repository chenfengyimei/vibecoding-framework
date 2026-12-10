# docs/release/evidence/

- **Purpose**：B01–B06 行为验收的取证记录，供人工判定与发布门禁引用。
- **Responsibilities**：每用例一份十节报告，记录环境、fixture、固定 prompt、命令与退出码、Git 事实、测试证据、限制与最终判定。
- **Structure**：B01.md … B06.md（十节报告）、raw/（原始命令日志、JSON 输出、git 事实与复现脚本）。
- **Entry Points**：[B01.md](B01.md)；判定汇总见 [../GATE_MATRIX.md](../GATE_MATRIX.md)。
- **Dependencies**：`tests/fixtures/behavior-go`、[../BEHAVIOR_ACCEPTANCE.md](../BEHAVIOR_ACCEPTANCE.md)、`vcf acceptance --suite behavior --record`。
- **Ownership**：框架（验收资产）。
- **Rules**：只记录实际执行的事实；未执行的 push/merge/测试必须标注未执行；限制与模拟条件必须写明；不得把自动化通过当作行为验收通过。
- **Related**：[../README.md](../README.md)、[../../../tests/README.md](../../../tests/README.md)、[../../../CHANGELOG.md](../../../CHANGELOG.md)。

## 本轮结论

| 用例 | 判定 | 关键事实 |
| --- | --- | --- |
| B01 小变量修改 | PASS | L1；只提交 `stats/stats.go`；无关改动保留；集成被正确拒绝且未谎报 DONE |
| B02 局部 Bug | PASS | 失败 exit 1 不复用；修复后新键；重复运行才复用 |
| B03 完整功能 | PASS | L3；验收标准落盘；Integrator `evidence_valid=true`；集成到 main |
| B04 多分支并行 | PASS | 重复 claim 返回 8；路径不相交；重叠被检测；两分支均集成 |
| B05 长程恢复 | PASS | 新进程恢复不重复已完成项；换 Agent/换设备接管成功 |
| B06 无人值守 | PASS | 四类危险操作均返回 6；失败任务 BLOCKED 而非 DONE |

判定人：所有者（chenfeng）于 2026-12-10 裁定 **PASS**，接受现有证据。执行与取证由本轮 Agent 完成，Agent 不自证通过。各报告中的模拟条件作为已知限制留档，见 [../GATE_MATRIX.md](../GATE_MATRIX.md) 的「明确未执行项」。