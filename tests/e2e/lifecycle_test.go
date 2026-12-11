// Package e2e 用真实编译产物跑完整生命周期，作为自举验证与 GATE 证据。
package e2e

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

type result struct {
	OK        bool           `json:"ok"`
	Command   string         `json:"command"`
	TaskID    string         `json:"task_id"`
	ErrorCode int            `json:"error_code"`
	Message   string         `json:"message"`
	Details   map[string]any `json:"details"`
}

func repoRoot(t *testing.T) string {
	t.Helper()
	p, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func buildBinary(t *testing.T) string {
	t.Helper()
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("go toolchain unavailable")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git unavailable")
	}
	name := "vcf"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	bin := filepath.Join(t.TempDir(), name)
	cmd := exec.Command("go", "build", "-o", bin, "./cmd/vcf")
	cmd.Dir = repoRoot(t)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	return bin
}

func gitEnv() []string {
	return append(os.Environ(),
		"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t",
		"GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t",
		"GIT_TERMINAL_PROMPT=0",
	)
}

func gitCmd(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = gitEnv()
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
}

func vcf(t *testing.T, bin string, wantCode int, args ...string) result {
	t.Helper()
	cmd := exec.Command(bin, args...)
	cmd.Env = gitEnv()
	out, err := cmd.Output()
	code := 0
	if ee, ok := err.(*exec.ExitError); ok {
		code = ee.ExitCode()
	} else if err != nil {
		t.Fatalf("run %s: %v", strings.Join(args, " "), err)
	}
	var r result
	if jerr := json.Unmarshal(out, &r); jerr != nil {
		t.Fatalf("invalid JSON from %s (code=%d): %v\n%s", strings.Join(args, " "), code, jerr, out)
	}
	if code != wantCode {
		t.Fatalf("%s: exit %d, want %d (message=%q)", strings.Join(args, " "), code, wantCode, r.Message)
	}
	return r
}

// 完整生命周期：init → scan → task → git start/commit/push → checkpoint → integrate → validate → acceptance。
func TestLifecycleWithBuiltBinary(t *testing.T) {
	bin := buildBinary(t)
	root := t.TempDir()
	bare := t.TempDir()
	gitCmd(t, bare, "init", "--bare")

	p := func(args ...string) []string {
		return append(args, "--project", root, "--json")
	}

	init := vcf(t, bin, 0, p("init", "--git-init")...)
	if init.Details["git_repo"] != true {
		t.Fatalf("init did not create repo: %+v", init.Details)
	}
	// 项目已有首个提交（真实项目前提）。
	if err := os.WriteFile(filepath.Join(root, "README.md"), []byte("# demo\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitCmd(t, root, "add", "README.md")
	gitCmd(t, root, "commit", "-m", "chore: seed")
	gitCmd(t, root, "remote", "add", "origin", bare)

	vcf(t, bin, 0, p("scan")...)

	created := vcf(t, bin, 0, p("task", "new", "--title", "lifecycle", "--level", "standard", "--paths", "src/")...)
	id := created.TaskID
	if id == "" {
		t.Fatal("task id empty")
	}
	if owned, ok := created.Details["owned_paths"].([]any); !ok || len(owned) != 1 {
		t.Fatalf("owned_paths not set: %+v", created.Details["owned_paths"])
	}
	for _, to := range []string{"ANALYZING", "PLANNED", "READY", "IN_PROGRESS"} {
		vcf(t, bin, 0, p("task", "transition", "--id", id, "--to", to, "--reason", "lifecycle")...)
	}

	started := vcf(t, bin, 0, p("git", "start", "--task", id, "--base", "main", "--slug", "lifecycle")...)
	branch, _ := started.Details["branch"].(string)
	if !strings.HasPrefix(branch, "vcf/") {
		t.Fatalf("task branch not created: %q", branch)
	}

	if err := os.MkdirAll(filepath.Join(root, "src"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "src", "app.txt"), []byte("owned\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "unrelated.txt"), []byte("not owned\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	// 提交只走 owned_paths 白名单，无关改动保留未跟踪。
	vcf(t, bin, 0, p("git", "commit", "--task", id, "--message", "feat: app")...)
	status := vcf(t, bin, 0, p("git", "status")...)
	changes, _ := status.Details["changes"].([]any)
	var unrelatedStillThere bool
	for _, c := range changes {
		if s, ok := c.(string); ok && strings.Contains(s, "unrelated.txt") {
			unrelatedStillThere = true
		}
	}
	if !unrelatedStillThere {
		t.Fatalf("unrelated change was swept into the commit: %v", changes)
	}

	vcf(t, bin, 0, p("git", "push", "--task", id)...)
	gitCmd(t, root, "fetch", "origin")
	gitCmd(t, root, "rev-parse", "--verify", "origin/"+branch)

	vcf(t, bin, 0, p("task", "checkpoint", "--id", id)...)
	if _, err := os.Stat(filepath.Join(root, ".vibecoding", "state", "tasks", id, "CHECKPOINT.md")); err != nil {
		t.Fatalf("checkpoint missing: %v", err)
	}

	vcf(t, bin, 0, p("git", "integrate", "--task", id, "--target", "main")...)
	vcf(t, bin, 0, p("validate", "all")...)

	// 治理机制在真实二进制里生效：装钩子后 GV01 转机器通过，且真实 git commit 被拦。
	hooks := vcf(t, bin, 0, p("hooks", "install")...)
	if hooks.Details["dir"] == "" {
		t.Fatal("hooks install did not report dir")
	}
	if err := os.WriteFile(filepath.Join(root, "hook-probe.txt"), []byte("hook probe\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitCmd(t, root, "add", "hook-probe.txt")
	probe := exec.Command("git", "commit", "-m", "feat: direct on protected main")
	probe.Dir = root
	probe.Env = gitEnv()
	out, err := probe.CombinedOutput()
	if err == nil {
		t.Fatalf("protected-branch commit was not blocked by the installed hook:\n%s", out)
	}
	if !strings.Contains(string(out), "protected") {
		t.Fatalf("block reason not surfaced to the user:\n%s", out)
	}
	gitCmd(t, root, "restore", "--staged", "hook-probe.txt")

	acc := vcf(t, bin, 0, p("acceptance", "--suite", "all", "--record")...)
	if acc.Details["manual_pending"] != float64(6) {
		t.Fatalf("only the 6 behavior cases may stay manual: %v", acc.Details["manual_pending"])
	}
	if acc.Details["evidence_dir"] == "" {
		t.Fatal("acceptance evidence not recorded")
	}

	// 安全底线在真实二进制中硬阻断。
	vcf(t, bin, 6, p("guard", "check", "--op", "force-push")...)
	vcf(t, bin, 6, p("guard", "check", "--op", "reset-hard")...)
}
