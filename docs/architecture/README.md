# 架构文档导航

本目录记录 VCF 框架自身的架构。目录结构变化时必须同步更新，普通业务代码修改不触发重写。`vcf validate docs` 检查一致性。

| 文档 | 内容 |
| --- | --- |
| [SYSTEM_ARCHITECTURE.md](SYSTEM_ARCHITECTURE.md) | 五层架构与运行关系 |
| [DIRECTORY_STRUCTURE.md](DIRECTORY_STRUCTURE.md) | 源码与接入两套目录 |
| [MODULE_BOUNDARIES.md](MODULE_BOUNDARIES.md) | internal 包职责与边界 |
| [DEPENDENCY_GRAPH.md](DEPENDENCY_GRAPH.md) | 包依赖方向 |
| [DATA_FLOW.md](DATA_FLOW.md) | 数据流与持久化 |
| [EXECUTION_FLOW.md](EXECUTION_FLOW.md) | 命令执行流程 |
| [FILE_OWNERSHIP.md](FILE_OWNERSHIP.md) | 文件所有权与更新规则 |
| [DISTRIBUTION_ARCHITECTURE.md](DISTRIBUTION_ARCHITECTURE.md) | 发布与接入架构 |

规格基线见 [../specification/SPEC.md](../specification/SPEC.md)。
