// Package workspace 负责 .vibecoding 布局、资源物化、AGENTS 区块合并与 MANIFEST。
package workspace

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/chenfengyimei/vibecoding-framework/internal/git"
	"github.com/chenfengyimei/vibecoding-framework/internal/platform"
	"github.com/chenfengyimei/vibecoding-framework/internal/version"
)

// DirName 是用户项目内的框架目录名。
const DirName = ".vibecoding"

// Options 控制物化行为。
type Options struct {
	Mode         string // "a" 或 "b"
	RulesVersion string
	Force        bool
}

// FileEntry 是 MANIFEST 中的单文件记录。
type FileEntry struct {
	Path         string `json:"path"`
	SHA256       string `json:"sha256"`
	Owner        string `json:"owner"`
	ManagedBlock bool   `json:"managed_block,omitempty"`
}

// Manifest 是框架文件清单。
type Manifest struct {
	SchemaVersion    int         `json:"schema_version"`
	FrameworkVersion string      `json:"framework_version"`
	RulesVersion     string      `json:"rules_version"`
	Files            []FileEntry `json:"files"`
	Removed          []string    `json:"removed"`
}

// frameworkDirs 是随框架升级更新的目录。
var frameworkDirs = []string{"core", "adapters", "templates", "schemas", "toolchains"}

// Root 返回 .vibecoding 绝对路径。
func Root(projectRoot string) string {
	return filepath.Join(projectRoot, DirName)
}

// LockDir 返回跨 worktree 共享的锁目录。同一仓库的多个 worktree 必须看到同一把锁，
// 因此优先放在 Git common directory；非仓库回退到本地 runtime。
func LockDir(projectRoot string) string {
	if cd, err := git.CommonDir(projectRoot); err == nil && cd != "" {
		if !filepath.IsAbs(cd) {
			cd = filepath.Join(projectRoot, cd)
		}
		return filepath.Join(cd, "vcf", "locks")
	}
	return filepath.Join(Root(projectRoot), "runtime", "locks")
}

// Materialize 将嵌入资源物化到项目 .vibecoding/，生成项目/状态/运行目录与 MANIFEST。
// 幂等：重复执行不重复追加 AGENTS、不覆盖 project/state/project.json。
func Materialize(fsys fs.FS, projectRoot string, opts Options) (*Manifest, error) {
	if opts.Mode == "" {
		opts.Mode = "a"
	}
	if opts.RulesVersion == "" {
		opts.RulesVersion = version.Rules
	}
	root := Root(projectRoot)
	if err := platform.EnsureDir(root, 0o755); err != nil {
		return nil, err
	}

	var entries []FileEntry
	copyFile := func(rel, dest string, data []byte) error {
		data = normalizeEOL(rel, data)
		if err := platform.AtomicWrite(dest, data, 0o644); err != nil {
			return err
		}
		entries = append(entries, FileEntry{Path: rel, SHA256: sum(data), Owner: "framework"})
		return nil
	}

	// 物化框架目录与 config/default.json。
	for _, dir := range frameworkDirs {
		err := fs.WalkDir(fsys, dir, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				return platform.EnsureDir(filepath.Join(root, filepath.FromSlash(p)), 0o755)
			}
			data, rerr := fs.ReadFile(fsys, p)
			if rerr != nil {
				return rerr
			}
			return copyFile(p, filepath.Join(root, filepath.FromSlash(p)), data)
		})
		if err != nil {
			return nil, fmt.Errorf("materialize %s: %w", dir, err)
		}
	}
	if data, err := fs.ReadFile(fsys, "config/default.json"); err == nil {
		if err := copyFile("config/default.json", filepath.Join(root, "config", "default.json"), data); err != nil {
			return nil, err
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	if data, err := fs.ReadFile(fsys, "config/README.md"); err == nil {
		if err := copyFile("config/README.md", filepath.Join(root, "config", "README.md"), data); err != nil {
			return nil, err
		}
	}

	// .vibecoding/README.md 来自 entrypoints 导航模板。
	readme := defaultVCFReadme
	if data, err := fs.ReadFile(fsys, "entrypoints/VIBECODING_README.md"); err == nil {
		readme = string(data)
	} else if data, err := fs.ReadFile(fsys, "entrypoints/README.md"); err == nil {
		readme = string(data)
	}
	if err := copyFile("README.md", filepath.Join(root, "README.md"), []byte(readme)); err != nil {
		return nil, err
	}
	if err := copyFile("VERSION", filepath.Join(root, "VERSION"), []byte(opts.RulesVersion+"\n")); err != nil {
		return nil, err
	}
	if err := platform.AtomicWrite(filepath.Join(root, ".gitignore"), []byte(vcfGitignore), 0o644); err != nil {
		return nil, err
	}
	if err := platform.AtomicWrite(filepath.Join(root, ".gitattributes"), []byte(vcfGitattributes), 0o644); err != nil {
		return nil, err
	}

	// 项目配置：仅在不存在时创建，绝不覆盖。
	projectCfg := filepath.Join(root, "config", "project.json")
	if _, exists, _ := platform.ReadFileIfExists(projectCfg); !exists {
		cfg := fmt.Sprintf("{\n  \"schema_version\": 1,\n  \"mode\": %q\n}\n", opts.Mode)
		if err := platform.AtomicWrite(projectCfg, []byte(cfg), 0o644); err != nil {
			return nil, err
		}
	}

	// 项目知识、状态、运行、bin 目录与导航 README（project-owned，不进 MANIFEST）。
	if err := writeProjectDirs(root); err != nil {
		return nil, err
	}

	// AGENTS.md 区块合并。
	block := defaultAgentsBlock
	if data, err := fs.ReadFile(fsys, "entrypoints/AGENTS.md"); err == nil {
		block = string(data)
	}
	if err := UpsertAgents(projectRoot, block); err != nil {
		return nil, err
	}
	entries = append(entries, FileEntry{Path: "AGENTS.md", SHA256: "", Owner: "shared", ManagedBlock: true})

	manifest := &Manifest{
		SchemaVersion:    1,
		FrameworkVersion: opts.RulesVersion,
		RulesVersion:     opts.RulesVersion,
		Files:            entries,
		Removed:          []string{},
	}
	if err := writeJSON(filepath.Join(root, "MANIFEST.json"), manifest); err != nil {
		return nil, err
	}
	return manifest, nil
}

func auditsReadme() string {
	return eight("state/audits/", "终局质量审计", "每次审计一个子目录，audit.json 为权威状态", "quality", "state/audits/")
}

// EnsureAuditsDir 补齐终局审计目录及其 README。
// 升级只按 MANIFEST 写框架文件，state/ 不在 MANIFEST 中，因此从旧版升级的项目
// 首次使用审计时目录会缺文档；这里保证「目录存在即有 README」，且不覆盖已有内容。
func EnsureAuditsDir(projectRoot string) error {
	dir := filepath.Join(Root(projectRoot), "state", "audits")
	if err := platform.EnsureDir(dir, 0o755); err != nil {
		return err
	}
	p := filepath.Join(dir, "README.md")
	if _, err := os.Stat(p); err == nil {
		return nil
	}
	return platform.AtomicWrite(p, []byte(auditsReadme()), 0o644)
}

func writeProjectDirs(root string) error {
	docs := map[string]string{
		"project/README.md":             eight("project/", "项目知识中心", "存放项目地图、索引、约定与架构决策", "intelligence/Agent", "project/"),
		"project/modules/README.md":     eight("project/modules/", "大型模块专属知识", "按模块存放深度知识", "Agent", "project/modules/"),
		"project/conventions/README.md": eight("project/conventions/", "项目工程约定", "记录项目自身编码与目录约定", "用户/Agent", "project/conventions/"),
		"project/decisions/README.md":   eight("project/decisions/", "架构决策记录", "存放 ADR", "用户/Agent", "project/decisions/"),
		"state/README.md":               eight("state/", "长程任务状态", "tasks/integrations/reports/archive/audits 与 WORKBOARD", "task/Agent", "state/"),
		"state/tasks/README.md":         eight("state/tasks/", "任务目录", "每任务一个子目录，task.json 为权威状态", "task", "state/tasks/"),
		"state/integrations/README.md":  eight("state/integrations/", "多分支集成记录", "记录集成与冲突报告", "collaboration", "state/integrations/"),
		"state/reports/README.md":       eight("state/reports/", "阶段与版本报告", "存放阶段/版本报告", "quality", "state/reports/"),
		"state/archive/README.md":       eight("state/archive/", "已归档任务", "DONE 任务归档", "task", "state/archive/"),
		"state/audits/README.md":        auditsReadme(),
		"runtime/README.md":             eight("runtime/", "本地运行数据", "cache/locks/logs/temporary/backups/downloads，不提交", "本地引擎", "runtime/"),
		"bin/README.md":                 eight("bin/", "可选本地 CLI", "当前平台二进制，默认不提交", "发布程序", "bin/"),
	}
	for rel, content := range docs {
		if err := platform.AtomicWrite(filepath.Join(root, filepath.FromSlash(rel)), []byte(content), 0o644); err != nil {
			return err
		}
	}
	for _, d := range []string{
		"project/modules", "project/conventions", "project/decisions",
		"state/tasks", "state/integrations", "state/reports", "state/archive", "state/audits",
		"runtime/cache/project", "runtime/cache/testing", "runtime/locks", "runtime/logs",
		"runtime/temporary", "runtime/backups", "runtime/downloads", "bin",
	} {
		if err := platform.EnsureDir(filepath.Join(root, filepath.FromSlash(d)), 0o755); err != nil {
			return err
		}
	}
	workboard := "# WORKBOARD\n\n| Task ID | 标题 | 等级 | 状态 | 所有者 | 分支 | 更新时间 |\n| --- | --- | --- | --- | --- | --- | --- |\n"
	return platform.AtomicWrite(filepath.Join(root, "state", "WORKBOARD.md"), []byte(workboard), 0o644)
}

// UpsertAgents 幂等维护 AGENTS.md 的 VCF 区块，保留用户全部原有内容。
func UpsertAgents(projectRoot, block string) error {
	path := filepath.Join(projectRoot, "AGENTS.md")
	block = strings.TrimSpace(block)
	if !strings.Contains(block, "VCF:BEGIN") {
		block = "<!-- VCF:BEGIN -->\n" + block + "\n<!-- VCF:END -->"
	}
	existing, _, err := platform.ReadFileIfExists(path)
	if err != nil {
		return err
	}
	const begin, end = "<!-- VCF:BEGIN -->", "<!-- VCF:END -->"
	text := string(existing)
	bi := strings.Index(text, begin)
	ei := strings.Index(text, end)
	var out string
	if bi >= 0 && ei > bi {
		out = text[:bi] + block + text[ei+len(end):]
	} else if strings.TrimSpace(text) == "" {
		out = block + "\n"
	} else {
		out = strings.TrimRight(text, "\n") + "\n\n" + block + "\n"
	}
	return platform.AtomicWrite(path, []byte(out), 0o644)
}

func sum(data []byte) string {
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}

func writeJSON(path string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return platform.AtomicWrite(path, data, 0o644)
}

func eight(dir, purpose, resp, owner, related string) string {
	return fmt.Sprintf(`# %s

- **Purpose**：%s
- **Responsibilities**：%s
- **Structure**：见本目录子项。
- **Entry Points**：README.md。
- **Dependencies**：框架规则与 CLI。
- **Ownership**：%s
- **Rules**：新增文件须符合目录职责；结构变化同步导航。
- **Related**：%s
`, dir, purpose, resp, owner, related)
}

const vcfGitignore = "runtime/\nbin/\nconfig/local.json\n"

// vcfGitattributes 关闭 EOL 转换：core.autocrlf 会把检出内容改成 CRLF，
// 使 MANIFEST 的 SHA-256 全部失配，升级时被误判为用户修改。
const vcfGitattributes = "* -text\n"

// normalizeEOL 把文本资源统一为 LF。源码若在 Windows 上以 CRLF 检出，
// embed.FS 会嵌入 CRLF，导致各平台构建产出的 MANIFEST 哈希不同。
func normalizeEOL(rel string, data []byte) []byte {
	switch path.Ext(rel) {
	case ".md", ".json", ".txt":
		return []byte(strings.ReplaceAll(string(data), "\r\n", "\n"))
	default:
		return data
	}
}

const defaultVCFReadme = `# .vibecoding

VibeCoding Framework 接入目录。开发前先读本文件，再按当前任务加载 core/ 相关规则。

- core/：工程规则
- adapters/：Agent 适配
- templates/：文档模板
- schemas/：数据规范
- toolchains/：技术栈适配
- config/：配置（default/project/local）
- project/：项目知识
- state/：任务状态
- runtime/：本地运行数据（不提交）
- bin/：可选本地 CLI（不提交）

模式 A 使用 vcf CLI；模式 B 仅按规则手工维护状态（能力降级，见规格书）。
`

const defaultAgentsBlock = `<!-- VCF:BEGIN -->
# VibeCoding Framework
Read .vibecoding/README.md before development.
Follow the VibeCoding Framework engineering policies.
Load the relevant core policies according to the current task.
Use the vcf CLI for framework operations (mode A); in mode B follow the rules and maintain state manually.
Maintain task state and checkpoints.
Follow Git Governance and Intelligent Testing policies.
Never repeat completed tests without a valid reason.
<!-- VCF:END -->`

// PathSlash 将相对路径统一为 slash 形式（用于 MANIFEST）。
func PathSlash(p string) string { return path.Clean(filepath.ToSlash(p)) }
