# docs/decisions/

- **Purpose**：框架自身的架构决策记录（ADR），保存「为什么这样选」而非「做了什么」。
- **Responsibilities**：记录有长期影响、存在真实备选方案、后续可能被质疑的决策及其取舍与后果。
- **Structure**：ADR-NNNN-<slug>.md，编号递增，不复用。
- **Entry Points**：[ADR-0001-language-independent-cli.md](ADR-0001-language-independent-cli.md)（语言无关 CLI 契约）。
- **Dependencies**：[../specification/SPEC.md](../specification/SPEC.md)、[../architecture/README.md](../architecture/README.md)。
- **Ownership**：框架。
- **Rules**：ADR 一经接受不改写结论；被推翻时新增 ADR 并把旧条目标为 superseded，保留原文以便追溯；日常实现细节不写 ADR。用户项目的 ADR 在 `.vibecoding/project/decisions/`，与本目录无关。
- **Related**：[../README.md](../README.md)、[../../CHANGELOG.md](../../CHANGELOG.md)。