package validation

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/chenfengyimei/vibecoding-framework/internal/bootstrap"
	"github.com/chenfengyimei/vibecoding-framework/resources"
)

func initProject(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if _, err := bootstrap.Init(resources.FS, root, bootstrap.InitOptions{GitInit: true}); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestRunAllTargets(t *testing.T) {
	root := initProject(t)
	for _, target := range []string{"config", "task", "docs", "repo", "all"} {
		r := Run(root, target)
		if r.Target != target {
			t.Fatalf("target mismatch: %s", r.Target)
		}
		if !r.OK {
			t.Fatalf("%s not ok: %+v", target, r.Checks)
		}
	}
}

func TestUnknownTarget(t *testing.T) {
	r := Run(t.TempDir(), "nope")
	if r.OK {
		t.Fatal("unknown target must fail")
	}
}

func TestDocsDetectsMissingElement(t *testing.T) {
	root := initProject(t)
	p := filepath.Join(root, ".vibecoding", "core", "README.md")
	if err := os.WriteFile(p, []byte("# core\n\n## Purpose\nonly one element\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := Docs(root)
	if r.OK {
		t.Fatal("missing eight elements not detected")
	}
	var found bool
	for _, c := range r.Checks {
		if c.Name == "docs.core/README.md" && !c.OK && c.Message != "" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected slash-normalized failing check, got %+v", r.Checks)
	}
}

func TestDocsDetectsMissingReadme(t *testing.T) {
	root := initProject(t)
	if err := os.Remove(filepath.Join(root, ".vibecoding", "toolchains", "README.md")); err != nil {
		t.Fatal(err)
	}
	if Docs(root).OK {
		t.Fatal("missing README not detected")
	}
}

func TestRepoFailsWithoutGit(t *testing.T) {
	root := t.TempDir()
	if _, err := bootstrap.Init(resources.FS, root, bootstrap.InitOptions{}); err != nil {
		t.Fatal(err)
	}
	if Repo(root).OK {
		t.Fatal("non-git project must not pass repo validation")
	}
}

// 终局审计目录是 1.1.0 新增的嵌套目录：存在就必须有八要素 README，
// 不存在（旧版升级且未用过审计）则跳过，不能因此判失败。
func TestDocsCoversAuditsDirOnlyWhenPresent(t *testing.T) {
	root := initProject(t)
	audits := filepath.Join(root, ".vibecoding", "state", "audits")
	readme := filepath.Join(audits, "README.md")
	if err := os.Remove(readme); err != nil {
		t.Fatal(err)
	}
	if Docs(root).OK {
		t.Fatal("state/audits 缺 README 未被发现")
	}
	if err := os.RemoveAll(audits); err != nil {
		t.Fatal(err)
	}
	if !Docs(root).OK {
		t.Fatalf("未使用审计的项目不应因缺目录失败: %+v", Docs(root).Checks)
	}
}
