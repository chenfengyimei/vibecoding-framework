package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/chenfengyimei/vibecoding-framework/resources"
)

// runReal 用真实嵌入资源执行命令，覆盖 M7 正路径。
func runReal(t *testing.T, args ...string) (Result, int) {
	t.Helper()
	SetResources(resources.FS)
	var out, errOut bytes.Buffer
	code := run(args, &out, &errOut)
	var r Result
	if err := json.Unmarshal(out.Bytes(), &r); err != nil {
		t.Fatalf("invalid JSON (code=%d): %v\n%s\nstderr=%s", code, err, out.String(), errOut.String())
	}
	return r, code
}

func realProject(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	if _, code := runReal(t, "init", "--project", root, "--git-init", "--json"); code != ExitOK {
		t.Fatalf("init failed: %d", code)
	}
	return root
}

func TestValidateAllTargets(t *testing.T) {
	root := realProject(t)
	for _, target := range []string{"config", "task", "docs", "repo", "all"} {
		r, code := runReal(t, "validate", target, "--project", root, "--json")
		if code != ExitOK || !r.OK {
			t.Fatalf("validate %s failed: %+v", target, r)
		}
	}
}

func TestUpdateUsageErrors(t *testing.T) {
	root := realProject(t)
	if _, code := runReal(t, "update", "--project", root, "--json"); code != ExitUsage {
		t.Fatalf("bare update should be usage error, got %d", code)
	}
	if _, code := runReal(t, "update", "check", "--project", root, "--json"); code != ExitUsage {
		t.Fatalf("check without --source should be usage error, got %d", code)
	}
	r, code := runReal(t, "update", "rollback", "--project", root, "--json")
	if code != ExitUsage || r.Details["available"] == nil {
		t.Fatalf("rollback without --backup-id should list backups: %+v", r)
	}
}

func TestUpdateApplyAndRollback(t *testing.T) {
	root := realProject(t)
	source := filepath.Join(t.TempDir(), ".vibecoding")
	if _, code := runReal(t, "init", "--project", filepath.Dir(source), "--json"); code != ExitOK {
		t.Fatalf("source init failed: %d", code)
	}
	rule := filepath.Join(source, "core", "PRINCIPLES.md")
	data, err := os.ReadFile(rule)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(rule, append(data, []byte("\n<!-- v2 -->\n")...), 0o644); err != nil {
		t.Fatal(err)
	}

	r, code := runReal(t, "update", "apply", "--source", source, "--project", root, "--json")
	if code != ExitOK || !r.OK {
		t.Fatalf("apply failed: %+v", r)
	}
	backup, _ := r.Details["backup_id"].(string)
	if backup == "" {
		t.Fatal("apply did not report backup id")
	}
	local := filepath.Join(root, ".vibecoding", "core", "PRINCIPLES.md")
	upgraded, _ := os.ReadFile(local)
	if !bytes.Contains(upgraded, []byte("v2")) {
		t.Fatal("framework rule not upgraded")
	}

	if _, code := runReal(t, "update", "rollback", "--backup-id", backup, "--project", root, "--json"); code != ExitOK {
		t.Fatalf("rollback failed: %d", code)
	}
	restored, _ := os.ReadFile(local)
	if bytes.Contains(restored, []byte("v2")) {
		t.Fatal("rollback did not restore framework rule")
	}
}

// 已移除的全局 flag 不得再被宣称为可用；未实现的契约不保留。
func TestRemovedGlobalFlagsRejected(t *testing.T) {
	for _, flag := range []string{"--no-color", "--yes"} {
		if _, code := runReal(t, flag, "version", "--json"); code != ExitUsage {
			t.Errorf("%s should no longer be accepted, got %d", flag, code)
		}
	}
}

func TestUpdateReleaseUsage(t *testing.T) {
	root := realProject(t)
	if _, code := runReal(t, "update", "check", "--project", root, "--json"); code != ExitUsage {
		t.Fatalf("check without source/release should be usage error, got %d", code)
	}
	if _, code := runReal(t, "update", "check", "--source", "x", "--release", "latest", "--project", root, "--json"); code != ExitUsage {
		t.Fatalf("--source and --release must be mutually exclusive, got %d", code)
	}
	// 非法 tag/repo 是用法错误（2），不是前置条件失败（3）：Agent 据此改参数而非重试。
	for _, args := range [][]string{
		{"--release", "bad tag"},
		{"--release", "v1.0.0/../x"},
		{"--release", "latest", "--repo", "bad format"},
		{"--release", "latest", "--repo", "a/b/c"},
	} {
		full := append([]string{"update", "check"}, args...)
		full = append(full, "--project", root, "--json")
		if _, code := runReal(t, full...); code != ExitUsage {
			t.Errorf("%v should be usage error (2), got %d", args, code)
		}
	}
}

// 退出码不得随项目路径文本漂移：路径含 "git"（如 github/）曾把文件系统前置条件错误误判为 Git 失败。
func TestExitCodeIndependentOfProjectPath(t *testing.T) {
	base := t.TempDir()
	for _, name := range []string{"github", "plain"} {
		root := filepath.Join(base, name, "proj")
		if err := os.MkdirAll(root, 0o755); err != nil {
			t.Fatal(err)
		}
		_, code := runReal(t, "update", "check", "--source", filepath.Join(base, "absent"), "--project", root, "--json")
		if code != 3 {
			t.Errorf("path %q: uninitialized project must be precondition (3), got %d", name, code)
		}
	}
}

func TestAcceptanceSuites(t *testing.T) {
	root := realProject(t)
	r, code := runReal(t, "acceptance", "--suite", "all", "--record", "--project", root, "--json")
	if code != ExitOK || !r.OK {
		t.Fatalf("acceptance all failed: %+v", r)
	}
	cases, _ := r.Details["cases"].([]any)
	manual := map[string]bool{}
	for _, c := range cases {
		cm, _ := c.(map[string]any)
		if cm["manual"] == true {
			manual[cm["id"].(string)] = true
		}
	}
	for _, id := range []string{"B01", "B02", "B03", "B04", "B05", "B06"} {
		if !manual[id] {
			t.Fatalf("行为验收 %s 必须是人工判定项", id)
		}
	}
	// 全新项目未安装钩子：GV01 是显式加固待办，不阻塞就绪判定。
	if !manual["GV01"] {
		t.Fatal("未安装钩子时 GV01 应记为待办")
	}
	if len(manual) != 7 {
		t.Fatalf("待办项应为 6 个行为用例 + GV01，实际 %v", manual)
	}
	if r.Details["evidence_dir"] == "" {
		t.Fatal("--record did not report evidence dir")
	}
	if _, code := runReal(t, "acceptance", "--suite", "nope", "--project", root, "--json"); code != ExitUsage {
		t.Fatalf("unknown suite should be usage error, got %d", code)
	}
}
