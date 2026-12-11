# docs/specification/

- **Purpose**：存放唯一规格基线，所有实现与验收以它为准。
- **Responsibilities**：定义产品目标、九大系统、两套目录、状态机、Git 权限矩阵、测试分级、CLI 契约、配置优先级、里程碑、验收用例与发布门禁。
- **Structure**：SPEC.md（二十一章 + 结论）。
- **Entry Points**：[SPEC.md](SPEC.md)。争议时以本文件裁决，不以实现或文档自述反推规格。
- **Dependencies**：被 [../cli/CLI.md](../cli/CLI.md)、[../architecture/README.md](../architecture/README.md)、[../release/GATE_MATRIX.md](../release/GATE_MATRIX.md) 引用。
- **Ownership**：框架。修订需所有者确认。
- **Rules**：规格是唯一基线，实现不得反向定义契约；修改规格必须同步 CLI 参考、兼容矩阵与门禁矩阵；不得用文档完成度代替功能完成度（§19）。
- **Related**：[../README.md](../README.md)、[../../AGENTS.md](../../AGENTS.md)、[../../CHANGELOG.md](../../CHANGELOG.md)。