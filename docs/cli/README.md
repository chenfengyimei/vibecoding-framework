# docs/cli/

- **Purpose**：CLI 契约的权威参考。实现语言可更换，契约不得破坏。
- **Responsibilities**：全局参数、统一 JSON 输出结构、退出码语义、命令面与实现状态、各命令语义要点、模式 B 降级声明。
- **Structure**：CLI.md。
- **Entry Points**：[CLI.md](CLI.md)。`vcf help` 输出是其摘要，不是替代。
- **Dependencies**：[../specification/SPEC.md](../specification/SPEC.md) 第十五章；实现见 `internal/cli`。
- **Ownership**：框架。
- **Rules**：契约破坏需 major 版本；新增/删除参数必须同步本文与 `vcf help`；不提供只解析而不生效的假参数；退出码含义以本文表格为准，实现须按错误来源分类而非匹配错误文本。
- **Related**：[../configuration/COMPATIBILITY.md](../configuration/COMPATIBILITY.md)、[../release/INSTALL.md](../release/INSTALL.md)、[../../internal/README.md](../../internal/README.md)。