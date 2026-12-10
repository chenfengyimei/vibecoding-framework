# examples/python — Python 识别示例

最小 Python 项目，只用于验证 VCF 的技术栈识别与扫描（S01），不构建、不安装依赖、不联网。

## 如何被识别

- marker：`pyproject.toml` 命中 → `stack.language=python`、`confidence=high`。
- glob：`**/*.py`（只有 glob 命中时为 `medium`）。
- `PROJECT_INDEX.key_files` 角色：`pyproject.toml` = manifest，`src/demo/main.py` = entry，`tests/test_main.py` = test（`test_` 前缀）。
- 模块：`src/` 记为 source，`tests/` 记为 test；`__pycache__/`、`.venv/`、`build/`、`dist/` 等生成目录被排除，不计入源指纹。

## 对应 toolchain

[resources/toolchains/python.json](../../resources/toolchains/python.json)

## 目录结构

```
python/
├─ pyproject.toml          PEP 621 元数据，dependencies = []
├─ src/demo/__init__.py    包导出
├─ src/demo/main.py        入口
└─ tests/test_main.py      标准库 unittest
```

## 测试命令候选

候选来自 toolchain，必须按项目实际清单选择，禁止假设统一命令：

- 单元：`pytest -q`、`python -m pytest`、`python -m unittest discover`
- 集成：`pytest -q tests/integration`、`pytest -m integration`
- 本示例离线可跑：`PYTHONPATH=src python -m unittest discover -s tests`（只用标准库，无需安装 pytest）

## 边界说明

- 不声明 `[build-system]` 与任何第三方依赖，因此不需要联网下载；示例仅供识别与扫描。
- 不含 `.env`、`*.key`、`credentials` 等敏感文件；扫描只按文件名排除，不读取密钥内容。
- 回归验证：仓库根执行 `go test ./tests/integration/...`。