# docs/configuration/

- **Purpose**：版本轴与配置契约的说明中心。
- **Responsibilities**：三条独立版本轴（CLI semver、规则 semver、状态 schema 整数）的规则与当前兼容矩阵、兼容原则、发布物版本对应关系。
- **Structure**：COMPATIBILITY.md。
- **Entry Points**：[COMPATIBILITY.md](COMPATIBILITY.md)。具体配置项默认值见 `resources/config/default.json`。
- **Dependencies**：[../specification/SPEC.md](../specification/SPEC.md) 第十四/十六章；实现见 `internal/config`、`internal/version`。
- **Ownership**：框架。
- **Rules**：读者兼容旧 schema，写者只写最新，遇更高 schema 拒绝写入并返回 2；每次发版必须在此登记新版本行；安全底线不可被普通配置解除，project.json 只能收紧。
- **Related**：[../cli/CLI.md](../cli/CLI.md)、[../../resources/config/README.md](../../resources/config/README.md)、[../../CHANGELOG.md](../../CHANGELOG.md)。