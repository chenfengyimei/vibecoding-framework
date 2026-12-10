package intelligence

import (
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/chenfengyimei/vibecoding-framework/internal/git"
	"github.com/chenfengyimei/vibecoding-framework/internal/persistence"
	"github.com/chenfengyimei/vibecoding-framework/internal/security"
	"github.com/chenfengyimei/vibecoding-framework/internal/workspace"
)

// ScanMeta 记录扫描版本与来源。
type ScanMeta struct {
	Version string `json:"version"`
	Commit  string `json:"commit"`
	At      string `json:"at"`
	Partial bool   `json:"partial"`
}

// Module 是顶层模块摘要。
type Module struct {
	Path  string   `json:"path"`
	Kind  string   `json:"kind"`
	Files int      `json:"files"`
	Deps  []string `json:"deps"`
}

// KeyFile 是重要文件及其指纹。
type KeyFile struct {
	Path   string `json:"path"`
	Role   string `json:"role"`
	SHA256 string `json:"sha256"`
}

// TestsInfo 汇总测试框架、目录与候选命令。
type TestsInfo struct {
	Frameworks []string            `json:"frameworks"`
	Dirs       []string            `json:"dirs"`
	Commands   map[string][]string `json:"commands"`
}

// Index 是机器可读项目索引（PROJECT_INDEX.json）。
type Index struct {
	SchemaVersion int       `json:"schema_version"`
	Scan          ScanMeta  `json:"scan"`
	Stack         []Stack   `json:"stack"`
	Modules       []Module  `json:"modules"`
	KeyFiles      []KeyFile `json:"key_files"`
	Tests         TestsInfo `json:"tests"`
	Build         []string  `json:"build"`
	Generated     []string  `json:"generated"`
	Unknowns      []string  `json:"unknowns"`
}

// Options 控制扫描。
type Options struct {
	Full         bool
	RulesVersion string
}

var commonExclude = map[string]bool{
	".git": true, ".vibecoding": true, "node_modules": true, "venv": true, ".venv": true,
	"env": true, "__pycache__": true, "build": true, "dist": true, "out": true, "target": true,
	"bin": true, ".idea": true, ".vscode": true, ".pytest_cache": true, ".mypy_cache": true,
	".ruff_cache": true, ".tox": true, ".eggs": true, "vendor": true, ".next": true, ".gradle": true,
}

var manifestNames = map[string]bool{
	"package.json": true, "pyproject.toml": true, "requirements.txt": true, "setup.py": true,
	"Cargo.toml": true, "go.mod": true, "pom.xml": true, "build.gradle": true, "build.gradle.kts": true,
	"composer.json": true, "Gemfile": true, "pubspec.yaml": true, "Package.swift": true,
	"CMakeLists.txt": true, "Makefile": true, "uv.lock": true, "poetry.lock": true, "package-lock.json": true,
}

// ListProjectFiles 返回项目文件（相对 slash）。Git 仓库用 ls-files 尊重 .gitignore；否则遍历。
// 排除生成目录、框架目录与敏感文件；语言专属排除项仅对已识别技术栈生效，避免误伤 monorepo。
func ListProjectFiles(root string, tcs []Toolchain) ([]string, error) {
	var raw []string
	if git.IsRepo(root) {
		listed, err := git.ListFiles(root)
		if err != nil {
			return nil, err
		}
		raw = listed
	} else {
		err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return nil
			}
			rel, _ := filepath.Rel(root, p)
			rel = filepath.ToSlash(rel)
			if d.IsDir() {
				if commonExclude[d.Name()] {
					return filepath.SkipDir
				}
				return nil
			}
			if excludedPath(rel, commonExclude) || security.IsSensitivePath(rel) {
				return nil
			}
			raw = append(raw, rel)
			return nil
		})
		if err != nil {
			return nil, err
		}
	}

	// 先按通用排除过滤，再识别技术栈，最后仅应用已识别栈的专属排除。
	var preliminary []string
	for _, f := range raw {
		if excludedPath(f, commonExclude) || security.IsSensitivePath(f) {
			continue
		}
		preliminary = append(preliminary, f)
	}
	stacks := DetectStacks(preliminary, tcs)
	exclude := map[string]bool{}
	for k := range commonExclude {
		exclude[k] = true
	}
	for _, s := range stacks {
		if tc, ok := ToolchainByName(tcs, s.Language); ok {
			for _, e := range tc.Exclude {
				exclude[e] = true
			}
		}
	}
	var files []string
	for _, f := range preliminary {
		if excludedPath(f, exclude) {
			continue
		}
		files = append(files, f)
	}
	return files, nil
}

func excludedPath(rel string, exclude map[string]bool) bool {
	for _, seg := range strings.Split(rel, "/") {
		if exclude[seg] {
			return true
		}
	}
	return false
}

// Scan 扫描项目、生成 PROJECT_INDEX 与地图。增量模式下指纹未变则复用。
func Scan(root string, fsys fs.FS, opts Options) (*Index, bool, error) {
	tcs, err := LoadToolchains(fsys)
	if err != nil {
		return nil, false, err
	}
	files, err := ListProjectFiles(root, tcs)
	if err != nil {
		return nil, false, err
	}
	stacks := DetectStacks(files, tcs)
	idx := buildIndex(root, files, tcs, stacks)

	indexPath := filepath.Join(workspace.Root(root), "project", "PROJECT_INDEX.json")
	if !opts.Full {
		var prev Index
		if err := persistence.ReadJSON(indexPath, &prev); err == nil {
			if keyFilesEqual(prev.KeyFiles, idx.KeyFiles) && stacksEqual(prev.Stack, idx.Stack) {
				return &prev, true, nil
			}
		}
	}
	if err := persistence.WriteJSON(indexPath, idx, 0o644); err != nil {
		return nil, false, err
	}
	if err := GenerateMaps(root, idx, tcs); err != nil {
		return nil, false, err
	}
	return idx, false, nil
}

func buildIndex(root string, files []string, tcs []Toolchain, stacks []Stack) *Index {
	idx := &Index{
		SchemaVersion: persistence.CurrentSchemaVersion,
		Scan: ScanMeta{
			Version: "1",
			At:      time.Now().UTC().Format(time.RFC3339),
			Partial: false,
		},
		Stack:     stacks,
		Modules:   []Module{},
		KeyFiles:  []KeyFile{},
		Tests:     TestsInfo{Frameworks: []string{}, Dirs: []string{}, Commands: map[string][]string{}},
		Build:     []string{},
		Generated: []string{},
		Unknowns:  []string{},
	}
	if c, err := git.HeadCommit(root); err == nil {
		idx.Scan.Commit = c
	}

	moduleCounts := map[string]int{}
	testDirs := map[string]bool{}
	sourceDirs := map[string]bool{}
	frameworks := map[string]bool{}
	commands := map[string]map[string]bool{}
	build := map[string]bool{}
	for _, s := range stacks {
		tc, ok := ToolchainByName(tcs, s.Language)
		if !ok {
			continue
		}
		for _, d := range tc.Dirs.Test {
			testDirs[d] = true
		}
		for _, d := range tc.Dirs.Source {
			sourceDirs[d] = true
		}
		for _, f := range tc.Test.Frameworks {
			frameworks[f] = true
		}
		for _, d := range tc.Test.Dirs {
			testDirs[d] = true
		}
		for level, cmds := range map[string][]string{
			"unit": tc.Test.Commands.Unit, "integration": tc.Test.Commands.Integration, "e2e": tc.Test.Commands.E2E,
		} {
			if commands[level] == nil {
				commands[level] = map[string]bool{}
			}
			for _, c := range cmds {
				commands[level][c] = true
			}
		}
		for _, b := range tc.BuildCommands {
			build[b] = true
		}
	}

	for _, f := range files {
		top := strings.SplitN(f, "/", 2)[0]
		if strings.Contains(f, "/") {
			moduleCounts[top]++
		}
		base := path.Base(f)
		role := ""
		if manifestNames[base] {
			role = "manifest"
		} else if isEntry(base) {
			role = "entry"
		} else if isTestFile(f, testDirs) {
			role = "test"
		}
		if role == "manifest" || role == "entry" {
			if data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(f))); err == nil {
				h := sha256.Sum256(data)
				idx.KeyFiles = append(idx.KeyFiles, KeyFile{Path: f, Role: role, SHA256: hex.EncodeToString(h[:])})
			}
		}
	}

	for m, n := range moduleCounts {
		kind := "module"
		if testDirs[m] {
			kind = "test"
		} else if sourceDirs[m] {
			kind = "source"
		} else if m == "docs" || m == "doc" {
			kind = "doc"
		}
		idx.Modules = append(idx.Modules, Module{Path: m, Kind: kind, Files: n, Deps: []string{}})
	}
	sort.Slice(idx.Modules, func(i, j int) bool { return idx.Modules[i].Path < idx.Modules[j].Path })
	sort.Slice(idx.KeyFiles, func(i, j int) bool { return idx.KeyFiles[i].Path < idx.KeyFiles[j].Path })

	for f := range frameworks {
		idx.Tests.Frameworks = append(idx.Tests.Frameworks, f)
	}
	for d := range testDirs {
		idx.Tests.Dirs = append(idx.Tests.Dirs, d)
	}
	for level, set := range commands {
		for c := range set {
			idx.Tests.Commands[level] = append(idx.Tests.Commands[level], c)
		}
		sort.Strings(idx.Tests.Commands[level])
	}
	for b := range build {
		idx.Build = append(idx.Build, b)
	}
	sort.Strings(idx.Tests.Frameworks)
	sort.Strings(idx.Tests.Dirs)
	sort.Strings(idx.Build)

	onlyGeneric := len(stacks) == 1 && stacks[0].Language == "generic"
	if onlyGeneric {
		idx.Unknowns = append(idx.Unknowns, "no specific stack detected; discover build/test commands from manifests, README and CI")
	}
	if len(idx.Tests.Commands["unit"]) == 0 {
		idx.Unknowns = append(idx.Unknowns, "test commands unknown; do not assume a universal command")
	}
	idx.Generated = []string{"PROJECT_INDEX.json", "PROJECT_PROFILE.md", "PROJECT_MAP.md", "DIRECTORY_MAP.md", "ARCHITECTURE_MAP.md", "DEVELOPMENT_GUIDE.md", "TEST_MAP.md", "DEPENDENCY_MAP.md", "INTERFACE_MAP.md"}
	return idx
}

func isEntry(base string) bool {
	switch base {
	case "main.go", "main.py", "main.rs", "main.ts", "main.js", "index.ts", "index.js", "app.py", "app.ts", "App.java", "Program.cs", "lib.rs", "mod.rs":
		return true
	}
	return false
}

func isTestFile(f string, testDirs map[string]bool) bool {
	base := path.Base(f)
	if strings.HasPrefix(base, "test_") || strings.HasSuffix(base, "_test.go") || strings.HasSuffix(base, ".test.ts") || strings.HasSuffix(base, ".spec.ts") {
		return true
	}
	for _, seg := range strings.Split(f, "/") {
		if testDirs[seg] {
			return true
		}
	}
	return false
}

func keyFilesEqual(a, b []KeyFile) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Path != b[i].Path || a[i].SHA256 != b[i].SHA256 {
			return false
		}
	}
	return true
}

func stacksEqual(a, b []Stack) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].Language != b[i].Language || a[i].Confidence != b[i].Confidence {
			return false
		}
	}
	return true
}
