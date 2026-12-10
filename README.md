# VibeCoding Framework (VCF)

A language-agnostic engineering framework for AI coding agents.

Import VCF into any project — Python, TypeScript, Rust, Java, Go, C#, C++, Unity and more — and your agent (Codex, DSH, Claude Code, or any generic agent) gets a unified engineering system: project understanding, task planning, Git governance, intelligent testing, long-running task recovery, multi-agent collaboration, and quality assurance.

You do not need to install Go or Python. You do not need to manage Git yourself.

- 中文文档：[README.zh-CN.md](README.zh-CN.md)
- Specification: [docs/specification/SPEC.md](docs/specification/SPEC.md)
- CLI reference: [docs/cli/CLI.md](docs/cli/CLI.md)

## Quick start (pre-release)

```bash
# Download the binary for your platform from Releases, then:
cd your-project
vcf init
```

VCF creates `.vibecoding/` and a managed block in `AGENTS.md`. Start your agent and begin development.

## Status

V1.0 milestones M0-M8 are implemented, CI is green on all four platforms, and GATE-01..12 all pass. **v1.0.1 is released**: six-platform binaries, the mode-B rules package, and `SHA256SUMS` are on [Releases](https://github.com/chenfengyimei/vibecoding-framework/releases/tag/v1.0.1), and the clean-environment check (no Go/Python/Node) passed in the release pipeline. Rules are unchanged from 1.0.0, so no migration — but 1.0.1 fixes exit-code contract violations in the binary, so replace the executable rather than only running `vcf update`. See [CHANGELOG.md](CHANGELOG.md) and [docs/release/GATE_MATRIX.md](docs/release/GATE_MATRIX.md).

## License

[MIT](LICENSE)
