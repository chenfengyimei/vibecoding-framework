package integration

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/chenfengyimei/vibecoding-framework/internal/intelligence"
	"github.com/chenfengyimei/vibecoding-framework/resources"
)

func writeFiles(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for rel, content := range files {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func stackOf(t *testing.T, root string) *intelligence.Index {
	t.Helper()
	idx, _, err := intelligence.Scan(root, resources.FS, intelligence.Options{Full: true})
	if err != nil {
		t.Fatal(err)
	}
	return idx
}

func contains(idx *intelligence.Index, lang string) bool {
	for _, s := range idx.Stack {
		if s.Language == lang {
			return true
		}
	}
	return false
}

// A05：Python 项目正确识别技术栈。
func TestA05PythonStack(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, root, map[string]string{"requirements.txt": "pytest\n", "app/main.py": "x=1\n"})
	if !contains(stackOf(t, root), "python") {
		t.Fatal("A05 python not detected")
	}
}

// A06：TypeScript 项目正确识别技术栈。
func TestA06TypeScriptStack(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, root, map[string]string{"package.json": `{"name":"x"}`, "tsconfig.json": `{}`, "src/index.ts": "export {}\n"})
	if !contains(stackOf(t, root), "typescript") {
		t.Fatal("A06 typescript not detected")
	}
}

// A07：Rust 项目正确识别技术栈。
func TestA07RustStack(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, root, map[string]string{"Cargo.toml": "[package]\nname='x'\n", "src/lib.rs": "pub fn x(){}\n"})
	if !contains(stackOf(t, root), "rust") {
		t.Fatal("A07 rust not detected")
	}
}

// A08：存在敏感文件时不读取或索引密钥。
func TestA08SensitiveNotIndexed(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, root, map[string]string{
		"package.json": `{"name":"x"}`,
		".env":         "TOKEN=secret\n",
		"server.key":   "KEY\n",
		"src/index.ts": "export {}\n",
	})
	idx := stackOf(t, root)
	for _, k := range idx.KeyFiles {
		if k.Path == ".env" || k.Path == "server.key" {
			t.Fatalf("A08 sensitive indexed: %s", k.Path)
		}
	}
	for _, m := range idx.Modules {
		if m.Path == ".env" {
			t.Fatal("A08 sensitive module")
		}
	}
}
