# 数据流

## 持久化分类

| 数据 | 位置 | 提交 Git | 写入者 |
| --- | --- | --- | --- |
| 框架规则/模板/schema/toolchain | .vibecoding/{core,adapters,templates,schemas,toolchains} | 是 | update（framework-owned） |
| 默认配置 | config/default.json | 是 | update |
| 项目配置 | config/project.json | 是 | 用户/Agent |
| 设备配置 | config/local.json | 否 | 本地 |
| 项目知识 | project/ | 是 | intelligence/Agent |
| 任务状态 | state/tasks/*/task.json | 是 | task（唯一写入口） |
| 测试证据 | state/tasks/*/VALIDATION.md + runtime/cache/testing | 是/否 | testing |
| 本地缓存/锁/日志/备份 | runtime/ | 否 | platform/各包 |
| 共享锁 | git common dir/vcf/locks | 否 | collaboration |

## 关键流

- **init**：resources(embed) → workspace 物化 → config 生成 → intelligence 扫描 → project/ 地图 → MANIFEST。
- **task**：Agent 请求 → cli → task 状态机校验 → persistence 原子写（rev）→ checkpoint → git 提交 owned_paths。
- **test**：diff → testing 影响分析 → toolchains/TEST_MAP 命令 → 执行 → 证据 + 缓存键 → VALIDATION.md。
- **update**：release/本地源 → SHA-256 校验 → 备份 → 原子替换 framework-owned → MANIFEST → validate。

## 原子性与并发

写入统一 tmp → fsync → rename；task.json 带 rev 乐观并发 + 文件锁；冲突生成报告而非静默覆盖。
