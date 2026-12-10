# 文件所有权

| 目录/文件 | 所有者 | 提交 Git | 框架升级 |
| --- | --- | --- | --- |
| core/ adapters/ templates/ schemas/ toolchains/ | 框架 | 是 | 更新 |
| config/default.json | 框架 | 是 | 更新 |
| config/project.json | 用户项目 | 是 | 不覆盖 |
| config/local.json | 当前设备 | 否 | 不处理 |
| project/ | 用户与 Agent | 是 | 不覆盖 |
| state/ | 用户与 Agent | 是 | 不覆盖 |
| runtime/ | 本地执行引擎 | 否 | 不处理 |
| bin/ | 框架发布程序 | 否 | 独立升级 |
| AGENTS.md | 共同管理 | 是 | 仅 VCF 区块 |

## 升级裁决

每文件记录 SHA-256（MANIFEST）。用户未改→直接升级；用户改但新版未改→保留用户版；双方都改→保留原文件+冲突报告+`.new`；新增→创建；废弃未改→按迁移规则；废弃但用户改→保留并提示。不得静默覆盖。

## 回滚边界

只恢复 framework-owned；不碰项目代码、地图、配置、进度、检查点、交接。

## 安全底线

force push / reset --hard / clean / 删除未合并分支编译进二进制，配置只能收紧不能放宽；危险操作需显式 CLI 参数并留审计。
