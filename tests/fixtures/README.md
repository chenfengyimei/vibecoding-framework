# tests/fixtures/

- **Purpose**：存放验收用的固定样本项目，保证不同轮次、不同 Agent 面对同一初始状态。
- **Responsibilities**：为行为验收提供可复现的起点；样本内容刻意包含会触发误判的结构（如嵌套模块），用于暴露真实缺陷。
- **Structure**：behavior-go/（B01–B06 用的 Go 样本：go.mod、docs/、stats/、cache/、README.md）。
- **Entry Points**：由 `docs/release/evidence/raw/` 的 setup 脚本复制到临时目录后使用；不被 Go 测试直接编译。
- **Dependencies**：无运行时依赖；样本自身是一个独立 Go 模块，不参与本仓库 `go test ./...`。
- **Ownership**：框架。
- **Rules**：样本是**输入**不是被测代码，修改样本等于改变验收基准，必须同步更新取证报告；样本目录内的 README 描述样本项目本身，不套用框架导航八要素；不得放真实密钥或用户数据。
- **Related**：[../README.md](../README.md)、[../../docs/release/BEHAVIOR_ACCEPTANCE.md](../../docs/release/BEHAVIOR_ACCEPTANCE.md)、[../../docs/release/evidence/README.md](../../docs/release/evidence/README.md)。