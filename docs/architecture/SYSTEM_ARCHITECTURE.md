# 系统架构

## 五层

1. **Agent Entry**：AGENTS.md VCF 区块 + adapters/{codex,dsh,claude-code,generic}。
2. **Policy Layer**：core/ Markdown 规则 + config/ JSON，定义九大系统行为。
3. **Execution Layer**：`vcf` CLI（Go 纯标准库），确定性操作与安全门禁。
4. **Persistence Layer**：project/ 知识、state/ 任务与证据、runtime/ 本地缓存。
5. **Adapter Layer**：adapters/（Agent）与 toolchains/（技术栈），均为声明式数据。

## 运行关系

```
Developer → Coding Agent → AGENTS.md / VCF Rules
                              │
        ┌─────────────────────┼─────────────────────┐
        ▼                     ▼                     ▼
  Project Intelligence   Task Planning      Engineering Standards
        └─────────────────────┼─────────────────────┘
                              ▼
                        Task Executor
        ┌─────────────────────┼─────────────────────┐
        ▼                     ▼                     ▼
   Git Manager           Test Manager         Agent Manager
        └─────────────────────┼─────────────────────┘
                              ▼
                     Quality Assurance → Delivery → Persistent State
```

## 分工

- Agent：理解、判断、规划、执行。
- Rules：统一工程行为。
- CLI：确定性操作、状态机校验、安全阻断、证据落盘。
- Git：版本与跨设备同步。
- State Files：长期任务记忆。

## 语言无关契约

CLI 子命令、JSON 输出、错误码是产品承诺，与实现语言解耦。Go 是 V1.0 实现选择；schemas/ 保证跨 Agent 数据兼容。
