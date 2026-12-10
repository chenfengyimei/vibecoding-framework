# 依赖图

```
cmd/vcf
   └─ internal/cli
        ├─ bootstrap ── workspace ── platform
        │      ├─ config ── persistence
        │      ├─ intelligence ── persistence
        │      └─ security
        ├─ task ── persistence ── platform
        │      └─ checkpoint ── git
        ├─ git ── platform ── security
        ├─ testing ── persistence
        ├─ collaboration ── task ── git
        ├─ update ── persistence ── platform
        ├─ validation ── config/task/git ── persistence
        ├─ acceptance ── bootstrap/validation/task/git
        └─ quality ── validation
```

## 规则

- 支撑包（platform/persistence/security）不依赖系统包。
- 聚合层（validation/acceptance/quality）可向下依赖系统包做只读判定；系统包不得反向依赖聚合层。
- 系统包之间通过明确接口协作，不形成环。
- `git` 是唯一 Git 子进程出口；`task` 是唯一 task.json 写入口；`persistence` 是唯一 JSON 持久化原语。
- `resources` 通过 embed.FS 被 workspace/update 读取，不反向依赖 internal。
- 纯标准库，无第三方运行时依赖。
