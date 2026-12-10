# 模块边界

`internal/` 按九大系统划分，跨系统支撑包单独存在。只为实际功能建包，不建空壳。

| 包 | 系统/职责 | 边界 |
| --- | --- | --- |
| cli | 命令分发、全局参数、JSON 渲染、退出码 | 不含业务逻辑 |
| bootstrap | init 流程、环境检查、AGENTS 合并 | 编排 workspace/config/intelligence |
| config | 加载、四级合并、校验、安全底线 | 不写业务状态 |
| workspace | .vibecoding 布局、物化、路径解析 | 依赖 platform |
| intelligence | S01 识别、扫描、地图、PROJECT_INDEX | 依赖 toolchains 数据 |
| planning | S02 任务分级、验收标准校验 | 规则为主，薄实现 |
| engineering | S03 目录/命名/边界检查 | 规则为主，薄实现 |
| git | S04 Git 治理、权限矩阵、journal/recover | 唯一 Git 子进程出口 |
| testing | S05 分级、影响分析、缓存、证据 | 调度项目命令，不内建执行器 |
| task | S06 状态机、租约、检查点、看板、归档 | 唯一 task.json 写入口 |
| collaboration | S07 锁、worktree 协调、交接、Integrator | 依赖 task/git |
| efficiency | S08 资源并发限制配置 | 规则为主，薄实现 |
| quality | S09 门禁聚合、报告 | 依赖 validation |
| security | 密钥扫描、危险命令分级 | 被 git/testing/bootstrap 调用 |
| checkpoint | 检查点与恢复 | 依赖 task/git/platform |
| persistence | JSON 存储、schema、rev 乐观并发 | 唯一持久化原语 |
| update | 升级、回滚、MANIFEST、冲突报告 | 只处理 framework-owned |
| validation | 跨系统聚合：config/task/docs/repo 验证 | 只读判定，可依赖系统包 |
| acceptance | 跨系统聚合：项目现场验收与证据采集 | 只读判定 + 证据落盘，行为项人工判定 |
| platform | OS 适配、文件锁、原子写 | 无业务依赖 |
| version | CLI/规则版本号常量 | 无依赖；与仓库 VERSION 一致性由测试守住 |

## 依赖方向

cli → 各系统包 → 支撑包（persistence/platform/security/version）。支撑包不反向依赖系统包。validation/acceptance/quality 是跨系统聚合层，允许向下依赖系统包做只读判定，不得被系统包反向依赖。git 是唯一 Git 出口；task 是唯一 task.json 写入口；persistence 是唯一持久化原语；version 是版本号唯一来源。
