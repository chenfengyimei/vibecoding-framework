# tests/compatibility/

- **Purpose**：跨平台与跨工作区一致性验收（P01–P05）。
- **Responsibilities**：LF 与斜杠归一（含 CRLF 检出下 MANIFEST 哈希一致）、worktree 内任务状态、经同一远程分支交接、归属路径匹配与目录内敏感文件过滤、测试缓存的环境隔离。
- **Structure**：platform_test.go。
- **Entry Points**：`go test ./tests/compatibility/ -count=1`。
- **Dependencies**：`internal/git`、`internal/gitgov`、`internal/task`、`internal/testing`、`internal/workspace`；本机 git。
- **Ownership**：框架。
- **Rules**：需要真实 Windows/macOS 语义的部分由 CI 四平台矩阵覆盖，本机只断言与平台无关的归一逻辑；用 `t.Setenv` 而非只给子进程设环境，因为 gitgov 在进程内调 git；不得用 `git.ListFiles` 之类包含未跟踪文件的接口冒充已跟踪判定。
- **Related**：[../README.md](../README.md)、[../../docs/release/GATE_MATRIX.md](../../docs/release/GATE_MATRIX.md)（GATE-09）、[../../docs/configuration/COMPATIBILITY.md](../../docs/configuration/COMPATIBILITY.md)。