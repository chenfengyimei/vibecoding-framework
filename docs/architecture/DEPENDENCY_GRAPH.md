# 依赖图

```
cmd/vcf
   └─ internal/cli
        ├─ bootstrap ── workspace ── platform
        │      ├─ config ── persistence
        │      ├─ intelligence ── persistence
        │      └─ security
        ├─ task ── persistence ── platform（检查点在 task/docs.go，未单独建包）
        ├─ git ── config/platform/security（含 hooks 门禁）
        ├─ workspace ── git（LockDir 取 Git common dir）
        ├─ efficiency ── workspace/platform（事件日志 + 资源闸门）
        ├─ testing ── persistence/config/efficiency
        ├─ collaboration ── task/git/config/efficiency
        ├─ gitgov ── task/git/config/security
        ├─ update ── persistence ── platform
        ├─ validation ── config/task/git ── persistence
        ├─ acceptance ── bootstrap/validation/task/git/quality
        ├─ quality ── persistence/workspace/platform
        └─ version（无依赖；cli/bootstrap/workspace 取其常量）
```

## 规则

- 支撑包（platform/persistence/security/version）不依赖系统包。
- 聚合层（validation/acceptance/quality）可向下依赖系统包做只读判定；系统包不得反向依赖聚合层。
- 系统包之间通过明确接口协作，不形成环。`testing`/`collaboration` → `efficiency` 是资源名额协作；`workspace` → `git` 单向，`git` 不依赖 `workspace`。
- `git` 是唯一 Git 子进程出口；`task` 是唯一 task.json 写入口；`efficiency` 是唯一事件日志写入口；`quality` 是唯一 audit.json 写入口；`persistence` 是唯一 JSON 持久化原语；`version` 是 CLI/规则版本号唯一来源。
- `resources` 通过 embed.FS 被 workspace/update 读取，不反向依赖 internal。
- 纯标准库，无第三方运行时依赖。
