// Package integration 用真实嵌入资源验证初始化验收用例 A01–A04 与安全底线。
package integration

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/chenfengyimei/vibecoding-framework/internal/bootstrap"
	"github.com/chenfengyimei/vibecoding-framework/internal/config"
	"github.com/chenfengyimei/vibecoding-framework/resources"
)

// A01：空项目初始化创建完整框架入口。
func TestA01EmptyProjectInit(t *testing.T) {
	root := t.TempDir()
	res, err := bootstrap.Init(resources.FS, root, bootstrap.InitOptions{GitInit: true})
	if err != nil {
		t.Fatalf("init: %v", err)
	}
	if !res.GitRepo {
		t.Fatal("git repo not initialized")
	}
	for _, rel := range []string{
		".vibecoding/README.md", ".vibecoding/VERSION", ".vibecoding/MANIFEST.json",
		".vibecoding/core/PRINCIPLES.md", ".vibecoding/config/default.json",
		".vibecoding/schemas/task.schema.json", ".vibecoding/toolchains/python.json",
		".vibecoding/templates/TASK.md", ".vibecoding/adapters/generic/INSTRUCTIONS.md",
		".vibecoding/project/README.md", ".vibecoding/state/WORKBOARD.md",
		".vibecoding/runtime/README.md", "AGENTS.md",
	} {
		if _, err := os.Stat(filepath.Join(root, rel)); err != nil {
			t.Errorf("A01 missing %s: %v", rel, err)
		}
	}
}

// A02：已有 AGENTS.md 原有内容完整保留。
func TestA02ExistingAgentsPreserved(t *testing.T) {
	root := t.TempDir()
	user := "# Existing Rules\n\nKeep this line.\n"
	if err := os.WriteFile(filepath.Join(root, "AGENTS.md"), []byte(user), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := bootstrap.Init(resources.FS, root, bootstrap.InitOptions{}); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(filepath.Join(root, "AGENTS.md"))
	text := string(data)
	if !strings.Contains(text, "Keep this line.") || !strings.Contains(text, "VCF:BEGIN") {
		t.Fatalf("A02 user content lost or block missing:\n%s", text)
	}
}

// A03：重复初始化不重复写入规则。
func TestA03RepeatInitIdempotent(t *testing.T) {
	root := t.TempDir()
	for i := 0; i < 3; i++ {
		if _, err := bootstrap.Init(resources.FS, root, bootstrap.InitOptions{}); err != nil {
			t.Fatal(err)
		}
	}
	data, _ := os.ReadFile(filepath.Join(root, "AGENTS.md"))
	if n := strings.Count(string(data), "VCF:BEGIN"); n != 1 {
		t.Fatalf("A03 duplicate block count=%d", n)
	}
}

// A04：已有项目初始化不改变原有目录结构。
func TestA04ExistingProjectUntouched(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "src"), 0o755); err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(root, "src", "main.py")
	if err := os.WriteFile(src, []byte("print('hi')\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := bootstrap.Init(resources.FS, root, bootstrap.InitOptions{}); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(src)
	if string(data) != "print('hi')\n" {
		t.Fatalf("A04 user source modified: %q", data)
	}
	// 框架只写入 .vibecoding 与 AGENTS.md。
	entries, _ := os.ReadDir(root)
	for _, e := range entries {
		name := e.Name()
		if name != ".vibecoding" && name != "AGENTS.md" && name != "src" && name != ".git" {
			t.Fatalf("A04 unexpected root entry: %s", name)
		}
	}
}

// 安全底线：project.json 不能放宽危险操作。
func TestSafetyFloorNotLoosenable(t *testing.T) {
	root := t.TempDir()
	if _, err := bootstrap.Init(resources.FS, root, bootstrap.InitOptions{}); err != nil {
		t.Fatal(err)
	}
	warnings, err := config.SetProjectOverride(root, "git.allow_force_push", "true")
	if err != nil {
		t.Fatal(err)
	}
	if len(warnings) == 0 {
		t.Fatal("expected clamp warning")
	}
	cfg, _, err := config.Load(root)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Git.AllowForcePush {
		t.Fatal("safety floor loosened via project.json")
	}
	if err := config.Validate(cfg); err != nil {
		t.Fatalf("validate: %v", err)
	}
}
