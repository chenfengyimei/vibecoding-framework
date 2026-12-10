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

V1.0 milestones M0-M8 are implemented, CI is green on all four platforms, and GATE-01..12 all pass. Not yet released: the clean-environment check needs a tag, and the owner chose to hold publication. See [CHANGELOG.md](CHANGELOG.md) and [docs/release/GATE_MATRIX.md](docs/release/GATE_MATRIX.md).

## License

[MIT](LICENSE)
