# 目录结构

两套目录严格分离：框架源码（开发者）与用户接入（`vcf init` 生成）。

## 框架源码

```
vibecoding-framework/
├─ cmd/vcf/            入口
├─ internal/           九大系统 + 支撑包
├─ resources/          embed.FS 可分发内容
├─ tests/              integration/ e2e/ compatibility/（已建）；acceptance/behavior/security/benchmark/fixtures（未建）
├─ examples/           各语言接入示例
├─ scripts/            packrules/（构建期规则包生成）
├─ docs/               getting-started/architecture/specification/cli/configuration/decisions/release（已建）；systems/adapters/development（未建）
├─ packaging/          windows/macos/linux（未建）
├─ dist/               产物（不提交）
└─ .github/            workflows/ci.yml、workflows/release.yml
```

## 用户接入

```
User-Project/
├─ AGENTS.md           仅 VCF 区块
└─ .vibecoding/
   ├─ README.md VERSION MANIFEST.json .gitignore
   ├─ core/ adapters/ templates/ schemas/ toolchains/ config/
   ├─ project/         知识中心
   ├─ state/           tasks/ integrations/ reports/ archive/ audits/ WORKBOARD.md
   ├─ runtime/         cache/ locks/ logs/ temporary/ backups/ downloads（不提交）
   └─ bin/             可选本地 CLI（不提交）
```

## 导航规则

每个主要目录含 README.md 八要素。结构变化同步本文件与相关 README；普通业务修改不触发重扫。
