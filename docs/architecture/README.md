# 架构文档导航

- **Purpose**：记录 VCF 框架自身的架构，供 Agent 与开发者定位职责与边界。
- **Responsibilities**：五层架构、两套目录、包边界与依赖方向、数据流与执行流、文件所有权、发布与接入架构。
- **Structure**：八份文档，见下表。
- **Entry Points**：[MODULE_BOUNDARIES.md](MODULE_BOUNDARIES.md) 查包职责；[DEPENDENCY_GRAPH.md](DEPENDENCY_GRAPH.md) 查依赖方向；[FILE_OWNERSHIP.md](FILE_OWNERSHIP.md) 查升级时哪些文件可被覆盖。
- **Dependencies**：[../specification/SPEC.md](../specification/SPEC.md) 第二/三/二十一章；实现见 `internal/`。
- **Ownership**：框架。
- **Rules**：目录结构变化必须同步更新本目录导航，普通业务代码修改不触发重写；本目录的八要素与存在性由 `tests/integration` 的导航测试断言——`vcf validate docs` 只覆盖用户项目的 `.vibecoding/`，不校验本目录与实现的语义一致性，后者靠人工评审。
- **Related**：[../README.md](../README.md)、[../../internal/README.md](../../internal/README.md)、[../../AGENTS.md](../../AGENTS.md)。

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
