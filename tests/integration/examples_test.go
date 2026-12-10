package integration

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chenfengyimei/vibecoding-framework/internal/intelligence"
	"github.com/chenfengyimei/vibecoding-framework/internal/security"
	"github.com/chenfengyimei/vibecoding-framework/resources"
)

// exampleStacks 列出九个示例目录与必须识别出的技术栈；相邻栈的额外命中不排斥。
var exampleStacks = []struct {
	dir  string
	want []string
}{
	{"python", []string{"python"}},
	{"typescript", []string{"typescript"}},
	{"javascript", []string{"javascript"}},
	{"rust", []string{"rust"}},
	{"go", []string{"go"}},
	{"java", []string{"java"}},
	{"csharp", []string{"csharp"}},
	{"cpp", []string{"cpp"}},
	{"monorepo", []string{"typescript", "python", "monorepo"}},
}

// exampleRoot 从测试工作目录 tests/integration 推导仓库根下示例目录的绝对路径。
func exampleRoot(t *testing.T, name string) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", "..", "examples", name))
	if err != nil {
		t.Fatal(err)
	}
	if info, err := os.Stat(root); err != nil || !info.IsDir() {
		t.Fatalf("example dir unavailable: %s (%v)", root, err)
	}
	return root
}

// scanExample 全量扫描示例目录。Scan 会写入 .vibecoding，示例只作为识别样本提交，
// 因此本次新生成的框架目录在测试结束后清理；已存在的目录不动。
func scanExample(t *testing.T, name string) *intelligence.Index {
	t.Helper()
	root := exampleRoot(t, name)
	generated := filepath.Join(root, ".vibecoding")
	if _, err := os.Stat(generated); os.IsNotExist(err) {
		t.Cleanup(func() {
			if err := os.RemoveAll(generated); err != nil {
				t.Errorf("cleanup %s: %v", generated, err)
			}
		})
	}
	before := rootEntries(t, root)
	idx, reused, err := intelligence.Scan(root, resources.FS, intelligence.Options{Full: true})
	if err != nil {
		t.Fatalf("scan %s: %v", name, err)
	}
	if reused {
		t.Fatalf("%s: Full 扫描不应复用增量结果", name)
	}
	for entry := range rootEntries(t, root) {
		if entry == ".vibecoding" {
			continue
		}
		if !before[entry] {
			t.Errorf("%s: 扫描在示例根写入了非预期条目 %s", name, entry)
		}
	}
	return idx
}

func rootEntries(t *testing.T, root string) map[string]bool {
	t.Helper()
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, e := range entries {
		names[e.Name()] = true
	}
	return names
}

func hasStack(idx *intelligence.Index, lang string) bool {
	for _, s := range idx.Stack {
		if s.Language == lang {
			return true
		}
	}
	return false
}

func stackNames(idx *intelligence.Index) []string {
	names := make([]string, 0, len(idx.Stack))
	for _, s := range idx.Stack {
		names = append(names, s.Language+"("+s.Confidence+")")
	}
	return names
}

// M2 examples：九个示例目录都能被真实嵌入 toolchain 识别出对应技术栈。
func TestExamplesStackDetection(t *testing.T) {
	for _, ex := range exampleStacks {
		t.Run(ex.dir, func(t *testing.T) {
			idx := scanExample(t, ex.dir)
			for _, lang := range ex.want {
				if !hasStack(idx, lang) {
					t.Errorf("%s 未识别 %s，实际 %v", ex.dir, lang, stackNames(idx))
				}
			}
			if idx.SchemaVersion <= 0 {
				t.Errorf("%s: schema_version 缺失", ex.dir)
			}
			if len(idx.KeyFiles) == 0 {
				t.Errorf("%s: 未记录任何 manifest/entry 关键文件", ex.dir)
			}
			for _, k := range idx.KeyFiles {
				if security.IsSensitivePath(k.Path) {
					t.Errorf("%s: 敏感文件被索引 %s", ex.dir, k.Path)
				}
			}
			if _, err := os.Stat(filepath.Join(exampleRoot(t, ex.dir), "README.md")); err != nil {
				t.Errorf("%s: 缺少中文 README.md (%v)", ex.dir, err)
			}
		})
	}
}

// 安全底线：示例目录不得包含密钥/凭证类文件，扫描也不得把它们纳入索引。
func TestExamplesNoSensitiveFiles(t *testing.T) {
	for _, ex := range exampleStacks {
		t.Run(ex.dir, func(t *testing.T) {
			root := exampleRoot(t, ex.dir)
			err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
				if err != nil {
					return err
				}
				if d.IsDir() {
					if d.Name() == ".vibecoding" || d.Name() == ".git" {
						return filepath.SkipDir
					}
					return nil
				}
				rel, err := filepath.Rel(root, p)
				if err != nil {
					return err
				}
				if security.IsSensitivePath(filepath.ToSlash(rel)) {
					t.Errorf("%s: 存在敏感文件 %s", ex.dir, filepath.ToSlash(rel))
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}

// 导航规范：examples/README.md 含八要素并列出九个示例。
func TestExamplesReadmeNavigation(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", "..", "examples"))
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(root, "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for _, key := range []string{"Purpose", "Responsibilities", "Structure", "Entry Points", "Dependencies", "Ownership", "Rules", "Related"} {
		if !strings.Contains(text, key) {
			t.Errorf("examples/README.md 缺少八要素 %s", key)
		}
	}
	for _, ex := range exampleStacks {
		if !strings.Contains(text, ex.dir+"/") {
			t.Errorf("examples/README.md 未列出示例 %s", ex.dir)
		}
	}
}
