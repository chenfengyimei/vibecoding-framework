package intelligence

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/chenfengyimei/vibecoding-framework/internal/platform"
	"github.com/chenfengyimei/vibecoding-framework/internal/workspace"
)

const autoBegin = "<!-- VCF:AUTO:BEGIN -->"
const autoEnd = "<!-- VCF:AUTO:END -->"

// GenerateMaps 生成/更新八张项目地图，只替换 AUTO 区块，保留用户手写内容。
func GenerateMaps(root string, idx *Index, tcs []Toolchain) error {
	dir := filepath.Join(workspace.Root(root), "project")
	name := filepath.Base(root)
	langs := make([]string, 0, len(idx.Stack))
	for _, s := range idx.Stack {
		langs = append(langs, fmt.Sprintf("%s(%s)", s.Language, s.Confidence))
	}

	profile := fmt.Sprintf("| 项 | 值 |\n| --- | --- |\n| 项目 | %s |\n| 技术栈 | %s |\n| 构建命令 | %s |\n",
		name, strings.Join(langs, ", "), strings.Join(idx.Build, "; "))

	var moduleRows strings.Builder
	moduleRows.WriteString("| 模块 | 类型 | 文件数 |\n| --- | --- | --- |\n")
	for _, m := range idx.Modules {
		fmt.Fprintf(&moduleRows, "| %s | %s | %d |\n", m.Path, m.Kind, m.Files)
	}

	var keyRows strings.Builder
	keyRows.WriteString("| 文件 | 角色 |\n| --- | --- |\n")
	for _, k := range idx.KeyFiles {
		fmt.Fprintf(&keyRows, "| %s | %s |\n", k.Path, k.Role)
	}

	testCmds := func(level string) string {
		return strings.Join(idx.Tests.Commands[level], "; ")
	}
	testMap := fmt.Sprintf("| 项 | 值 |\n| --- | --- |\n| 框架 | %s |\n| 目录 | %s |\n| 单元 | %s |\n| 集成 | %s |\n| E2E | %s |\n",
		strings.Join(idx.Tests.Frameworks, ", "), strings.Join(idx.Tests.Dirs, ", "),
		testCmds("unit"), testCmds("integration"), testCmds("e2e"))

	devGuide := fmt.Sprintf("## 构建\n\n%s\n\n## 测试\n\n- 单元：%s\n- 集成：%s\n- E2E：%s\n\n命令为候选，按项目实际清单选择，禁止假设统一命令。\n",
		strings.Join(idx.Build, "\n"), testCmds("unit"), testCmds("integration"), testCmds("e2e"))

	arch := fmt.Sprintf("技术栈：%s。\n\n模块依赖关系尚未验证，登记于 PROJECT_INDEX.unknowns；不得将推测描述为事实。\n", strings.Join(langs, ", "))
	depMap := "模块依赖待分析（见 PROJECT_INDEX.unknowns）。公共接口/数据库/权限变化触发 L3 回归。\n"
	var ifaceRows strings.Builder
	ifaceRows.WriteString("| 入口/接口文件 |\n| --- |\n")
	for _, k := range idx.KeyFiles {
		if k.Role == "entry" {
			fmt.Fprintf(&ifaceRows, "| %s |\n", k.Path)
		}
	}

	unknowns := "无"
	if len(idx.Unknowns) > 0 {
		unknowns = strings.Join(idx.Unknowns, "\n")
	}

	maps := []struct{ file, title, intro, body string }{
		{"PROJECT_PROFILE.md", "Project Profile", "项目基本信息（自动生成区块外的内容可手写）。", profile},
		{"PROJECT_MAP.md", "Project Map", "项目模块地图。", moduleRows.String()},
		{"DIRECTORY_MAP.md", "Directory Map", "目录与重要文件索引。", moduleRows.String() + "\n" + keyRows.String()},
		{"ARCHITECTURE_MAP.md", "Architecture Map", "系统架构与模块关系。", arch},
		{"DEVELOPMENT_GUIDE.md", "Development Guide", "开发与构建指南。", devGuide},
		{"TEST_MAP.md", "Test Map", "测试框架、目录与命令。", testMap},
		{"DEPENDENCY_MAP.md", "Dependency Map", "模块依赖关系。", depMap},
		{"INTERFACE_MAP.md", "Interface Map", "公共接口与入口。", ifaceRows.String() + "\n## Unknowns\n\n" + unknowns + "\n"},
	}
	for _, m := range maps {
		if err := upsertAuto(filepath.Join(dir, m.file), m.title, m.intro, m.body); err != nil {
			return err
		}
	}
	return nil
}

func upsertAuto(path, title, intro, generated string) error {
	block := autoBegin + "\n" + strings.TrimSpace(generated) + "\n" + autoEnd
	existing, _, err := platform.ReadFileIfExists(path)
	if err != nil {
		return err
	}
	text := string(existing)
	bi := strings.Index(text, autoBegin)
	ei := strings.Index(text, autoEnd)
	var out string
	switch {
	case bi >= 0 && ei > bi:
		out = text[:bi] + block + text[ei+len(autoEnd):]
	case strings.TrimSpace(text) == "":
		out = fmt.Sprintf("# %s\n\n%s\n\n%s\n", title, intro, block)
	default:
		out = strings.TrimRight(text, "\n") + "\n\n" + block + "\n"
	}
	return platform.AtomicWrite(path, []byte(out), 0o644)
}

// ReadMapAuto 提取地图 AUTO 区块内容（供验证/测试）。
func ReadMapAuto(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	text := string(data)
	bi := strings.Index(text, autoBegin)
	ei := strings.Index(text, autoEnd)
	if bi < 0 || ei < bi {
		return "", fmt.Errorf("no AUTO block in %s", path)
	}
	return strings.TrimSpace(text[bi+len(autoBegin) : ei]), nil
}
