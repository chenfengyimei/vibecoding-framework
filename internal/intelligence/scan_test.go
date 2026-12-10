package intelligence

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chenfengyimei/vibecoding-framework/resources"
)

func makeProject(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for rel, content := range files {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func hasStack(idx *Index, lang string) bool {
	for _, s := range idx.Stack {
		if s.Language == lang {
			return true
		}
	}
	return false
}

func TestDetectPython(t *testing.T) {
	root := makeProject(t, map[string]string{
		"pyproject.toml":  "[project]\nname='x'\n",
		"src/main.py":     "print('hi')\n",
		"tests/test_x.py": "def test_x():\n    assert True\n",
	})
	idx, _, err := Scan(root, resources.FS, Options{Full: true})
	if err != nil {
		t.Fatal(err)
	}
	if !hasStack(idx, "python") {
		t.Fatalf("python not detected: %+v", idx.Stack)
	}
}

func TestDetectTypeScript(t *testing.T) {
	root := makeProject(t, map[string]string{
		"package.json":  `{"name":"x"}`,
		"tsconfig.json": `{}`,
		"src/index.ts":  "export const x = 1\n",
	})
	idx, _, err := Scan(root, resources.FS, Options{Full: true})
	if err != nil {
		t.Fatal(err)
	}
	if !hasStack(idx, "typescript") {
		t.Fatalf("typescript not detected: %+v", idx.Stack)
	}
}

func TestDetectRust(t *testing.T) {
	root := makeProject(t, map[string]string{
		"Cargo.toml":  "[package]\nname='x'\n",
		"src/main.rs": "fn main(){}\n",
	})
	idx, _, err := Scan(root, resources.FS, Options{Full: true})
	if err != nil {
		t.Fatal(err)
	}
	if !hasStack(idx, "rust") {
		t.Fatalf("rust not detected: %+v", idx.Stack)
	}
}

func TestSensitiveExcluded(t *testing.T) {
	root := makeProject(t, map[string]string{
		"pyproject.toml": "[project]\nname='x'\n",
		".env":           "SECRET=abc\n",
		"id_rsa":         "PRIVATE KEY\n",
		"src/main.py":    "print('hi')\n",
	})
	tcs, _ := LoadToolchains(resources.FS)
	files, err := ListProjectFiles(root, tcs)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if f == ".env" || f == "id_rsa" {
			t.Fatalf("sensitive file listed: %s", f)
		}
	}
	idx, _, err := Scan(root, resources.FS, Options{Full: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range idx.KeyFiles {
		if strings.Contains(k.Path, ".env") || strings.Contains(k.Path, "id_rsa") {
			t.Fatalf("sensitive key file: %s", k.Path)
		}
	}
}

func TestIncrementalReuse(t *testing.T) {
	root := makeProject(t, map[string]string{
		"pyproject.toml": "[project]\nname='x'\n",
		"src/main.py":    "print('hi')\n",
	})
	if _, reused, err := Scan(root, resources.FS, Options{}); err != nil || reused {
		t.Fatalf("first scan: reused=%v err=%v", reused, err)
	}
	_, reused, err := Scan(root, resources.FS, Options{})
	if err != nil || !reused {
		t.Fatalf("second scan should reuse: reused=%v err=%v", reused, err)
	}
	if err := os.WriteFile(filepath.Join(root, "pyproject.toml"), []byte("[project]\nname='y'\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, reused, err = Scan(root, resources.FS, Options{})
	if err != nil || reused {
		t.Fatalf("changed key file should invalidate: reused=%v err=%v", reused, err)
	}
}

func TestMapsPreserveUserContent(t *testing.T) {
	root := makeProject(t, map[string]string{"go.mod": "module x\n", "main.go": "package main\n"})
	if _, _, err := Scan(root, resources.FS, Options{Full: true}); err != nil {
		t.Fatal(err)
	}
	profile := filepath.Join(root, ".vibecoding", "project", "PROJECT_PROFILE.md")
	data, _ := os.ReadFile(profile)
	if err := os.WriteFile(profile, append(data, []byte("\n## 用户备注\n\n保留我。\n")...), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := Scan(root, resources.FS, Options{Full: true}); err != nil {
		t.Fatal(err)
	}
	data, _ = os.ReadFile(profile)
	if !strings.Contains(string(data), "保留我。") {
		t.Fatalf("user content lost:\n%s", data)
	}
	if strings.Count(string(data), autoBegin) != 1 {
		t.Fatal("duplicate AUTO block")
	}
}
