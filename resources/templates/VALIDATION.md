<!-- 模板：VALIDATION.md — 测试证据（正式记录）。缓存放 runtime，不作跨机器唯一证据；复用须记 reused_from 可审计。不得把未执行测试描述为通过。 -->
# VALIDATION {{task_id}} — 测试证据

## 元数据
- Task ID: {{task_id}}
- 更新时间: {{updated_at}}（RFC3339 UTC）
- 当前状态: {{status}}
- 相关分支: {{branch}}
- 相关 Commit: {{last_commit}}
- 相关测试结果: {{test_result}}（汇总：通过 {{passed}} / 失败 {{failed}} / 复用 {{reused}}）

## 定级与影响分析
- 测试等级: {{test_level}}（L0–L4）
- 影响分析: {{impact_analysis}}（行为/模块/公共接口/数据库/权限/并发/跨平台）
- 命令来源: {{command_source}}（toolchains + TEST_MAP）

## 执行记录
| 等级 | 命令 | Scope | 结果 | 退出码 | 缓存键 | reused_from | 证据引用 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| {{level_1}} | {{command_1}} | {{scope_1}} | {{status_1}} | {{exit_1}} | {{cache_key_1}} | {{reused_from_1}} | {{output_ref_1}} |

## 缓存复用说明
- 缓存键构成: sha256(规范化 JSON〔命令+Scope+源指纹+测试文件指纹+依赖锁哈希+运行时版本+OS/arch+测试配置+数据指纹〕)
- 复用判定: {{reuse_decision}}（完全匹配才复用；源/测试/锁/环境/数据/配置变化必须重测）
- 环境: OS {{os}} / arch {{arch}} / runtime {{runtime_version}}

## 失败处理
{{failure_handling}}（读完整错误→分类 code/environment/test_itself/undetermined→针对性修复或一次重试→无法确定则阻塞）

## 未执行项声明
{{not_executed}}（明确列出未运行的测试及原因，不得标注为通过）

## 关联文档
- TASK.md ｜ CHECKPOINT.md ｜ REPORT.md ｜ schemas/test-result.schema.json ｜ runtime/cache/testing