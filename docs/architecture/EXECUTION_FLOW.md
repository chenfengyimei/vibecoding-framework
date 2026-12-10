# 执行流程

## 命令通用流程

```
vcf <cmd> [flags]
   → cli 解析全局参数与子命令
   → 前置检查（项目根、Git、版本、schema、锁）
   → 业务包执行（写操作先落 journal）
   → persistence 原子写 / git 子进程
   → 统一 Result 渲染（--json 或文本）
   → 退出码映射
```

失败：不静默忽略；返回对应错误码与 next_action；写操作失败保留现场，`recover` 依 journal 复原。

## 会话启动（Agent）

读 AGENTS.md → VCF README → 框架版本 → Git 分支 → 未完成任务 → task.json → CHECKPOINT → PROGRESS → 核对代码/Commit/未提交修改/已执行测试 → 恢复状态。

## 新任务（Agent）

理解需求 → 分析项目 → 定级 → 验收标准 → `task new` → Git 策略（`git start`）→ 开发 → `test plan/run` → 审核 → `git integrate` → 更新文档状态 → 交付报告。

## 检查点

阶段完成/结束会话/压缩/交接/阻塞/重要集成前 → `task checkpoint` → 生成 CHECKPOINT.md → 只提交 owned_paths ∩ 已修改 → 必要时 push。

## 升级

`update check` → 计划 → 备份 → `update apply`（校验+原子替换+MANIFEST+validate）→ 失败 `update rollback`（仅 framework-owned）。
