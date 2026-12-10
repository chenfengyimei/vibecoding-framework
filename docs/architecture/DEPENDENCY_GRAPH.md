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
        ├─ validation ── config ── persistence
        └─ quality ── validation
```

## 规则

- 支撑包（platform/persistence/security/validation）不依赖系统包。
- 系统包之间通过明确接口协作，不形成环。
- `git` 是唯一 Git 子进程出口；`task` 是唯一 task.json 写入口；`persistence` 是唯一 JSON 持久化原语。
- `resources` 通过 embed.FS 被 workspace/update 读取，不反向依赖 internal。
- 纯标准库，无第三方运行时依赖。
