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

// 通用构建/清单文件不是语言专属证据：Makefile 在 Go/Python/Node 仓库里同样常见，
// pom.xml 属 Maven（Java），package.json 属 npm（JavaScript）。只凭它们判栈会把
// 别的语言的构建与测试命令灌进项目地图，进而污染 test plan 的候选命令。
func TestGenericMarkersDoNotImplyOtherStacks(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		not   string
		want  string
	}{
		{
			name:  "go with makefile is not cpp",
			files: map[string]string{"go.mod": "module x\n", "main.go": "package main\n", "Makefile": "all:\n\tgo build\n"},
			not:   "cpp", want: "go",
		},
		{
			name:  "java maven is not kotlin",
			files: map[string]string{"pom.xml": "<project/>\n", "src/main/java/App.java": "class App {}\n"},
			not:   "kotlin", want: "java",
		},
		{
			name:  "plain npm package is not typescript",
			files: map[string]string{"package.json": `{"name":"x"}`, "index.js": "module.exports={}\n"},
			not:   "typescript", want: "javascript",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			idx, _, err := Scan(makeProject(t, c.files), resources.FS, Options{Full: true})
			if err != nil {
				t.Fatal(err)
			}
			if hasStack(idx, c.not) {
				t.Fatalf("%s falsely detected: %+v", c.not, idx.Stack)
			}
			if !hasStack(idx, c.want) {
				t.Fatalf("%s missing: %+v", c.want, idx.Stack)
			}
		})
	}
}

// 移除通用标记不得丢掉真阳性：这些项目靠自身源码后缀或专属清单仍被识别。
func TestRealStacksStillDetectedWithoutGenericMarkers(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		want  string
	}{
		{
			name:  "cpp via makefile and sources",
			files: map[string]string{"Makefile": "all:\n\tg++ src/main.cpp\n", "src/main.cpp": "int main(){return 0;}\n"},
			want:  "cpp",
		},
		{
			name:  "kotlin via maven and sources",
			files: map[string]string{"pom.xml": "<project/>\n", "src/main/kotlin/Main.kt": "fun main(){}\n"},
			want:  "kotlin",
		},
		{
			name:  "typescript via npm and sources",
			files: map[string]string{"package.json": `{"name":"x"}`, "src/index.ts": "export const x=1\n"},
			want:  "typescript",
		},
		{
			name:  "typescript via tsconfig alone",
			files: map[string]string{"tsconfig.json": "{}"},
			want:  "typescript",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			idx, _, err := Scan(makeProject(t, c.files), resources.FS, Options{Full: true})
			if err != nil {
				t.Fatal(err)
			}
			if !hasStack(idx, c.want) {
				t.Fatalf("%s not detected: %+v", c.want, idx.Stack)
			}
		})
	}
}
